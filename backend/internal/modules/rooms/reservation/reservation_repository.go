package reservation

import (
	"citramascoweb-backend/internal/modules/rooms/channel"
	"citramascoweb-backend/internal/modules/crm/guest"
	"citramascoweb-backend/internal/modules/accounting/payment"
	"citramascoweb-backend/internal/modules/accounting/payment_method"
	"citramascoweb-backend/internal/modules/rooms/pricing"
	"citramascoweb-backend/internal/modules/rooms/room"
	"citramascoweb-backend/internal/modules/rooms/rate"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"citramascoweb-backend/internal/modules/rooms/smartlock"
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
	GetCurrentByRoomUnitId(roomUnitId string) (*Reservation, error)
	GetCurrentByRoomNumber(roomNumber string) (*Reservation, error)
	Create(reservation *Reservation) error
	Update(reservation *Reservation, id string) error
	ReplaceRooms(reservationId string, rooms []ReservationRoom) error
	ReplaceGuests(reservationId string, guests []ReservationGuest) error
	ReplaceExtras(reservationId string, extras []ReservationExtra) error
	Delete(id string) error
	GetByStatus(status string) ([]Reservation, error)
	GetByMemberId(memberId string) ([]Reservation, error)
	FindMemberIdByGuestOrEmail(guestId *string, email string) (*string, error)
	ApproveReservation(id string) error
	CancelReservation(id string) error
	RejectReservation(id string) error
	CheckAvailability(checkInDate time.Time, checkOutDate time.Time) ([]rooms.Room, error)
	GetAvailableRoomUnits(roomId string, checkInDate time.Time, checkOutDate time.Time, excludeReservationId string) ([]unit.RoomUnit, error)
	GetAllRoomUnitsWithStatus(roomId string, checkInDate time.Time, checkOutDate time.Time, excludeReservationId string) ([]unit.RoomUnit, error)
	GetRoomUnitById(id string) (*unit.RoomUnit, error)
	IsRoomUnitAvailable(roomUnitId string, checkInDate time.Time, checkOutDate time.Time, excludeReservationId string) (bool, error)
	CheckIn(id string, roomId string, userId string) error
	CheckOut(id string, roomId string, userId string) error

	// Lookup helpers for quoting & guest autofill
	GetRoomRateById(id string) (*rate.RoomRate, error)
	GetDailyRatesByRoomAndRange(roomTypeId string, startDate, endDate time.Time) ([]pricing.DailyRoomRate, error)
	GetGuestById(id string) (*guest.Guest, error)
	GetIdentityTypeByName(name string) (*guest.IdentityType, error)
	FindGuestByEmailOrPhone(email, phone string) (*guest.Guest, error)
	CreateGuestProfile(g *guest.Guest) error
	UpdateGuestProfile(g *guest.Guest) error
	GetFormOptions() (*ReservationFormOptions, error)

	// Inclusions catalog
	ListInclusions(activeOnly bool) ([]Inclusion, error)
	GetInclusionById(id string) (*Inclusion, error)
	CreateInclusion(inc *Inclusion) error
	UpdateInclusion(inc *Inclusion, id string) error
	DeleteInclusion(id string) error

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

// NewReservationRepository returns a GORM-backed ReservationRepositoryInterface using db.
func NewReservationRepository(db *gorm.DB) ReservationRepositoryInterface {
	return &reservationRepo{db: db}
}

// basePreloads attaches all standard associations and ordering used when loading Reservation records.
func (r *reservationRepo) basePreloads(q *gorm.DB) *gorm.DB {
	return q.
		Preload("Room").
		Preload("Room.Category").
		Preload("Room.Type").
		Preload("Room.BedType").
		Preload("Room.RoomRate").
		Preload("Room.Facilities").
		Preload("Room.Facilities.Facility").
		Preload("Room.Photos", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order asc, created_at asc")
		}).
		Preload("Room.Photos.BedType").
		Preload("RoomUnit").
		Preload("RoomUnit.Floor").
		Preload("RoomUnit.BedType").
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

// populateTransactionSummary derives and attaches Reservation.TransactionSummary and aliases Inclusions to Extras.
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
	res.Inclusions = res.Extras
	res.TransactionSummary = &ReservationTransactionSummary{
		TransactionStatus:   string(res.TransactionStatus),
		PaymentType:         res.PaymentType,
		PaymentMethod:       res.PaymentMethod,
		CardType:            res.CardType,
		CardNumberMasked:    res.CardNumberMasked,
		RoomTotal:           roomTotal,
		ExtraPersonTotal:    res.ExtraPersonTotal,
		ExtrasTotal:         res.ExtrasTotal,
		InclusionsTotal:     res.ExtrasTotal,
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

// GetAll returns all reservations ordered by created_at descending with associations and transaction summaries populated.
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

// GetById returns a single reservation matching id with associations and transaction summary populated.
func (r *reservationRepo) GetById(id string) (*Reservation, error) {
	var reservation Reservation
	err := r.basePreloads(r.db).Where("id = ?", id).First(&reservation).Error
	if err != nil {
		return nil, err
	}
	populateTransactionSummary(&reservation)
	return &reservation, nil
}

// GetCurrentByRoomUnitId returns the active (checked-in) reservation for a room unit.
// It checks both the reservation's direct room_unit_id and reservation_rooms.room_unit_id.
// This is used by the in-room QR service flow so the QR always resolves to the current guest.
func (r *reservationRepo) GetCurrentByRoomUnitId(roomUnitId string) (*Reservation, error) {
	if strings.TrimSpace(roomUnitId) == "" {
		return nil, fmt.Errorf("room unit id is required")
	}
	var reservation Reservation
	err := r.basePreloads(r.db).
		Where("status = ?", ReservationStatusCheckedIn).
		Where(
			"room_unit_id = ? OR EXISTS (SELECT 1 FROM reservation_rooms rr WHERE rr.reservation_id = reservations.id AND rr.room_unit_id = ? AND rr.deleted_at IS NULL)",
			roomUnitId, roomUnitId,
		).
		Order("actual_checkin_at DESC, checkin_date DESC, created_at DESC").
		First(&reservation).Error
	if err != nil {
		return nil, err
	}
	populateTransactionSummary(&reservation)
	return &reservation, nil
}

// GetCurrentByRoomNumber resolves roomNumber to a room_units ID and returns its active checked-in reservation.
func (r *reservationRepo) GetCurrentByRoomNumber(roomNumber string) (*Reservation, error) {
	roomNumber = strings.TrimSpace(roomNumber)
	if roomNumber == "" {
		return nil, fmt.Errorf("room number is required")
	}
	var roomUnitID string
	if err := r.db.Table("room_units").Select("id").Where("room_number = ? AND deleted_at IS NULL", roomNumber).Limit(1).Scan(&roomUnitID).Error; err != nil {
		return nil, err
	}
	if strings.TrimSpace(roomUnitID) == "" {
		return nil, fmt.Errorf("room unit not found")
	}
	return r.GetCurrentByRoomUnitId(roomUnitID)
}

// buildUnifiedPaymentRecord converts a ReservationPayment into a unified payment.Payment ledger entry.
func buildUnifiedPaymentRecord(res *Reservation, p ReservationPayment, payNum string) payment.Payment {
	payType := payment.PaymentTypePartial
	if res != nil && res.TotalAmount > 0 && p.Amount >= res.TotalAmount {
		payType = payment.PaymentTypeFullPayment
	} else if p.Amount > 0 {
		payType = payment.PaymentTypeDeposit
	}
	paidAt := p.PaidAt
	if paidAt.IsZero() {
		paidAt = time.Now()
	}
	payStatus := payment.PaymentStatusPaid
	if strings.EqualFold(p.Status, "pending") {
		payStatus = payment.PaymentStatusPending
	} else if strings.EqualFold(p.Status, "refunded") {
		payStatus = payment.PaymentStatusRefunded
	}
	var guestId *string
	resId := p.ReservationId
	if res != nil {
		guestId = res.GuestId
		if resId == "" {
			resId = res.Id
		}
	}
	return payment.Payment{
		Id:               uuid.New().String(),
		PaymentNumber:    payNum,
		ReservationId:    resId,
		GuestId:          guestId,
		PaymentType:      payType,
		PaymentMethod:    p.PaymentMethod,
		CardType:         p.CardType,
		CardNumberMasked: p.CardNumberMasked,
		ReferenceNumber:  p.ReferenceNumber,
		Notes:            p.Notes,
		Currency:         "IDR",
		Amount:           p.Amount,
		NetAmount:        p.Amount,
		Status:           payStatus,
		PaidAt:           &paidAt,
		HandledById:      p.HandledById,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
}

// Create persists a new reservation along with its rooms, room guests, guests, extras, and payments
// inside a database transaction, creates unified payment records, and locks active physical room units.
func (r *reservationRepo) Create(reservation *Reservation) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(
			"Room", "RoomUnit", "Channel", "Guest", "IdentityType",
			"Rooms", "Guests", "Extras", "Inclusions", "Payments", "PaymentTransactions", "Transactions", "TransactionSummary", "AccessCredentials", "Items", "Logs",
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
			payNum := fmt.Sprintf("PAY-%s-%s", time.Now().Format("20060102"), reservation.Code)
			if i > 0 {
				payNum = fmt.Sprintf("%s-%d", payNum, i+1)
			}
			unified := buildUnifiedPaymentRecord(reservation, p, payNum)
			tx.Omit("PaymentMethodRef").Create(&unified)
		}

		// Lock physical room_units when reservation covers today or is checked-in
		r.lockAssignedUnitsIfActive(tx, reservation)

		return nil
	})
}

// lockAssignedUnitsIfActive marks assigned physical room units as reserved or occupied when res is active today
// or checked-in, without overwriting dirty, maintenance, or already occupied units for non-checked-in bookings.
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

	targetUnitStatus := unit.StatusReserved
	if res.Status == ReservationStatusCheckedIn {
		targetUnitStatus = unit.StatusOccupied
	}

	seen := make(map[string]bool)
	lockUnit := func(uid string) {
		if uid == "" || seen[uid] {
			return
		}
		seen[uid] = true
		var u unit.RoomUnit
		if err := tx.Preload("RoomStatus").Where("id = ?", uid).First(&u).Error; err != nil {
			return
		}
		if res.Status != ReservationStatusCheckedIn {
			// Do not overwrite dirty, maintenance, or occupied units with "reserved"
			if unit.IsDirtyStatus(u.Status, u.RoomStatus) || unit.IsMaintenanceStatus(u.Status, u.RoomStatus) || unit.IsOccupiedStatus(u.Status, u.RoomStatus) {
				return
			}
		}
		_ = unit.SyncRoomUnitStatus(tx, uid, targetUnitStatus)
	}

	for _, rm := range res.Rooms {
		if rm.RoomUnitId != nil {
			lockUnit(*rm.RoomUnitId)
		}
	}
	if res.RoomUnitId != nil {
		lockUnit(*res.RoomUnitId)
	}
}

// Update updates all scalar fields of the reservation identified by id, omitting immutable and association fields.
func (r *reservationRepo) Update(reservation *Reservation, id string) error {
	return r.db.Model(&Reservation{}).
		Where("id = ?", id).
		Select("*").
		Omit(
			"Id", "CreatedAt", "DeletedAt",
			"Room", "RoomUnit", "Channel", "Guest", "IdentityType",
			"Rooms", "Guests", "Extras", "Inclusions", "Payments", "PaymentTransactions", "Transactions", "TransactionSummary", "AccessCredentials", "Items", "Logs",
		).
		Updates(reservation).Error
}

// ReplaceRooms replaces all reservation_rooms and room-scoped reservation_guests for reservationId inside a transaction.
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

// ReplaceGuests replaces all reservation-level (non-room-scoped) guests for reservationId inside a transaction.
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

// ReplaceExtras replaces all extras/inclusions rows for reservationId inside a transaction.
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

// Delete deletes the reservation identified by id.
func (r *reservationRepo) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&Reservation{}).Error
}

// GetByStatus returns all reservations matching status with associations and transaction summaries populated.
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

type memberLookupRow struct {
	Id      string  `gorm:"column:id"`
	GuestId *string `gorm:"column:guest_id"`
	Email   string  `gorm:"column:email"`
}

// GetByMemberId returns reservations linked to memberId directly via member_id,
// or (when a matching record exists in members) via that member's guest_id or email.
func (r *reservationRepo) GetByMemberId(memberId string) ([]Reservation, error) {
	key := strings.TrimSpace(memberId)
	if key == "" {
		return []Reservation{}, nil
	}

	var mem memberLookupRow
	found := r.db.Table("members").
		Select("id, guest_id, email").
		Where("id = ? AND deleted_at IS NULL", key).
		Limit(1).
		Scan(&mem).RowsAffected > 0

	q := r.basePreloads(r.db)
	if found {
		clauses := []string{"member_id = ?"}
		args := []interface{}{mem.Id}
		if mem.GuestId != nil && strings.TrimSpace(*mem.GuestId) != "" {
			clauses = append(clauses, "guest_id = ?")
			args = append(args, strings.TrimSpace(*mem.GuestId))
		}
		if email := strings.ToLower(strings.TrimSpace(mem.Email)); email != "" {
			clauses = append(clauses, "LOWER(email) = ?")
			args = append(args, email)
		}
		q = q.Where(strings.Join(clauses, " OR "), args...)
	} else {
		q = q.Where("member_id = ?", key)
	}

	reservations := make([]Reservation, 0)
	if err := q.Order("created_at desc").Find(&reservations).Error; err != nil {
		return nil, err
	}
	for i := range reservations {
		populateTransactionSummary(&reservations[i])
	}
	return reservations, nil
}

// FindMemberIdByGuestOrEmail resolves a registered member ID by linked guest_id
// or email so website and front-desk reservations automatically store member_id
// even when the caller omits it.
func (r *reservationRepo) FindMemberIdByGuestOrEmail(guestId *string, email string) (*string, error) {
	var clauses []string
	var args []interface{}
	if guestId != nil && strings.TrimSpace(*guestId) != "" {
		clauses = append(clauses, "guest_id = ?")
		args = append(args, strings.TrimSpace(*guestId))
	}
	if normalized := strings.ToLower(strings.TrimSpace(email)); normalized != "" {
		clauses = append(clauses, "LOWER(email) = ?")
		args = append(args, normalized)
	}
	if len(clauses) == 0 {
		return nil, nil
	}

	var row struct {
		Id string `gorm:"column:id"`
	}
	res := r.db.Table("members").
		Select("id").
		Where("deleted_at IS NULL").
		Where(strings.Join(clauses, " OR "), args...).
		Limit(1).
		Scan(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 || row.Id == "" {
		return nil, nil
	}
	id := row.Id
	return &id, nil
}

// activeBlockingStatuses returns the reservation statuses that block room and unit availability.
func activeBlockingStatuses() []ReservationStatus {
	return []ReservationStatus{
		ReservationStatusPending,
		ReservationStatusConfirmed,
		ReservationStatusApproved,
		ReservationStatusCheckedIn,
	}
}

// ApproveReservation marks the reservation approved inside a transaction and sequentially auto-assigns
// a clean physical room unit if none is currently assigned.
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
				Where("room_units.room_id = ? AND LOWER(room_units.status) IN ?", currentRes.RoomId, []string{"vc", "vacant_clean", "vacant clean", "available"}).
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

// releaseAssignedUnits resets reserved or occupied physical room units back to vacant clean,
// leaving dirty or maintenance units untouched.
func (r *reservationRepo) releaseAssignedUnits(tx *gorm.DB, currentRes *Reservation) {
	seen := make(map[string]bool)
	releaseUnit := func(uid string) {
		if uid == "" || seen[uid] {
			return
		}
		seen[uid] = true
		var u unit.RoomUnit
		if err := tx.Preload("RoomStatus").Where("id = ?", uid).First(&u).Error; err != nil {
			return
		}
		// Never overwrite dirty or maintenance units when cancelling/rejecting
		if unit.IsDirtyStatus(u.Status, u.RoomStatus) || unit.IsMaintenanceStatus(u.Status, u.RoomStatus) {
			return
		}
		if strings.EqualFold(strings.TrimSpace(u.Status), unit.StatusReserved) || unit.IsOccupiedStatus(u.Status, u.RoomStatus) {
			_ = unit.SyncRoomUnitStatus(tx, uid, unit.StatusVacantClean)
		}
	}
	if currentRes.RoomUnitId != nil {
		releaseUnit(*currentRes.RoomUnitId)
	}
	for _, rm := range currentRes.Rooms {
		if rm.RoomUnitId != nil {
			releaseUnit(*rm.RoomUnitId)
		}
	}
}

// markAssignedUnitsDirty updates all unique physical room units assigned to currentRes to the dirty status.
func (r *reservationRepo) markAssignedUnitsDirty(tx *gorm.DB, currentRes *Reservation) {
	seen := make(map[string]bool)
	if currentRes.RoomUnitId != nil && *currentRes.RoomUnitId != "" {
		seen[*currentRes.RoomUnitId] = true
		_ = unit.SyncRoomUnitStatus(tx, *currentRes.RoomUnitId, unit.StatusDirty)
	}
	for _, rm := range currentRes.Rooms {
		if rm.RoomUnitId != nil && *rm.RoomUnitId != "" && !seen[*rm.RoomUnitId] {
			seen[*rm.RoomUnitId] = true
			_ = unit.SyncRoomUnitStatus(tx, *rm.RoomUnitId, unit.StatusDirty)
		}
	}
}

// CancelReservation releases assigned physical units, clears room unit assignments,
// and marks the reservation cancelled inside a transaction.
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

// RejectReservation releases assigned physical units, clears room unit assignments,
// and marks the reservation rejected inside a transaction.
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

// CheckAvailability returns non-maintenance rooms that have capacity remaining for [checkInDate, checkOutDate)
// based on active physical room unit counts and overlapping blocking reservations.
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

// getBookedUnitIds returns a set of physical room unit IDs booked by overlapping blocking reservations
// across both reservations and reservation_rooms, excluding excludeReservationId when provided.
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

// isCheckInTodayOrPastWIB reports whether checkInDate is zero or falls on or before today in WIB (UTC+7).
func isCheckInTodayOrPastWIB(checkInDate time.Time) bool {
	if checkInDate.IsZero() {
		return true
	}
	loc := time.FixedZone("WIB", 7*3600)
	now := time.Now().In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	ci := checkInDate.In(loc)
	ciDay := time.Date(ci.Year(), ci.Month(), ci.Day(), 0, 0, 0, 0, loc)
	return !ciDay.After(today)
}

// GetRoomUnitById returns the room unit matching id with its RoomStatus and Floor associations preloaded.
func (r *reservationRepo) GetRoomUnitById(id string) (*unit.RoomUnit, error) {
	var u unit.RoomUnit
	if err := r.db.Preload("RoomStatus").Preload("Floor").Where("id = ?", id).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

// GetAvailableRoomUnits returns active, non-maintenance, unbooked physical room units for the given roomId and date range.
// When checkInDate is today or earlier (WIB), dirty and occupied units are also excluded.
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
	unit.SyncRoomUnitStatuses(units)

	bookedMap, err := r.getBookedUnitIds(checkInDate, checkOutDate, excludeReservationId)
	if err != nil {
		return nil, err
	}

	checkInNow := isCheckInTodayOrPastWIB(checkInDate)
	available := make([]unit.RoomUnit, 0, len(units))
	for _, u := range units {
		if unit.IsMaintenanceStatus(u.Status, u.RoomStatus) {
			continue
		}
		if checkInNow && (unit.IsDirtyStatus(u.Status, u.RoomStatus) || unit.IsOccupiedStatus(u.Status, u.RoomStatus)) {
			continue
		}
		if !bookedMap[u.Id] {
			u.IsAvailable = true
			u.AvailabilityStatus = "available"
			available = append(available, u)
		}
	}
	return available, nil
}

// GetAllRoomUnitsWithStatus returns all active physical room units annotated with OperationalStatus,
// IsAvailable, and AvailabilityStatus for the given roomId and date range.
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
	unit.SyncRoomUnitStatuses(units)

	bookedMap, err := r.getBookedUnitIds(checkInDate, checkOutDate, excludeReservationId)
	if err != nil {
		return nil, err
	}

	checkInNow := isCheckInTodayOrPastWIB(checkInDate)
	for i := range units {
		units[i].OperationalStatus = unit.ResolveOperationalStatus(units[i].Status, units[i].RoomStatus)

		if unit.IsMaintenanceStatus(units[i].Status, units[i].RoomStatus) {
			units[i].IsAvailable = false
			units[i].AvailabilityStatus = "maintenance"
			continue
		}
		if unit.IsDirtyStatus(units[i].Status, units[i].RoomStatus) && checkInNow {
			units[i].IsAvailable = false
			units[i].AvailabilityStatus = "dirty"
			continue
		}
		if bookedMap[units[i].Id] {
			units[i].IsAvailable = false
			units[i].AvailabilityStatus = "reserved"
			if unit.IsOccupiedStatus(units[i].Status, units[i].RoomStatus) {
				units[i].AvailabilityStatus = "occupied"
			} else {
				units[i].Status = "reserved"
			}
			continue
		}
		if checkInNow && unit.IsOccupiedStatus(units[i].Status, units[i].RoomStatus) {
			units[i].IsAvailable = false
			units[i].AvailabilityStatus = "occupied"
			continue
		}
		units[i].IsAvailable = true
		units[i].AvailabilityStatus = "available"
	}

	return units, nil
}

// IsRoomUnitAvailable reports whether roomUnitId is active, not under maintenance, and free of overlapping bookings.
// An empty roomUnitId returns true.
func (r *reservationRepo) IsRoomUnitAvailable(roomUnitId string, checkInDate time.Time, checkOutDate time.Time, excludeReservationId string) (bool, error) {
	if roomUnitId == "" {
		return true, nil
	}
	var u unit.RoomUnit
	if err := r.db.Preload("RoomStatus").Where("id = ?", roomUnitId).First(&u).Error; err != nil {
		return false, err
	}
	u.SyncStatusFromRoomStatus()
	if !u.IsActive || unit.IsMaintenanceStatus(u.Status, u.RoomStatus) {
		return false, nil
	}
	bookedMap, err := r.getBookedUnitIds(checkInDate, checkOutDate, excludeReservationId)
	if err != nil {
		return false, err
	}
	return !bookedMap[roomUnitId], nil
}

// CheckIn transitions the reservation to checked-in inside a transaction, auto-assigning a clean unit if needed,
// validating that all assigned units are ready, writing a check_in log entry, and marking units and room Occupied.
func (r *reservationRepo) CheckIn(id string, roomId string, userId string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		loc, _ := time.LoadLocation("Asia/Jakarta")
		now := time.Now().In(loc)
		isEarly := now.Hour() < 14

		var currentRes Reservation
		if err := tx.Preload("Rooms").Where("id = ?", id).First(&currentRes).Error; err != nil {
			return err
		}

		unitIds := make([]string, 0)
		seenUnits := make(map[string]bool)
		addUnit := func(uid *string) {
			if uid != nil && *uid != "" && !seenUnits[*uid] {
				seenUnits[*uid] = true
				unitIds = append(unitIds, *uid)
			}
		}
		addUnit(currentRes.RoomUnitId)
		for _, rm := range currentRes.Rooms {
			addUnit(rm.RoomUnitId)
		}

		var assignedUnitId *string
		if len(unitIds) > 0 {
			uId := unitIds[0]
			assignedUnitId = &uId
		} else {
			// Auto-assign physical clean unbooked unit sequentially if not yet assigned
			var cleanUnits []unit.RoomUnit
			err := tx.Model(&unit.RoomUnit{}).
				Joins("LEFT JOIN floors ON floors.id = room_units.floor_id").
				Where("room_units.room_id = ? AND room_units.is_active = ? AND LOWER(room_units.status) IN ?", roomId, true, []string{"available", "vc", "vacant_clean", "vacant clean"}).
				Order("floors.floor_number ASC, room_units.room_number ASC").
				Find(&cleanUnits).Error

			if err == nil && len(cleanUnits) > 0 {
				var ci, co time.Time
				if currentRes.CheckinDate != nil {
					ci = time.Time(*currentRes.CheckinDate)
				}
				if currentRes.CheckoutDate != nil {
					co = time.Time(*currentRes.CheckoutDate)
				}
				bookedMap, _ := r.getBookedUnitIds(ci, co, id)
				for _, cu := range cleanUnits {
					if !bookedMap[cu.Id] {
						uId := cu.Id
						assignedUnitId = &uId
						unitIds = append(unitIds, uId)
						seenUnits[uId] = true
						break
					}
				}
			}

			if len(unitIds) == 0 {
				var dirtyCount int64
				tx.Table("room_units").
					Where("room_id = ? AND is_active = ? AND LOWER(status) IN ?", roomId, true, []string{"dirty", "vd", "od", "vacant_dirty", "vacant dirty", "occupied_dirty"}).
					Count(&dirtyCount)
				if dirtyCount > 0 {
					return fmt.Errorf("this room can't be used when the room is dirty")
				}
				return fmt.Errorf("no clean available room unit found for check-in")
			}
		}

		// Validate every target room unit before allowing check-in
		for _, uid := range unitIds {
			var u unit.RoomUnit
			if err := tx.Preload("RoomStatus").Where("id = ?", uid).First(&u).Error; err != nil {
				return fmt.Errorf("assigned room unit not found: %w", err)
			}
			if unit.IsDirtyStatus(u.Status, u.RoomStatus) {
				return fmt.Errorf("this room can't be used when the room is dirty (Room %s)", u.RoomNumber)
			}
			if !u.IsActive || unit.IsMaintenanceStatus(u.Status, u.RoomStatus) {
				return fmt.Errorf("room %s can't be used while under maintenance", u.RoomNumber)
			}
			if unit.IsOccupiedStatus(u.Status, u.RoomStatus) {
				return fmt.Errorf("room %s is currently occupied", u.RoomNumber)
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

		// Mark all assigned units Occupied
		for _, uid := range unitIds {
			if err := unit.SyncRoomUnitStatus(tx, uid, unit.StatusOccupied); err != nil {
				return err
			}
		}
		for i, rm := range currentRes.Rooms {
			if (rm.RoomUnitId == nil || *rm.RoomUnitId == "") && i == 0 && assignedUnitId != nil && *assignedUnitId != "" {
				tx.Model(&ReservationRoom{}).Where("id = ?", rm.Id).Update("room_unit_id", *assignedUnitId)
			}
		}

		if err := tx.Table("rooms").Where("id = ?", roomId).Update("status", "Occupied").Error; err != nil {
			return err
		}
		return nil
	})
}

// CheckOut transitions the reservation to checked-out inside a transaction, marks assigned units dirty,
// writes a check_out log entry, and sets the room status back to active.
func (r *reservationRepo) CheckOut(id string, roomId string, userId string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()

		var currentRes Reservation
		if err := tx.Preload("Rooms").Where("id = ?", id).First(&currentRes).Error; err == nil {
			r.markAssignedUnitsDirty(tx, &currentRes)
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
			Notes:         "Guest Check-out - Room marked Dirty",
			HandledById:   handledById,
			CreatedAt:     now,
		}
		if err := tx.Create(&logEntry).Error; err != nil {
			return err
		}

		if err := tx.Table("rooms").Where("id = ?", roomId).Update("status", "active").Error; err != nil {
			return err
		}
		return nil
	})
}

// ---------------------------------------------------------------------------
// Lookup helpers for quoting & guest autofill
// ---------------------------------------------------------------------------

// GetRoomRateById returns the room rate matching id.
func (r *reservationRepo) GetRoomRateById(id string) (*rate.RoomRate, error) {
	var rr rate.RoomRate
	if err := r.db.Where("id = ?", id).First(&rr).Error; err != nil {
		return nil, err
	}
	return &rr, nil
}

// GetDailyRatesByRoomAndRange returns dynamic daily room rates for roomTypeId over [startDate, endDate).
func (r *reservationRepo) GetDailyRatesByRoomAndRange(roomTypeId string, startDate, endDate time.Time) ([]pricing.DailyRoomRate, error) {
	var rates []pricing.DailyRoomRate
	err := r.db.Where("room_type_id = ? AND date >= ? AND date < ?", roomTypeId, startDate, endDate).
		Order("date asc").
		Find(&rates).Error
	return rates, err
}

// GetGuestById returns the guest profile matching id with its IdentityType preloaded.
func (r *reservationRepo) GetGuestById(id string) (*guest.Guest, error) {
	var g guest.Guest
	if err := r.db.Preload("IdentityType").Where("id = ?", id).First(&g).Error; err != nil {
		return nil, err
	}
	return &g, nil
}

// FindGuestByEmailOrPhone returns the first guest matching email or phone, or gorm.ErrRecordNotFound if both are empty.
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

// CreateGuestProfile inserts a new guest profile record g.
func (r *reservationRepo) CreateGuestProfile(g *guest.Guest) error {
	return r.db.Create(g).Error
}

// UpdateGuestProfile saves updates to the guest profile record g.
func (r *reservationRepo) UpdateGuestProfile(g *guest.Guest) error {
	return r.db.Save(g).Error
}

// GetIdentityTypeByName returns the non-deleted identity type matching name case-insensitively.
func (r *reservationRepo) GetIdentityTypeByName(name string) (*guest.IdentityType, error) {
	var idType guest.IdentityType
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, gorm.ErrRecordNotFound
	}
	if err := r.db.Where("LOWER(name) = ? AND deleted_at IS NULL", strings.ToLower(trimmed)).First(&idType).Error; err != nil {
		return nil, err
	}
	return &idType, nil
}

// GetFormOptions loads rooms, identity types, active payment methods, channels, active inclusions,
// and static option lists for populating the reservation form.
func (r *reservationRepo) GetFormOptions() (*ReservationFormOptions, error) {
	var rms []rooms.Room
	_ = r.db.Preload("Category").Preload("Type").Preload("RoomRate").Where("deleted_at IS NULL").Order("name asc").Find(&rms).Error

	var idTypes []guest.IdentityType
	_ = r.db.Where("deleted_at IS NULL").Order("name asc").Find(&idTypes).Error

	var payMethods []payment_method.PaymentMethod
	_ = r.db.Where("is_active = ? AND deleted_at IS NULL", true).Order("sort_order asc, name asc").Find(&payMethods).Error

	var channels []channel.Channel
	_ = r.db.Order("name asc").Find(&channels).Error

	var inclusions []Inclusion
	_ = r.db.Where("is_active = ? AND deleted_at IS NULL", true).Order("sort_order asc, name asc").Find(&inclusions).Error

	return &ReservationFormOptions{
		Rooms:               rms,
		IdentityTypes:       idTypes,
		PaymentMethods:      payMethods,
		Channels:            channels,
		Inclusions:          inclusions,
		RatePlans:           []string{"Standard rate", "Corporate rate", "Promo rate", "Member rate"},
		PaymentTypes:        []string{"Credit Card", "Debit Card", "Bank Transfer", "Cash", "QRIS / E-Wallet", "OTA Collect"},
		CardBrands:          []string{"Visa", "Mastercard", "JCB", "Amex"},
		BookingStatuses:     []string{string(ReservationStatusConfirmed), string(ReservationStatusPending), string(ReservationStatusCheckedIn)},
		Sources:             []string{"Personal", "Direct / Walk-in", "Website", "Corporate", "Travel Agent", "Traveloka", "Booking.com", "Agoda"},
		StandardCheckInTime: "14:00",
		DefaultTaxRate:      11.0,
	}, nil
}

// ListInclusions returns inclusion catalog items ordered by sort_order and name, optionally filtered to active items.
func (r *reservationRepo) ListInclusions(activeOnly bool) ([]Inclusion, error) {
	var list []Inclusion
	q := r.db.Model(&Inclusion{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	err := q.Order("sort_order asc, name asc").Find(&list).Error
	return list, err
}

// GetInclusionById returns the inclusion catalog item matching id.
func (r *reservationRepo) GetInclusionById(id string) (*Inclusion, error) {
	var inc Inclusion
	if err := r.db.Where("id = ?", id).First(&inc).Error; err != nil {
		return nil, err
	}
	return &inc, nil
}

// CreateInclusion inserts a new inclusion catalog item inc.
func (r *reservationRepo) CreateInclusion(inc *Inclusion) error {
	return r.db.Create(inc).Error
}

// UpdateInclusion saves updates to the inclusion catalog item identified by id.
func (r *reservationRepo) UpdateInclusion(inc *Inclusion, id string) error {
	return r.db.Model(&Inclusion{}).Where("id = ?", id).Save(inc).Error
}

// DeleteInclusion deletes the inclusion catalog item identified by id.
func (r *reservationRepo) DeleteInclusion(id string) error {
	return r.db.Where("id = ?", id).Delete(&Inclusion{}).Error
}

// ---------------------------------------------------------------------------
// Extras, Guests, Payments, Logs & Items
// ---------------------------------------------------------------------------

// GetExtrasByReservationId returns all extras/inclusions for reservationId ordered by created_at ascending.
func (r *reservationRepo) GetExtrasByReservationId(reservationId string) ([]ReservationExtra, error) {
	var extras []ReservationExtra
	err := r.db.Where("reservation_id = ?", reservationId).Order("created_at asc").Find(&extras).Error
	return extras, err
}

// CreateExtra inserts a new ReservationExtra record.
func (r *reservationRepo) CreateExtra(extra *ReservationExtra) error {
	return r.db.Create(extra).Error
}

// DeleteExtra deletes the ReservationExtra record identified by id.
func (r *reservationRepo) DeleteExtra(id string) error {
	return r.db.Where("id = ?", id).Delete(&ReservationExtra{}).Error
}

// GetGuestsByReservationId returns all reservation guest rows for reservationId ordered by created_at ascending.
func (r *reservationRepo) GetGuestsByReservationId(reservationId string) ([]ReservationGuest, error) {
	var guests []ReservationGuest
	err := r.db.Where("reservation_id = ?", reservationId).Order("created_at asc").Find(&guests).Error
	return guests, err
}

// CreateReservationGuest inserts a new ReservationGuest record.
func (r *reservationRepo) CreateReservationGuest(g *ReservationGuest) error {
	return r.db.Create(g).Error
}

// DeleteReservationGuest deletes the ReservationGuest record identified by id.
func (r *reservationRepo) DeleteReservationGuest(id string) error {
	return r.db.Where("id = ?", id).Delete(&ReservationGuest{}).Error
}

// GetPaymentsByReservationId returns all reservation payments for reservationId ordered by paid_at descending.
func (r *reservationRepo) GetPaymentsByReservationId(reservationId string) ([]ReservationPayment, error) {
	var payments []ReservationPayment
	err := r.db.Where("reservation_id = ?", reservationId).Order("paid_at desc").Find(&payments).Error
	return payments, err
}

// GetPaymentById returns the ReservationPayment record matching id.
func (r *reservationRepo) GetPaymentById(id string) (*ReservationPayment, error) {
	var p ReservationPayment
	if err := r.db.Where("id = ?", id).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// CreatePayment inserts a ReservationPayment and a corresponding unified payment.Payment record inside a transaction.
func (r *reservationRepo) CreatePayment(p *ReservationPayment) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(p).Error; err != nil {
			return err
		}
		var res Reservation
		var resPtr *Reservation
		code := p.ReservationId
		if err := tx.Where("id = ?", p.ReservationId).First(&res).Error; err == nil {
			resPtr = &res
			if res.Code != "" {
				code = res.Code
			}
		}
		var existingCount int64
		tx.Model(&payment.Payment{}).Where("reservation_id = ?", p.ReservationId).Count(&existingCount)
		payNum := fmt.Sprintf("PAY-%s-%s", time.Now().Format("20060102"), code)
		if existingCount > 0 {
			payNum = fmt.Sprintf("%s-%d", payNum, existingCount+1)
		}
		unified := buildUnifiedPaymentRecord(resPtr, *p, payNum)
		tx.Omit("PaymentMethodRef").Create(&unified)
		return nil
	})
}

// DeletePayment deletes the ReservationPayment record identified by id.
func (r *reservationRepo) DeletePayment(id string) error {
	return r.db.Where("id = ?", id).Delete(&ReservationPayment{}).Error
}

// ---------------------------------------------------------------------------
// SmartLock Key Access Credentials
// ---------------------------------------------------------------------------

// EnsureAccessCredential returns an existing active smartlock credential for (reservationId, roomUnitId)
// or creates a new 6-digit passcode credential valid over [validFrom, validUntil].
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

// RevokeReservationCredentials marks all active smartlock access credentials for reservationId as revoked.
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

// GetLogsByReservationId returns all ReservationLog records for reservationId ordered by timestamp ascending.
func (r *reservationRepo) GetLogsByReservationId(reservationId string) ([]ReservationLog, error) {
	var logs []ReservationLog
	err := r.db.Where("reservation_id = ?", reservationId).Order("timestamp asc").Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}

// CreateLog inserts a new ReservationLog record.
func (r *reservationRepo) CreateLog(log *ReservationLog) error {
	return r.db.Create(log).Error
}

// DeleteLog deletes the ReservationLog record identified by id.
func (r *reservationRepo) DeleteLog(id string) error {
	return r.db.Where("id = ?", id).Delete(&ReservationLog{}).Error
}

// GetItemsByReservationId returns all ReservationItem records for reservationId ordered by stay_date ascending.
func (r *reservationRepo) GetItemsByReservationId(reservationId string) ([]ReservationItem, error) {
	var items []ReservationItem
	err := r.db.Where("reservation_id = ?", reservationId).Order("stay_date asc").Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// CreateItem inserts a new ReservationItem record.
func (r *reservationRepo) CreateItem(item *ReservationItem) error {
	return r.db.Create(item).Error
}

// DeleteItem deletes the ReservationItem record identified by id.
func (r *reservationRepo) DeleteItem(id string) error {
	return r.db.Where("id = ?", id).Delete(&ReservationItem{}).Error
}
