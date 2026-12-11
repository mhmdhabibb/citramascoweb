package unit

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

type RoomUnitRepositoryInterface interface {
	GetAll() ([]RoomUnit, error)
	GetById(id string) (*RoomUnit, error)
	GetByRoomNumber(roomNumber string) (*RoomUnit, error)
	GetByRoomId(roomId string) ([]RoomUnit, error)
	GetByFloorId(floorId string) ([]RoomUnit, error)
	GetByFilterWithDates(roomId, floorId string, checkInDate, checkOutDate *time.Time) ([]RoomUnit, error)
	GetNextAvailableUnit(roomId string) (*RoomUnit, error)
	Create(unit *RoomUnit) error
	Update(unit *RoomUnit, id string) error
	UpdateStatus(id string, status string) error
	UpdateRoomStatusId(id string, statusId *string) error
	Delete(id string) error

	// RoomStatus operations
	GetAllStatuses() ([]RoomStatus, error)
	GetStatusById(id string) (*RoomStatus, error)
	GetStatusByCode(code string) (*RoomStatus, error)
	CreateStatus(status *RoomStatus) error
	UpdateStatusModel(status *RoomStatus, id string) error
	DeleteStatus(id string) error
}

type roomUnitRepository struct {
	db *gorm.DB
}

func NewRoomUnitRepository(db *gorm.DB) RoomUnitRepositoryInterface {
	return &roomUnitRepository{db: db}
}

func (r *roomUnitRepository) GetAll() ([]RoomUnit, error) {
	var units []RoomUnit
	err := r.db.Preload("Room").Preload("Room.Category").Preload("Room.Type").Preload("Floor").Preload("RoomStatus").Order("room_number asc").Find(&units).Error
	if err != nil {
		return nil, err
	}
	SyncRoomUnitStatuses(units)
	return units, nil
}

func (r *roomUnitRepository) GetById(id string) (*RoomUnit, error) {
	var unit RoomUnit
	err := r.db.Preload("Room").Preload("Room.Category").Preload("Room.Type").Preload("Floor").Preload("RoomStatus").Where("id = ?", id).First(&unit).Error
	if err != nil {
		return nil, err
	}
	unit.SyncStatusFromRoomStatus()
	return &unit, nil
}

func (r *roomUnitRepository) GetByRoomNumber(roomNumber string) (*RoomUnit, error) {
	var unit RoomUnit
	err := r.db.Preload("Room").Preload("Floor").Preload("RoomStatus").Where("room_number = ?", roomNumber).First(&unit).Error
	if err != nil {
		return nil, err
	}
	unit.SyncStatusFromRoomStatus()
	return &unit, nil
}

func (r *roomUnitRepository) GetByRoomId(roomId string) ([]RoomUnit, error) {
	var units []RoomUnit
	err := r.db.Preload("Room").Preload("Floor").Preload("RoomStatus").Where("room_id = ?", roomId).Order("room_number asc").Find(&units).Error
	if err != nil {
		return nil, err
	}
	SyncRoomUnitStatuses(units)
	return units, nil
}

func (r *roomUnitRepository) GetByFloorId(floorId string) ([]RoomUnit, error) {
	var units []RoomUnit
	err := r.db.Preload("Room").Preload("Floor").Preload("RoomStatus").Where("floor_id = ?", floorId).Order("room_number asc").Find(&units).Error
	if err != nil {
		return nil, err
	}
	SyncRoomUnitStatuses(units)
	return units, nil
}

func (r *roomUnitRepository) GetByFilterWithDates(roomId, floorId string, checkInDate, checkOutDate *time.Time) ([]RoomUnit, error) {
	var units []RoomUnit
	q := r.db.Preload("Room").Preload("Floor").Preload("RoomStatus")
	if roomId != "" {
		q = q.Where("room_id = ?", roomId)
	}
	if floorId != "" {
		q = q.Where("floor_id = ?", floorId)
	}
	if err := q.Order("room_number asc").Find(&units).Error; err != nil {
		return nil, err
	}
	SyncRoomUnitStatuses(units)

	bookedStatusMap := make(map[string]string)
	if checkInDate != nil && checkOutDate != nil {
		activeStatuses := []string{"pending", "confirmed", "approved", "checked-in"}
		type bookedRow struct {
			RoomUnitId string
			Status     string
		}
		var legacyRows []bookedRow
		r.db.Table("reservations").
			Select("room_unit_id, status").
			Where("deleted_at IS NULL AND room_unit_id IS NOT NULL AND room_unit_id != ''").
			Where("checkin_date < ? AND checkout_date > ? AND status IN ?", *checkOutDate, *checkInDate, activeStatuses).
			Scan(&legacyRows)
		for _, row := range legacyRows {
			bookedStatusMap[row.RoomUnitId] = row.Status
		}

		var rrRows []bookedRow
		r.db.Table("reservation_rooms").
			Select("reservation_rooms.room_unit_id, reservations.status").
			Joins("JOIN reservations ON reservations.id = reservation_rooms.reservation_id").
			Where("reservations.deleted_at IS NULL AND reservation_rooms.room_unit_id IS NOT NULL AND reservation_rooms.room_unit_id != ''").
			Where("reservations.checkin_date < ? AND reservations.checkout_date > ? AND reservations.status IN ?", *checkOutDate, *checkInDate, activeStatuses).
			Scan(&rrRows)
		for _, row := range rrRows {
			bookedStatusMap[row.RoomUnitId] = row.Status
		}
	}

	for i := range units {
		units[i].OperationalStatus = ResolveOperationalStatus(units[i].Status, units[i].RoomStatus)

		if IsMaintenanceStatus(units[i].Status, units[i].RoomStatus) || !units[i].IsActive {
			units[i].IsAvailable = false
			units[i].AvailabilityStatus = "maintenance"
			continue
		}

		isCheckInTodayOrPast := checkInDate == nil
		if checkInDate != nil {
			loc := time.FixedZone("WIB", 7*3600)
			now := time.Now().In(loc)
			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
			ciInLoc := checkInDate.In(loc)
			ciDay := time.Date(ciInLoc.Year(), ciInLoc.Month(), ciInLoc.Day(), 0, 0, 0, 0, loc)
			if !ciDay.After(today) {
				isCheckInTodayOrPast = true
			}
		}

		if IsDirtyStatus(units[i].Status, units[i].RoomStatus) && isCheckInTodayOrPast {
			units[i].IsAvailable = false
			units[i].AvailabilityStatus = "dirty"
			continue
		}

		if resStatus, booked := bookedStatusMap[units[i].Id]; booked {
			units[i].IsAvailable = false
			if strings.EqualFold(resStatus, "checked-in") {
				units[i].AvailabilityStatus = "occupied"
			} else {
				units[i].AvailabilityStatus = "reserved"
			}
			continue
		}

		if checkInDate == nil && (IsOccupiedStatus(units[i].Status, units[i].RoomStatus) || strings.EqualFold(strings.TrimSpace(units[i].Status), "reserved")) {
			units[i].IsAvailable = false
			units[i].AvailabilityStatus = strings.ToLower(strings.TrimSpace(units[i].Status))
			continue
		}

		units[i].IsAvailable = true
		units[i].AvailabilityStatus = "available"
	}

	return units, nil
}

// GetNextAvailableUnit mencari kamar kosong pertama secara berurutan (Lantai terendah & No Kamar terkecil dulu)
func (r *roomUnitRepository) GetNextAvailableUnit(roomId string) (*RoomUnit, error) {
	var unit RoomUnit
	err := r.db.Joins("LEFT JOIN floors ON floors.id = room_units.floor_id").
		Preload("Room").Preload("Floor").Preload("RoomStatus").
		Where("room_units.room_id = ? AND LOWER(room_units.status) IN ?", roomId, []string{"vc", "vacant_clean", "vacant clean", "available"}).
		Order("floors.floor_number ASC, room_units.room_number ASC").
		First(&unit).Error
	if err != nil {
		return nil, err
	}
	unit.SyncStatusFromRoomStatus()
	return &unit, nil
}

func (r *roomUnitRepository) Create(unit *RoomUnit) error {
	return r.db.Create(unit).Error
}

func (r *roomUnitRepository) Update(unit *RoomUnit, id string) error {
	return r.db.Model(&RoomUnit{}).Where("id = ?", id).Updates(unit).Error
}

func (r *roomUnitRepository) UpdateStatus(id string, status string) error {
	return r.db.Model(&RoomUnit{}).Where("id = ?", id).Update("status", status).Error
}

func (r *roomUnitRepository) UpdateRoomStatusId(id string, statusId *string) error {
	return r.db.Model(&RoomUnit{}).Where("id = ?", id).Update("room_status_id", statusId).Error
}

func (r *roomUnitRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&RoomUnit{}).Error
}

// ---------------------------------------------------------------------------
// RoomStatus CRUD
// ---------------------------------------------------------------------------

func (r *roomUnitRepository) GetAllStatuses() ([]RoomStatus, error) {
	var statuses []RoomStatus
	err := r.db.Order("code asc").Find(&statuses).Error
	if err != nil {
		return nil, err
	}
	return statuses, nil
}

func (r *roomUnitRepository) GetStatusById(id string) (*RoomStatus, error) {
	var status RoomStatus
	err := r.db.Where("id = ?", id).First(&status).Error
	if err != nil {
		return nil, err
	}
	return &status, nil
}

func (r *roomUnitRepository) GetStatusByCode(code string) (*RoomStatus, error) {
	var status RoomStatus
	err := r.db.Where("code = ?", code).First(&status).Error
	if err != nil {
		return nil, err
	}
	return &status, nil
}

func (r *roomUnitRepository) CreateStatus(status *RoomStatus) error {
	return r.db.Create(status).Error
}

func (r *roomUnitRepository) UpdateStatusModel(status *RoomStatus, id string) error {
	return r.db.Model(&RoomStatus{}).Where("id = ?", id).Updates(status).Error
}

func (r *roomUnitRepository) DeleteStatus(id string) error {
	return r.db.Where("id = ?", id).Delete(&RoomStatus{}).Error
}
