package smartlock

import (
	"gorm.io/gorm"
)

type SmartLockRepository interface {
	FindCredentialsByUnit(unitId string) ([]RoomAccessCredential, error)
	FindCredentialsByReservation(resId string) ([]RoomAccessCredential, error)
	CreateCredential(cred *RoomAccessCredential) error
	UpdateCredential(cred *RoomAccessCredential) error
	FindCredentialById(id string) (*RoomAccessCredential, error)

	FindLogs(unitId string, limit, offset int) ([]RoomAccessLog, int64, error)
	CreateLog(log *RoomAccessLog) error
}

type smartLockRepository struct {
	db *gorm.DB
}

// NewSmartLockRepository creates a new SmartLockRepository backed by db.
func NewSmartLockRepository(db *gorm.DB) SmartLockRepository {
	return &smartLockRepository{db: db}
}

// FindCredentialsByUnit retrieves all access credentials for unitId with Guest preloaded, ordered by created_at descending.
func (r *smartLockRepository) FindCredentialsByUnit(unitId string) ([]RoomAccessCredential, error) {
	var list []RoomAccessCredential
	err := r.db.Preload("Guest").Where("room_unit_id = ?", unitId).Order("created_at DESC").Find(&list).Error
	return list, err
}

// FindCredentialsByReservation retrieves all access credentials for resId with RoomUnit preloaded, ordered by created_at descending.
func (r *smartLockRepository) FindCredentialsByReservation(resId string) ([]RoomAccessCredential, error) {
	var list []RoomAccessCredential
	err := r.db.Preload("RoomUnit").Where("reservation_id = ?", resId).Order("created_at DESC").Find(&list).Error
	return list, err
}

// CreateCredential inserts a new RoomAccessCredential record.
func (r *smartLockRepository) CreateCredential(cred *RoomAccessCredential) error {
	return r.db.Create(cred).Error
}

// UpdateCredential saves updates to an existing RoomAccessCredential record.
func (r *smartLockRepository) UpdateCredential(cred *RoomAccessCredential) error {
	return r.db.Save(cred).Error
}

// FindCredentialById retrieves a single RoomAccessCredential by id with RoomUnit and Guest preloaded.
func (r *smartLockRepository) FindCredentialById(id string) (*RoomAccessCredential, error) {
	var cred RoomAccessCredential
	err := r.db.Preload("RoomUnit").Preload("Guest").Where("id = ?", id).First(&cred).Error
	if err != nil {
		return nil, err
	}
	return &cred, nil
}

// FindLogs returns paginated access logs (optionally filtered by unitId) along with the total matching count.
func (r *smartLockRepository) FindLogs(unitId string, limit, offset int) ([]RoomAccessLog, int64, error) {
	var logs []RoomAccessLog
	var total int64
	q := r.db.Model(&RoomAccessLog{})
	if unitId != "" {
		q = q.Where("room_unit_id = ?", unitId)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 50
	}
	err := q.Preload("RoomUnit").Order("created_at DESC").Limit(limit).Offset(offset).Find(&logs).Error
	return logs, total, err
}

// CreateLog inserts a new RoomAccessLog record.
func (r *smartLockRepository) CreateLog(log *RoomAccessLog) error {
	return r.db.Create(log).Error
}
