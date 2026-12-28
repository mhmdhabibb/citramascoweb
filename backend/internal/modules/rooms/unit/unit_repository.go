package unit

import (
	"citramascoweb-backend/internal/modules/rooms/types"
	"strings"
	"time"

	"gorm.io/gorm"
)

type RoomUnitRepositoryInterface interface {
	GetAll() ([]RoomUnit, error)
	GetById(id string) (*RoomUnit, error)
	GetByRoomNumber(roomNumber string) (*RoomUnit, error)
	GetExistingRoomNumbers(roomNumbers []string) ([]string, error)
	GetByRoomId(roomId string) ([]RoomUnit, error)
	GetByFloorId(floorId string) ([]RoomUnit, error)
	GetByFilterWithDates(roomId, floorId string, checkInDate, checkOutDate *time.Time) ([]RoomUnit, error)
	GetNextAvailableUnit(roomId string) (*RoomUnit, error)
	Create(unit *RoomUnit) error
	CreateBulk(units []*RoomUnit) error
	Update(unit *RoomUnit, id string) error
	UpdateStatus(id string, status string) error
	UpdateRoomStatusId(id string, statusId *string) error
	ForceUpdateAllStatus(statusId string, statusCode string) (int64, error)
	Delete(id string) error

	// BedType lookup
	GetBedTypeById(id string) (*types.BedType, error)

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

// NewRoomUnitRepository returns a GORM-backed RoomUnitRepositoryInterface using db.
func NewRoomUnitRepository(db *gorm.DB) RoomUnitRepositoryInterface {
	return &roomUnitRepository{db: db}
}

// GetAll returns all room units ordered by room_number ascending with Room,
// Floor, BedType, and RoomStatus preloaded and status codes synced.
func (r *roomUnitRepository) GetAll() ([]RoomUnit, error) {
	var units []RoomUnit
	err := r.db.Preload("Room").Preload("Room.Category").Preload("Room.Type").Preload("Floor").Preload("BedType").Preload("RoomStatus").Order("room_number asc").Find(&units).Error
	if err != nil {
		return nil, err
	}
	SyncRoomUnitStatuses(units)
	return units, nil
}

// GetById fetches a single room unit by id with related Room, Floor, BedType,
// and RoomStatus associations preloaded and status synced.
func (r *roomUnitRepository) GetById(id string) (*RoomUnit, error) {
	var unit RoomUnit
	err := r.db.Preload("Room").Preload("Room.Category").Preload("Room.Type").Preload("Floor").Preload("BedType").Preload("RoomStatus").Where("id = ?", id).First(&unit).Error
	if err != nil {
		return nil, err
	}
	unit.SyncStatusFromRoomStatus()
	return &unit, nil
}

// GetByRoomNumber fetches a single room unit by room_number with associations
// preloaded and status synced.
func (r *roomUnitRepository) GetByRoomNumber(roomNumber string) (*RoomUnit, error) {
	var unit RoomUnit
	err := r.db.Preload("Room").Preload("Floor").Preload("BedType").Preload("RoomStatus").Where("room_number = ?", roomNumber).First(&unit).Error
	if err != nil {
		return nil, err
	}
	unit.SyncStatusFromRoomStatus()
	return &unit, nil
}

// GetByRoomId returns all room units for roomId ordered by room_number ascending
// with associations preloaded and statuses synced.
func (r *roomUnitRepository) GetByRoomId(roomId string) ([]RoomUnit, error) {
	var units []RoomUnit
	err := r.db.Preload("Room").Preload("Floor").Preload("BedType").Preload("RoomStatus").Where("room_id = ?", roomId).Order("room_number asc").Find(&units).Error
	if err != nil {
		return nil, err
	}
	SyncRoomUnitStatuses(units)
	return units, nil
}

// GetByFloorId returns all room units on floorId ordered by room_number ascending
// with associations preloaded and statuses synced.
func (r *roomUnitRepository) GetByFloorId(floorId string) ([]RoomUnit, error) {
	var units []RoomUnit
	err := r.db.Preload("Room").Preload("Floor").Preload("BedType").Preload("RoomStatus").Where("floor_id = ?", floorId).Order("room_number asc").Find(&units).Error
	if err != nil {
		return nil, err
	}
	SyncRoomUnitStatuses(units)
	return units, nil
}

// GetByFilterWithDates filters room units by optional roomId and floorId,
// queries active reservations when dates are provided, and computes each unit's
// OperationalStatus, IsAvailable, and AvailabilityStatus.
func (r *roomUnitRepository) GetByFilterWithDates(roomId, floorId string, checkInDate, checkOutDate *time.Time) ([]RoomUnit, error) {
	var units []RoomUnit
	q := r.db.Preload("Room").Preload("Floor").Preload("BedType").Preload("RoomStatus")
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

// GetNextAvailableUnit returns the first vacant clean unit for roomId ordered
// by lowest floor number and then lowest room number.
func (r *roomUnitRepository) GetNextAvailableUnit(roomId string) (*RoomUnit, error) {
	var unit RoomUnit
	err := r.db.Joins("LEFT JOIN floors ON floors.id = room_units.floor_id").
		Preload("Room").Preload("Floor").Preload("BedType").Preload("RoomStatus").
		Where("room_units.room_id = ? AND LOWER(room_units.status) IN ?", roomId, []string{"vc", "vacant_clean", "vacant clean", "available"}).
		Order("floors.floor_number ASC, room_units.room_number ASC").
		First(&unit).Error
	if err != nil {
		return nil, err
	}
	unit.SyncStatusFromRoomStatus()
	return &unit, nil
}

// GetExistingRoomNumbers returns room numbers from roomNumbers that already exist
// (case-insensitive) in the room_units table.
func (r *roomUnitRepository) GetExistingRoomNumbers(roomNumbers []string) ([]string, error) {
	if len(roomNumbers) == 0 {
		return nil, nil
	}
	lowered := make([]string, 0, len(roomNumbers))
	for _, num := range roomNumbers {
		if v := strings.ToLower(strings.TrimSpace(num)); v != "" {
			lowered = append(lowered, v)
		}
	}
	if len(lowered) == 0 {
		return nil, nil
	}
	var existing []string
	err := r.db.Model(&RoomUnit{}).
		Where("LOWER(room_number) IN ?", lowered).
		Pluck("room_number", &existing).Error
	return existing, err
}

// Create inserts a new room unit record into the database.
func (r *roomUnitRepository) Create(unit *RoomUnit) error {
	return r.db.Omit("Room", "Floor", "BedType", "RoomStatus").Create(unit).Error
}

// CreateBulk inserts multiple room units inside a single transaction.
func (r *roomUnitRepository) CreateBulk(units []*RoomUnit) error {
	if len(units) == 0 {
		return nil
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		return tx.Omit("Room", "Floor", "BedType", "RoomStatus").CreateInBatches(units, 100).Error
	})
}

// Update updates the room unit record matching id with non-zero fields from unit.
func (r *roomUnitRepository) Update(unit *RoomUnit, id string) error {
	return r.db.Model(&RoomUnit{}).Omit("Room", "Floor", "BedType", "RoomStatus").Where("id = ?", id).Updates(unit).Error
}

// UpdateStatus updates only the status column of the room unit matching id.
func (r *roomUnitRepository) UpdateStatus(id string, status string) error {
	return r.db.Model(&RoomUnit{}).Where("id = ?", id).Update("status", status).Error
}

// UpdateRoomStatusId updates only the room_status_id foreign key for unit id.
func (r *roomUnitRepository) UpdateRoomStatusId(id string, statusId *string) error {
	return r.db.Model(&RoomUnit{}).Where("id = ?", id).Update("room_status_id", statusId).Error
}

// ForceUpdateAllStatus updates room_status_id and status for all non-deleted
// room units and returns the number of rows affected.
func (r *roomUnitRepository) ForceUpdateAllStatus(statusId string, statusCode string) (int64, error) {
	res := r.db.Model(&RoomUnit{}).
		Where("deleted_at IS NULL").
		Updates(map[string]interface{}{
			"room_status_id": statusId,
			"status":         statusCode,
			"updated_at":     time.Now(),
		})
	return res.RowsAffected, res.Error
}

// Delete removes the room unit record matching id.
func (r *roomUnitRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&RoomUnit{}).Error
}

// GetBedTypeById fetches a single bed type master record matching id.
func (r *roomUnitRepository) GetBedTypeById(id string) (*types.BedType, error) {
	var bt types.BedType
	err := r.db.Where("id = ?", id).First(&bt).Error
	if err != nil {
		return nil, err
	}
	return &bt, nil
}

// ---------------------------------------------------------------------------
// RoomStatus CRUD
// ---------------------------------------------------------------------------

// GetAllStatuses returns all room status master records ordered by code ascending.
func (r *roomUnitRepository) GetAllStatuses() ([]RoomStatus, error) {
	var statuses []RoomStatus
	err := r.db.Order("code asc").Find(&statuses).Error
	if err != nil {
		return nil, err
	}
	return statuses, nil
}

// GetStatusById fetches a single room status master record matching id.
func (r *roomUnitRepository) GetStatusById(id string) (*RoomStatus, error) {
	var status RoomStatus
	err := r.db.Where("id = ?", id).First(&status).Error
	if err != nil {
		return nil, err
	}
	return &status, nil
}

// GetStatusByCode fetches a single room status master record matching code.
func (r *roomUnitRepository) GetStatusByCode(code string) (*RoomStatus, error) {
	var status RoomStatus
	err := r.db.Where("code = ?", code).First(&status).Error
	if err != nil {
		return nil, err
	}
	return &status, nil
}

// CreateStatus inserts a new room status master record into the database.
func (r *roomUnitRepository) CreateStatus(status *RoomStatus) error {
	return r.db.Create(status).Error
}

// UpdateStatusModel updates the room status master record matching id.
func (r *roomUnitRepository) UpdateStatusModel(status *RoomStatus, id string) error {
	return r.db.Model(&RoomStatus{}).Where("id = ?", id).Updates(status).Error
}

// DeleteStatus removes the room status master record matching id.
func (r *roomUnitRepository) DeleteStatus(id string) error {
	return r.db.Where("id = ?", id).Delete(&RoomStatus{}).Error
}
