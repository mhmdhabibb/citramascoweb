package reservation

import (
	"citramascoweb-backend/internal/modules/guest"
	"citramascoweb-backend/internal/modules/payment"
	"citramascoweb-backend/internal/modules/pricing"
	"citramascoweb-backend/internal/modules/rooms"
	"citramascoweb-backend/internal/modules/rooms/rate"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"citramascoweb-backend/internal/modules/smartlock"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReservationRepositoryInterface interface {
	GetAll() ([]Reservation, error)
	GetById(id string) (*Reservation, error)
	Create(reservation *Reservation) error
	Update(reservation *Reservation, id string) error
	ReplaceRooms(reservationId string, rooms []ReservationRoom) error
	ReplaceGuests(reservationId string, guests []ReservationGuest) error
	ReplaceExtras(reservationId string, extras []ReservationExtra) error
	Delete(id string) error
	GetByStatus(status string) ([]Reservation, error)
	ApproveReservation(id string) error
	CancelReservation(id string) error
	RejectReservation(id string) error
	CheckAvailability(checkInDate time.Time, checkOutDate time.Time) ([]rooms.Room, error)
	GetAvailableRoomUnits(roomId string, checkInDate time.Time, checkOutDate time.Time, excludeReservationId string) ([]unit.RoomUnit, error)
	GetAllRoomUnitsWithStatus(roomId string, checkInDate time.Time, checkOutDate time.Time, excludeReservationId string) ([]unit.RoomUnit, error)
	IsRoomUnitAvailable(roomUnitId string, checkInDate time.Time, checkOutDate time.Time, excludeReservationId string) (bool, error)
	CheckIn(id string, roomId string, userId string) error
	CheckOut(id string, roomId string, userId string) error

	// Lookup helpers for quoting & guest autofill
	GetRoomRateById(id string) (*rate.RoomRate, error)
	GetDailyRatesByRoomAndRange(roomTypeId string, startDate, endDate time.Time) ([]pricing.DailyRoomRate, error)
	GetGuestById(id string) (*guest.Guest, error)
	FindGuestByEmailOrPhone(email, phone string) (*guest.Guest, error)
	CreateGuestProfile(g *guest.Guest) error
	UpdateGuestProfile(g *guest.Guest) error

	// Extras
	GetExtrasByReservationId(reservationId string) ([]ReservationExtra, error)
	CreateExtra(extra *ReservationExtra) error
	DeleteExtra(id string) error

	// Guests
	GetGuestsByReservationId(reservationId string) ([]ReservationGuest, error)
	CreateReservationGuest(g *ReservationGuest) error
	DeleteReservationGuest(id string) error

	// Payments
	GetPaymentsByReservationId(reservationId string) ([]ReservationPayment, error)
	GetPaymentById(id string) (*ReservationPayment, error)
	CreatePayment(payment *ReservationPayment) error
	DeletePayment(id string) error

	// SmartLock Key Access Credentials
	EnsureAccessCredential(reservationId, roomUnitId string, guestId *string, validFrom, validUntil time.Time) (*smartlock.RoomAccessCredential, error)
	RevokeReservationCredentials(reservationId string) error

	// Logs & Items
	GetLogsByReservationId(reservationId string) ([]ReservationLog, error)
	CreateLog(log *ReservationLog) error
	DeleteLog(id string) error
	GetItemsByReservationId(reservationId string) ([]ReservationItem, error)
	CreateItem(item *ReservationItem) error
	DeleteItem(id string) error
}

type reservationRepo struct {
	db *gorm.DB
}

func NewReservationRepository(db *gorm.DB) ReservationRepositoryInterface {
	return &reservationRepo{db: db}
}

func (r *reservationRepo) basePreloads(q *gorm.DB) *gorm.DB {
	return q.
		Preload("Room").
		Preload("Room.Category").
		Preload("Room.Type").
		Preload("Room.RoomRate").
		Preload("Room.Facilities").
		Preload("Room.Facilities.Facility").
		Preload("Room.Photos", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order asc, created_at asc")
		}).
		Preload("RoomUnit").
		Preload("RoomUnit.Floor").
		Preload("RoomUnit.RoomStatus").
		Preload("Channel").
		Preload("Guest").
		Preload("Guest.IdentityType").
		Preload("IdentityType").
		Preload("Rooms").
		Preload("Rooms.Room").
		Preload("Rooms.Room.Category").
		Preload("Rooms.Room.Type").
		Preload("Rooms.RoomRate").
		Preload("Rooms.RoomUnit").
		Preload("Rooms.RoomUnit.Floor").
		Preload("Rooms.RoomUnit.RoomStatus").
		Preload("Rooms.Guests").
		Preload("Guests").
		Preload("Extras").
		Preload("Payments", func(db *gorm.DB) *gorm.DB {
			return db.Order("paid_at desc")
		}).
		Preload("PaymentTransactions", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at desc")
		}).
		Preload("PaymentTransactions.PaymentMethodRef").
		Preload("Transactions", func(db *gorm.DB) *gorm.DB {
			return db.Order("date desc")
		}).
		Preload("Transactions.Account").
		Preload("AccessCredentials", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at desc")
		}).
		Preload("Logs", func(db *gorm.DB) *gorm.DB {
			return db.Order("timestamp asc")
		})
}

func populateTransactionSummary(res *Reservation) {
	if res == nil {
		return
	}
	grandTotal := res.TotalAmount
	if grandTotal <= 0 && res.TotalPrice > 0 {
		grandTotal = float64(res.TotalPrice)
	}
	totalReceived := res.TotalReceived
	if totalReceived <= 0 && res.Deposit > 0 {
		totalReceived = float64(res.Deposit)
	}
	balanceDue := res.BalanceDue
	if balanceDue == 0 && grandTotal > totalReceived {
		balanceDue = grandTotal - totalReceived
	}
	roomTotal := res.RoomTotal
	if roomTotal <= 0 && res.Price > 0 && res.TotalNight > 0 {
		roomTotal = float64(res.Price * res.TotalNight)
	}
	res.TransactionSummary = &ReservationTransactionSummary{
		TransactionStatus:   string(res.TransactionStatus),
		PaymentMethod:       res.PaymentMethod,
		CardType:            res.CardType,
		CardNumberMasked:    res.CardNumberMasked,
		RoomTotal:           roomTotal,
		ExtraPersonTotal:    res.ExtraPersonTotal,
		ExtrasTotal:         res.ExtrasTotal,
		DiscountAmount:      res.DiscountAmount,
		CreditCardSurcharge: res.CreditCardSurcharge,
		IncludeTax:          res.IncludeTax,
		TaxRate:             res.TaxRate,
		TaxAmount:           res.TaxAmount,
		GrandTotal:          grandTotal,
		TotalReceived:       totalReceived,
		BalanceDue:          balanceDue,
		Deposit:             res.Deposit,
	}
}

func (r *reservationRepo) GetAll() ([]Reservation, error) {
	reservations := make([]Reservation, 0)
	err := r.basePreloads(r.db).Order("created_at desc").Find(&reservations).Error
	if err != nil {
		return nil, err
	}
	for i := range reservations {
		populateTransactionSummary(&reservations[i])
	}
	return reservations, nil
}

func (r *reservationRepo) GetById(id string) (*Reservation, error) {
	var reservation Reservation
	err := r.basePreloads(r.db).Where("id = ?", id).First(&reservation).Error
	if err != nil {
		return nil, err
	}
	populateTransactionSummary(&reservation)
	return &reservation, nil
}

func (r *reservationRepo) Create(reservation *Reservation) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(
			"Room", "RoomUnit", "Channel", "Guest", "IdentityType",
			"Rooms", "Guests", "Extras", "Payments", "PaymentTransactions", "Transactions", "TransactionSummary", "AccessCredentials", "Items", "Logs",
		).Create(reservation).Error; err != nil {
			return err
		}

		for i := range reservation.Rooms {
			rm := reservation.Rooms[i]
			rm.ReservationId = reservation.Id
			if err := tx.Omit("Room", "RoomRate", "RoomUnit", "Guests").Create(&rm).Error; err != nil {
				return err
			}
			for j := range rm.Guests {
				g := rm.Guests[j]
				g.ReservationId = reservation.Id
				roomRowId := rm.Id
				g.ReservationRoomId = &roomRowId
				if err := tx.Create(&g).Error; err != nil {
					return err
				}
			}
		}

		for i := range reservation.Guests {
			g := reservation.Guests[i]
			g.ReservationId = reservation.Id
			if err := tx.Create(&g).Error; err != nil {
				return err
			}
		}

		for i := range reservation.Extras {
			ex := reservation.Extras[i]
			ex.ReservationId = reservation.Id
			if err := tx.Create(&ex).Error; err != nil {
				return err
			}
		}

		for i := range reservation.Payments {
			p := reservation.Payments[i]
			p.ReservationId = reservation.Id
			if err := tx.Create(&p).Error; err != nil {
				return err
			}
			// Mirror initial deposit/payment into unified payments table
			payType := payment.PaymentTypePartial
			if reservation.TotalAmount > 0 && p.Amount >= reservation.TotalAmount {
				payType = payment.PaymentTypeFullPayment
			} else if p.Amount > 0 {
				payType = payment.PaymentTypeDeposit
			}
			paidAt := p.PaidAt
			tx.Omit("PaymentMethodRef").Create(&payment.Payment{
				Id:               uuid.New().String(),
				PaymentNumber:    fmt.Sprintf("PAY-%s-%s", time.Now().Format("20060102"), reservation.Code),
				ReservationId:    reservation.Id,
				GuestId:          reservation.GuestId,
				PaymentType:      payType,
				PaymentMethod:    p.PaymentMethod,
				CardType:         p.CardType,
				CardNumberMasked: p.CardNumberMasked,
				Currency:         "IDR",
				Amount:           p.Amount,
				NetAmount:        p.Amount,
				Status:           payment.PaymentStatusPaid,
				PaidAt:           &paidAt,
				HandledById:      p.HandledById,
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
			})
		}

		// Lock physical room_units when reservation covers today or is checked-in
		r.lockAssignedUnitsIfActive(tx, reservation)

		return nil
	})
}

func (r *reservationRepo) lockAssignedUnitsIfActive(tx *gorm.DB, res *Reservation) {
	if res == nil || res.CheckinDate == nil || res.CheckoutDate == nil {
		return
	}
	if res.Status == ReservationStatusCancel || res.Status == ReservationStatusRejected || res.Status == ReservationStatusCheckedOut {
		return
	}
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	ci := time.Time(*res.CheckinDate)
	co := time.Time(*res.CheckoutDate)
	ciDay := time.Date(ci.Year(), ci.Month(), ci.Day(), 0, 0, 0, 0, loc)
	coDay := time.Date(co.Year(), co.Month(), co.Day(), 0, 0, 0, 0, loc)

	if res.Status != ReservationStatusCheckedIn && (ciDay.After(today) || !coDay.After(today)) {
		return
	}

	targetUnitStatus := "reserved"
	if res.Status == ReservationStatusCheckedIn {
		targetUnitStatus = "occupied"
	}

	seen := make(map[string]bool)
	for _, rm := range res.Rooms {
		if rm.RoomUnitId != nil && *rm.RoomUnitId != "" && !seen[*rm.RoomUnitId] {
			seen[*rm.RoomUnitId] = true
			tx.Table("room_units").Where("id = ?", *rm.RoomUnitId).Update("status", targetUnitStatus)
		}
	}
	if res.RoomUnitId != nil && *res.RoomUnitId != "" && !seen[*res.RoomUnitId] {
		tx.Table("room_units").Where("id = ?", *res.RoomUnitId).Update("status", targetUnitStatus)
	}
}

func (r *reservationRepo) Update(reservation *Reservation, id string) error {
	return r.db.Model(&Reservation{}).
		Where("id = ?", id).
		Select("*").
		Omit(
			"Id", "CreatedAt", "DeletedAt",
			"Room", "RoomUnit", "Channel", "Guest", "IdentityType",
			"Rooms", "Guests", "Extras", "Payments", "PaymentTransactions", "Transactions", "TransactionSummary", "AccessCredentials", "Items", "Logs",
		).
		Updates(reservation).Error
}

func (r *reservationRepo) ReplaceRooms(reservationId string, rooms []ReservationRoom) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("reservation_id = ? AND reservation_room_id IS NOT NULL", reservationId).Delete(&ReservationGuest{}).Error; err != nil {
			return err
		}
		if err := tx.Where("reservation_id = ?", reservationId).Delete(&ReservationRoom{}).Error; err != nil {
			return err
		}
		for i := range rooms {
			rm := rooms[i]
			rm.ReservationId = reservationId
			if err := tx.Omit("Room", "RoomRate", "RoomUnit", "Guests").Create(&rm).Error; err != nil {
				return err
			}
			for j := range rm.Guests {
				g := rm.Guests[j]
				g.ReservationId = reservationId
				roomRowId := rm.Id
				g.ReservationRoomId = &roomRowId
				if err := tx.Create(&g).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *reservationRepo) ReplaceGuests(reservationId string, guests []ReservationGuest) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("reservation_id = ? AND reservation_room_id IS NULL", reservationId).Delete(&ReservationGuest{}).Error; err != nil {
			return err
		}
		for i := range guests {
			g := guests[i]
			g.ReservationId = reservationId
			if err := tx.Create(&g).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *reservationRepo) ReplaceExtras(reservationId string, extras []ReservationExtra) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("reservation_id = ?", reservationId).Delete(&ReservationExtra{}).Error; err != nil {
			return err
		}
		for i := range extras {
			ex := extras[i]
			ex.ReservationId = reservationId
			if err := tx.Create(&ex).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *reservationRepo) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&Reservation{}).Error
}

func (r *reservationRepo) GetByStatus(status string) ([]Reservation, error) {
	var reservations []Reservation
	err := r.basePreloads(r.db).Where("status = ?", status).Find(&reservations).Error
	if err != nil {
		return nil, err
	}
	for i := range reservations {
		populateTransactionSummary(&reservations[i])
	}
	return reservations, nil
}

func activeBlockingStatuses() []ReservationStatus {
	return []ReservationStatus{
		ReservationStatusPending,
		ReservationStatusConfirmed,
		ReservationStatusApproved,
		ReservationStatusCheckedIn,
	}
}

func (r *reservationRepo) ApproveReservation(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var currentRes Reservation
		if err := tx.Preload("Rooms").Where("id = ?", id).First(&currentRes).Error; err != nil {
			return err
		}

		assignedUnitId := currentRes.RoomUnitId

		// Jika belum punya kamar fisik, cari kamar fisik kosong secara berurutan (Sequential Auto-Assign)
		if assignedUnitId == nil || *assignedUnitId == "" {
			var autoUnit struct {
				Id string
			}
			err := tx.Table("room_units").
				Select("room_units.id").
				Joins("LEFT JOIN floors ON floors.id = room_units.floor_id").
				Where("room_units.room_id = ? AND room_units.status = ?", currentRes.RoomId, "available").
				Order("floors.floor_number ASC, room_units.room_number ASC").
				First(&autoUnit).Error

			if err == nil && autoUnit.Id != "" {
				assignedUnitId = &autoUnit.Id
			}
		}

		updateData := map[string]interface{}{
			"status": ReservationStatusApproved,
		}
		if assignedUnitId != nil && *assignedUnitId != "" {
			updateData["room_unit_id"] = *assignedUnitId
		}

		if err := tx.Model(&Reservation{}).Where("id = ?", id).Updates(updateData).Error; err != nil {
			return err
		}

		// Sync first reservation_room unit if present
		if assignedUnitId != nil && *assignedUnitId != "" && len(currentRes.Rooms) > 0 && (currentRes.Rooms[0].RoomUnitId == nil || *currentRes.Rooms[0].RoomUnitId == "") {
			tx.Model(&ReservationRoom{}).Where("id = ?", currentRes.Rooms[0].Id).Update("room_unit_id", *assignedUnitId)
		}

		return nil
	})
}

func (r *reservationRepo) releaseAssignedUnits(tx *gorm.DB, currentRes *Reservation) {
	if currentRes.RoomUnitId != nil && *currentRes.RoomUnitId != "" {
		tx.Table("room_units").Where("id = ?", *currentRes.RoomUnitId).Update("status", "available")
	}
	for _, rm := range currentRes.Rooms {
		if rm.RoomUnitId != nil && *rm.RoomUnitId != "" {
			tx.Table("room_units").Where("id = ?", *rm.RoomUnitId).Update("status", "available")
		}
	}
}

func (r *reservationRepo) CancelReservation(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var currentRes Reservation
		if err := tx.Preload("Rooms").Where("id = ?", id).First(&currentRes).Error; err == nil {
			r.releaseAssignedUnits(tx, &currentRes)
		}

		tx.Model(&ReservationRoom{}).Where("reservation_id = ?", id).Update("room_unit_id", nil)

		return tx.Model(&Reservation{}).Where("id = ?", id).Updates(map[string]interface{}{
			"status":       ReservationStatusCancel,
			"room_unit_id": nil,
		}).Error
	})
}

func (r *reservationRepo) RejectReservation(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var currentRes Reservation
		if err := tx.Preload("Rooms").Where("id = ?", id).First(&currentRes).Error; err == nil {
			r.releaseAssignedUnits(tx, &currentRes)
		}

		tx.Model(&ReservationRoom{}).Where("reservation_id = ?", id).Update("room_unit_id", nil)

		return tx.Model(&Reservation{}).Where("id = ?", id).Updates(map[string]interface{}{
			"status":       ReservationStatusRejected,
			"room_unit_id": nil,
		}).Error
	})
}

func (r *reservationRepo) CheckAvailability(checkInDate time.Time, checkOutDate time.Time) ([]rooms.Room, error) {
	var allRooms []rooms.Room
	if err := r.db.Preload("Category").Preload("Type").Preload("RoomRate").
		Where("LOWER(status) != ?", "maintenance").
		Find(&allRooms).Error; err != nil {
		return nil, err
	}

	// Count active room units per room_id
	type countRow struct {
		RoomId string
		Cnt    int64
	}
	var unitCounts []countRow
	r.db.Table("room_units").
		Select("room_id, COUNT(*) as cnt").
		Where("deleted_at IS NULL AND is_active = ? AND LOWER(status) NOT IN ?", true, []string{"maintenance", "ooo", "oos"}).
		Group("room_id").
		Scan(&unitCounts)

	unitCountMap := make(map[string]int64)
	for _, row := range unitCounts {
		unitCountMap[row.RoomId] = row.Cnt
	}

	// Count overlapping bookings per room_id (combining reservation_rooms and legacy reservations without reservation_rooms)
	var rrCounts []countRow
	r.db.Table("reservation_rooms").
		Select("reservation_rooms.room_id, COUNT(*) as cnt").
		Joins("JOIN reservations ON reservations.id = reservation_rooms.reservation_id").
		Where("reservations.deleted_at IS NULL").
		Where("reservations.checkin_date < ? AND reservations.checkout_date > ? AND reservations.status IN ?",
			checkOutDate, checkInDate, activeBlockingStatuses()).
		Group("reservation_rooms.room_id").
		Scan(&rrCounts)

	bookedMap := make(map[string]int64)
	for _, row := range rrCounts {
		bookedMap[row.RoomId] += row.Cnt
	}

	var legacyCounts []countRow
	r.db.Table("reservations").
		Select("reservations.room_id, COUNT(*) as cnt").
		Where("reservations.deleted_at IS NULL AND reservations.room_id IS NOT NULL AND reservations.room_id != ''").
		Where("NOT EXISTS (SELECT 1 FROM reservation_rooms rr WHERE rr.reservation_id = reservations.id)").
		Where("reservations.checkin_date < ? AND reservations.checkout_date > ? AND reservations.status IN ?",
			checkOutDate, checkInDate, activeBlockingStatuses()).
		Group("reservations.room_id").
		Scan(&legacyCounts)

	for _, row := range legacyCounts {
		bookedMap[row.RoomId] += row.Cnt
	}

	availableRooms := make([]rooms.Room, 0)
	for _, rm := range allRooms {
		totalUnits := unitCountMap[rm.Id]
		booked := bookedMap[rm.Id]
		if totalUnits > 0 {
			if booked < totalUnits {
				availableRooms = append(availableRooms, rm)
			}
		} else {
			// Legacy single-room mode when no physical units are configured
			if booked == 0 {
				availableRooms = append(availableRooms, rm)
			}
		}
	}

	return availableRooms, nil
}

func (r *reservationRepo) getBookedUnitIds(checkInDate time.Time, checkOutDate time.Time, excludeReservationId string) (map[string]bool, error) {
	booked := make(map[string]bool)

	var legacyIds []string
	q1 := r.db.Table("reservations").
		Select("room_unit_id").
		Where("deleted_at IS NULL AND room_unit_id IS NOT NULL AND room_unit_id != ''").
		Where("checkin_date < ? AND checkout_date > ? AND status IN ?", checkOutDate, checkInDate, activeBlockingStatuses())
	if excludeReservationId != "" {
		q1 = q1.Where("id != ?", excludeReservationId)
	}
	if err := q1.Pluck("room_unit_id", &legacyIds).Error; err != nil {
		return nil, err
	}
	for _, id := range legacyIds {
		booked[id] = true
	}

	var rrIds []string
	q2 := r.db.Table("reservation_rooms").
		Select("reservation_rooms.room_unit_id").
		Joins("JOIN reservations ON reservations.id = reservation_rooms.reservation_id").
		Where("reservations.deleted_at IS NULL AND reservation_rooms.room_unit_id IS NOT NULL AND reservation_rooms.room_unit_id != ''").
		Where("reservations.checkin_date < ? AND reservations.checkout_date > ? AND reservations.status IN ?", checkOutDate, checkInDate, activeBlockingStatuses())
	if excludeReservationId != "" {
		q2 = q2.Where("reservations.id != ?", excludeReservationId)
	}
	if err := q2.Pluck("reservation_rooms.room_unit_id", &rrIds).Error; err != nil {
		return nil, err
	}
	for _, id := range rrIds {
		booked[id] = true
	}

	return booked, nil
}

func (r *reservationRepo) GetAvailableRoomUnits(roomId string, checkInDate time.Time, checkOutDate time.Time, excludeReservationId string) ([]unit.RoomUnit, error) {
	var units []unit.RoomUnit
	q := r.db.Model(&unit.RoomUnit{}).
		Preload("Floor").
		Preload("RoomStatus").
		Joins("LEFT JOIN floors ON floors.id = room_units.floor_id").
		Where("room_units.is_active = ? AND LOWER(room_units.status) NOT IN ?", true, []string{"maintenance", "ooo", "oos"})
	if roomId != "" {
		q = q.Where("room_units.room_id = ?", roomId)
	}
	if err := q.Order("floors.floor_number ASC, room_units.room_number ASC").Find(&units).Error; err != nil {
		return nil, err
	}

	bookedMap, err := r.getBookedUnitIds(checkInDate, checkOutDate, excludeReservationId)
	if err != nil {
		return nil, err
	}

	available := make([]unit.RoomUnit, 0, len(units))
	for _, u := range units {
		if !bookedMap[u.Id] {
			u.IsAvailable = true
			u.AvailabilityStatus = "available"
			available = append(available, u)
		}
	}
	return available, nil
}

func (r *reservationRepo) GetAllRoomUnitsWithStatus(roomId string, checkInDate time.Time, checkOutDate time.Time, excludeReservationId string) ([]unit.RoomUnit, error) {
	var units []unit.RoomUnit
	q := r.db.Model(&unit.RoomUnit{}).
		Preload("Floor").
		Preload("RoomStatus").
		Joins("LEFT JOIN floors ON floors.id = room_units.floor_id").
		Where("room_units.is_active = ?", true)
	if roomId != "" {
		q = q.Where("room_units.room_id = ?", roomId)
	}
	if err := q.Order("floors.floor_number ASC, room_units.room_number ASC").Find(&units).Error; err != nil {
		return nil, err
	}

	bookedMap, err := r.getBookedUnitIds(checkInDate, checkOutDate, excludeReservationId)
	if err != nil {
		return nil, err
	}

	for i := range units {
		stLower := strings.ToLower(strings.TrimSpace(units[i].Status))
		opStatus := "Ready"
		if units[i].RoomStatus != nil && units[i].RoomStatus.Name != "" {
			opStatus = units[i].RoomStatus.Name
		} else if stLower == "dirty" || stLower == "vd" || stLower == "od" {
			opStatus = "Dirty"
		} else if stLower == "maintenance" || stLower == "ooo" || stLower == "oos" {
			opStatus = "Maintenance"
		}
		units[i].OperationalStatus = opStatus

		if stLower == "maintenance" || stLower == "ooo" || stLower == "oos" {
			units[i].IsAvailable = false
			units[i].AvailabilityStatus = "maintenance"
			continue
		}
		if bookedMap[units[i].Id] {
			units[i].IsAvailable = false
			units[i].AvailabilityStatus = "reserved"
			if stLower == "occupied" {
				units[i].AvailabilityStatus = "occupied"
			} else {
				units[i].Status = "reserved"
			}
			continue
		}
		units[i].IsAvailable = true
		units[i].AvailabilityStatus = "available"
	}

	return units, nil
}

func (r *reservationRepo) IsRoomUnitAvailable(roomUnitId string, checkInDate time.Time, checkOutDate time.Time, excludeReservationId string) (bool, error) {
	if roomUnitId == "" {
		return true, nil
	}
	var u unit.RoomUnit
	if err := r.db.Where("id = ?", roomUnitId).First(&u).Error; err != nil {
		return false, err
	}
	statusLower := u.Status
	if !u.IsActive || statusLower == "maintenance" || statusLower == "ooo" || statusLower == "oos" || statusLower == "OOO" || statusLower == "OOS" {
		return false, nil
	}
	bookedMap, err := r.getBookedUnitIds(checkInDate, checkOutDate, excludeReservationId)
	if err != nil {
		return false, err
	}
	return !bookedMap[roomUnitId], nil
}

func (r *reservationRepo) CheckIn(id string, roomId string, userId string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		loc, _ := time.LoadLocation("Asia/Jakarta")
		now := time.Now().In(loc)
		isEarly := now.Hour() < 14

		var currentRes Reservation
		if err := tx.Preload("Rooms").Where("id = ?", id).First(&currentRes).Error; err != nil {
			return err
		}

		assignedUnitId := currentRes.RoomUnitId

		// Auto-assign physical unit sequentially if not yet assigned
		if assignedUnitId == nil || *assignedUnitId == "" {
			var autoUnit struct {
				Id string
			}
			err := tx.Table("room_units").
				Select("room_units.id").
				Joins("LEFT JOIN floors ON floors.id = room_units.floor_id").
				Where("room_units.room_id = ? AND room_units.status = ?", roomId, "available").
				Order("floors.floor_number ASC, room_units.room_number ASC").
				First(&autoUnit).Error

			if err == nil && autoUnit.Id != "" {
				assignedUnitId = &autoUnit.Id
			}
		}

		updateData := map[string]interface{}{
			"status":            ReservationStatusCheckedIn,
			"actual_checkin_at": now,
			"is_early_checkin":  isEarly,
		}
		if assignedUnitId != nil && *assignedUnitId != "" {
			updateData["room_unit_id"] = *assignedUnitId
		}

		if err := tx.Model(&Reservation{}).Where("id = ?", id).Updates(updateData).Error; err != nil {
			return err
		}

		handledById := &userId
		if userId == "" {
			handledById = nil
		}

		logEntry := ReservationLog{
			Id:            time.Now().Format("20060102150405.000000"),
			ReservationId: id,
			Action:        "check_in",
			Timestamp:     now,
			IsEarly:       isEarly,
			Notes:         "Guest Check-in",
			HandledById:   handledById,
			CreatedAt:     now,
		}
		if err := tx.Create(&logEntry).Error; err != nil {
			return err
		}

		// Mark primary & multi-room units occupied
		if assignedUnitId != nil && *assignedUnitId != "" {
			tx.Table("room_units").Where("id = ?", *assignedUnitId).Update("status", "occupied")
		}
		for i, rm := range currentRes.Rooms {
			if rm.RoomUnitId != nil && *rm.RoomUnitId != "" {
				tx.Table("room_units").Where("id = ?", *rm.RoomUnitId).Update("status", "occupied")
			} else if i == 0 && assignedUnitId != nil && *assignedUnitId != "" {
				tx.Model(&ReservationRoom{}).Where("id = ?", rm.Id).Update("room_unit_id", *assignedUnitId)
			}
		}

		if err := tx.Table("rooms").Where("id = ?", roomId).Update("status", "Occupied").Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *reservationRepo) CheckOut(id string, roomId string, userId string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()

		var currentRes Reservation
		if err := tx.Preload("Rooms").Where("id = ?", id).First(&currentRes).Error; err == nil {
			r.releaseAssignedUnits(tx, &currentRes)
		}

		if err := tx.Model(&Reservation{}).Where("id = ?", id).Updates(map[string]interface{}{
			"status":             ReservationStatusCheckedOut,
			"actual_checkout_at": now,
		}).Error; err != nil {
			return err
		}

		handledById := &userId
		if userId == "" {
			handledById = nil
		}

		logEntry := ReservationLog{
			Id:            time.Now().Format("20060102150405.000000"),
			ReservationId: id,
			Action:        "check_out",
			Timestamp:     now,
			Notes:         "Guest Check-out",
			HandledById:   handledById,
			CreatedAt:     now,
		}
		if err := tx.Create(&logEntry).Error; err != nil {
			return err
		}

		if err := tx.Table("rooms").Where("id = ?", roomId).Update("status", "Available").Error; err != nil {
			return err
		}
		return nil
	})
}

// ---------------------------------------------------------------------------
// Lookup helpers for quoting & guest autofill
// ---------------------------------------------------------------------------

func (r *reservationRepo) GetRoomRateById(id string) (*rate.RoomRate, error) {
	var rr rate.RoomRate
	if err := r.db.Where("id = ?", id).First(&rr).Error; err != nil {
		return nil, err
	}
	return &rr, nil
}

func (r *reservationRepo) GetDailyRatesByRoomAndRange(roomTypeId string, startDate, endDate time.Time) ([]pricing.DailyRoomRate, error) {
	var rates []pricing.DailyRoomRate
	err := r.db.Where("room_type_id = ? AND date >= ? AND date < ?", roomTypeId, startDate, endDate).
		Order("date asc").
		Find(&rates).Error
	return rates, err
}

func (r *reservationRepo) GetGuestById(id string) (*guest.Guest, error) {
	var g guest.Guest
	if err := r.db.Preload("IdentityType").Where("id = ?", id).First(&g).Error; err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *reservationRepo) FindGuestByEmailOrPhone(email, phone string) (*guest.Guest, error) {
	var g guest.Guest
	q := r.db.Model(&guest.Guest{})
	if email != "" && phone != "" {
		q = q.Where("email = ? OR phone = ?", email, phone)
	} else if phone != "" {
		q = q.Where("phone = ?", phone)
	} else if email != "" {
		q = q.Where("email = ?", email)
	} else {
		return nil, gorm.ErrRecordNotFound
	}
	if err := q.First(&g).Error; err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *reservationRepo) CreateGuestProfile(g *guest.Guest) error {
	return r.db.Create(g).Error
}

func (r *reservationRepo) UpdateGuestProfile(g *guest.Guest) error {
	return r.db.Save(g).Error
}

// ---------------------------------------------------------------------------
// Extras, Guests, Payments, Logs & Items
// ---------------------------------------------------------------------------

func (r *reservationRepo) GetExtrasByReservationId(reservationId string) ([]ReservationExtra, error) {
	var extras []ReservationExtra
	err := r.db.Where("reservation_id = ?", reservationId).Order("created_at asc").Find(&extras).Error
	return extras, err
}

func (r *reservationRepo) CreateExtra(extra *ReservationExtra) error {
	return r.db.Create(extra).Error
}

func (r *reservationRepo) DeleteExtra(id string) error {
	return r.db.Where("id = ?", id).Delete(&ReservationExtra{}).Error
}

func (r *reservationRepo) GetGuestsByReservationId(reservationId string) ([]ReservationGuest, error) {
	var guests []ReservationGuest
	err := r.db.Where("reservation_id = ?", reservationId).Order("created_at asc").Find(&guests).Error
	return guests, err
}

func (r *reservationRepo) CreateReservationGuest(g *ReservationGuest) error {
	return r.db.Create(g).Error
}

func (r *reservationRepo) DeleteReservationGuest(id string) error {
	return r.db.Where("id = ?", id).Delete(&ReservationGuest{}).Error
}

func (r *reservationRepo) GetPaymentsByReservationId(reservationId string) ([]ReservationPayment, error) {
	var payments []ReservationPayment
	err := r.db.Where("reservation_id = ?", reservationId).Order("paid_at desc").Find(&payments).Error
	return payments, err
}

func (r *reservationRepo) GetPaymentById(id string) (*ReservationPayment, error) {
	var p ReservationPayment
	if err := r.db.Where("id = ?", id).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *reservationRepo) CreatePayment(payment *ReservationPayment) error {
	return r.db.Create(payment).Error
}

func (r *reservationRepo) DeletePayment(id string) error {
	return r.db.Where("id = ?", id).Delete(&ReservationPayment{}).Error
}

// ---------------------------------------------------------------------------
// SmartLock Key Access Credentials
// ---------------------------------------------------------------------------

func (r *reservationRepo) EnsureAccessCredential(reservationId, roomUnitId string, guestId *string, validFrom, validUntil time.Time) (*smartlock.RoomAccessCredential, error) {
	if reservationId == "" || roomUnitId == "" {
		return nil, nil
	}

	var existing smartlock.RoomAccessCredential
	err := r.db.Where("reservation_id = ? AND room_unit_id = ? AND status = ?", reservationId, roomUnitId, "active").
		First(&existing).Error
	if err == nil {
		return &existing, nil
	}

	n, _ := rand.Int(rand.Reader, big.NewInt(900000))
	pin := fmt.Sprintf("%06d", n.Int64()+100000)
	now := time.Now()

	cred := &smartlock.RoomAccessCredential{
		Id:              uuid.New().String(),
		ReservationId:   &reservationId,
		RoomUnitId:      roomUnitId,
		GuestId:         guestId,
		CredentialType:  "passcode",
		CredentialValue: pin,
		ValidFrom:       validFrom,
		ValidUntil:      validUntil,
		Status:          "active",
		SyncStatus:      "synced",
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := r.db.Create(cred).Error; err != nil {
		return nil, err
	}
	return cred, nil
}

func (r *reservationRepo) RevokeReservationCredentials(reservationId string) error {
	if reservationId == "" {
		return nil
	}
	return r.db.Model(&smartlock.RoomAccessCredential{}).
		Where("reservation_id = ? AND status = ?", reservationId, "active").
		Updates(map[string]interface{}{
			"status":     "revoked",
			"updated_at": time.Now(),
		}).Error
}

func (r *reservationRepo) GetLogsByReservationId(reservationId string) ([]ReservationLog, error) {
	var logs []ReservationLog
	err := r.db.Where("reservation_id = ?", reservationId).Order("timestamp asc").Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}

func (r *reservationRepo) CreateLog(log *ReservationLog) error {
	return r.db.Create(log).Error
}

func (r *reservationRepo) DeleteLog(id string) error {
	return r.db.Where("id = ?", id).Delete(&ReservationLog{}).Error
}

func (r *reservationRepo) GetItemsByReservationId(reservationId string) ([]ReservationItem, error) {
	var items []ReservationItem
	err := r.db.Where("reservation_id = ?", reservationId).Order("stay_date asc").Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *reservationRepo) CreateItem(item *ReservationItem) error {
	return r.db.Create(item).Error
}

func (r *reservationRepo) DeleteItem(id string) error {
	return r.db.Where("id = ?", id).Delete(&ReservationItem{}).Error
}
