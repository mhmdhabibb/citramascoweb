package notification

import (
	"citramascoweb-backend/config"
	"sync"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	migratedNotificationDBsMu sync.Mutex
	migratedNotificationDBs   = make(map[*gorm.DB]bool)
)

type NotificationRepositoryInterface interface {
	GetByUser(userId string) ([]Notification, error)
	GetUnreadCount(userId string) (int64, error)
	MarkRead(id, userId string) error
	GetFinanceUserIds() ([]string, error)
	GetHousekeepingUserIds() ([]string, error)
	GetReceptionAndAdminUserIds() ([]string, error)
	CreateMany(items []Notification) error
	SaveDeviceToken(userId, token, deviceType string) error
	GetDeviceTokensByUserIds(userIds []string) ([]string, error)
}

type notificationRepository struct {
	db *gorm.DB
}

// NewNotificationRepository constructs a notification repository backed by db and
// auto-migrates the Notification and UserDeviceToken tables unless SKIP_STARTUP_MIGRATE is enabled.
func NewNotificationRepository(db *gorm.DB) NotificationRepositoryInterface {
	if db != nil && !config.IsEnvTrue("SKIP_STARTUP_MIGRATE") {
		migratedNotificationDBsMu.Lock()
		alreadyMigrated := migratedNotificationDBs[db]
		if !alreadyMigrated {
			migratedNotificationDBs[db] = true
		}
		migratedNotificationDBsMu.Unlock()
		if !alreadyMigrated {
			_ = db.AutoMigrate(&Notification{}, &UserDeviceToken{})
		}
	}
	return &notificationRepository{db: db}
}

// GetByUser returns all notifications belonging to userId, ordered newest first.
func (r *notificationRepository) GetByUser(userId string) ([]Notification, error) {
	var items []Notification
	err := r.db.Where("user_id = ?", userId).Order("created_at DESC").Find(&items).Error
	return items, err
}

// GetUnreadCount returns the count of unread notifications for userId.
func (r *notificationRepository) GetUnreadCount(userId string) (int64, error) {
	var count int64
	err := r.db.Model(&Notification{}).
		Where("user_id = ? AND is_read = ?", userId, false).
		Count(&count).Error
	return count, err
}

// MarkRead sets is_read to true for the notification matching both id and userId.
func (r *notificationRepository) MarkRead(id, userId string) error {
	return r.db.Model(&Notification{}).
		Where("id = ? AND user_id = ?", id, userId).
		Update("is_read", true).Error
}

// GetFinanceUserIds returns the IDs of all users holding the active "finance" role.
func (r *notificationRepository) GetFinanceUserIds() ([]string, error) {
	var userIds []string
	err := r.db.Table("user_roles").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("roles.slug = ? AND roles.deleted_at IS NULL", "finance").
		Pluck("user_roles.user_id", &userIds).Error
	return userIds, err
}

// GetHousekeepingUserIds returns user IDs with the "housekeeping" role, falling back
// to "admin", "manager", and "reception" roles when no housekeeping users exist.
func (r *notificationRepository) GetHousekeepingUserIds() ([]string, error) {
	var userIds []string
	err := r.db.Table("user_roles").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("roles.slug = ? AND roles.deleted_at IS NULL", "housekeeping").
		Pluck("user_roles.user_id", &userIds).Error
	if err != nil {
		return nil, err
	}
	if len(userIds) == 0 {
		err = r.db.Table("user_roles").
			Joins("JOIN roles ON roles.id = user_roles.role_id").
			Where("roles.slug IN ? AND roles.deleted_at IS NULL", []string{"admin", "manager", "reception"}).
			Pluck("user_roles.user_id", &userIds).Error
	}
	return userIds, err
}

// GetReceptionAndAdminUserIds returns user IDs holding the active "admin", "manager",
// or "reception" roles.
func (r *notificationRepository) GetReceptionAndAdminUserIds() ([]string, error) {
	var userIds []string
	err := r.db.Table("user_roles").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("roles.slug IN ? AND roles.deleted_at IS NULL", []string{"admin", "manager", "reception"}).
		Pluck("user_roles.user_id", &userIds).Error
	return userIds, err
}

// CreateMany batch-inserts the provided notifications. It is a no-op for an empty slice.
func (r *notificationRepository) CreateMany(items []Notification) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.Create(&items).Error
}

// SaveDeviceToken upserts an FCM device token for userId and deviceType, updating the
// existing record if token already exists. It is a no-op when token is empty.
func (r *notificationRepository) SaveDeviceToken(userId, token, deviceType string) error {
	if token == "" {
		return nil
	}
	var existing UserDeviceToken
	if err := r.db.Where("token = ?", token).First(&existing).Error; err == nil {
		return r.db.Model(&existing).Updates(map[string]interface{}{
			"user_id":     userId,
			"device_type": deviceType,
		}).Error
	}
	newToken := UserDeviceToken{
		Id:         uuid.New().String(),
		UserId:     userId,
		Token:      token,
		DeviceType: deviceType,
	}
	return r.db.Create(&newToken).Error
}

// GetDeviceTokensByUserIds returns all non-empty FCM device tokens registered for userIds.
// Returns nil without querying when userIds is empty.
func (r *notificationRepository) GetDeviceTokensByUserIds(userIds []string) ([]string, error) {
	if len(userIds) == 0 {
		return nil, nil
	}
	var tokens []UserDeviceToken
	err := r.db.Where("user_id IN ?", userIds).Find(&tokens).Error
	if err != nil {
		return nil, err
	}
	res := make([]string, 0, len(tokens))
	for _, t := range tokens {
		if t.Token != "" {
			res = append(res, t.Token)
		}
	}
	return res, nil
}