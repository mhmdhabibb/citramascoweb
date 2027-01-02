package service_request

import (
	"citramascoweb-backend/config"
	"time"

	"gorm.io/gorm"
)

type ServiceRequestRepositoryInterface interface {
	Create(req *ServiceRequest) error
	GetAll(status string) ([]ServiceRequest, error)
	GetById(id string) (*ServiceRequest, error)
	AssignTask(id string, assignedUserId string, notes string, priority string) error
	CompleteTask(id string, damageCharge int, resMinutes int, isBreached bool, breachReason string) error
	Cancel(id string) error
}

type serviceRequestRepository struct {
	db *gorm.DB
}

// NewServiceRequestRepository constructs a repository backed by db and auto-migrates
// the ServiceRequest table unless SKIP_STARTUP_MIGRATE is enabled.
func NewServiceRequestRepository(db *gorm.DB) ServiceRequestRepositoryInterface {
	if db != nil && !config.IsEnvTrue("SKIP_STARTUP_MIGRATE") {
		_ = db.AutoMigrate(&ServiceRequest{})
	}
	return &serviceRequestRepository{db: db}
}

// Create inserts a new ServiceRequest record.
func (r *serviceRequestRepository) Create(req *ServiceRequest) error {
	return r.db.Create(req).Error
}

// GetAll retrieves service requests with Room preloaded ordered by created_at descending, filtering by status unless empty or "all".
func (r *serviceRequestRepository) GetAll(status string) ([]ServiceRequest, error) {
	var items []ServiceRequest
	query := r.db.Preload("Room").Order("created_at DESC")
	if status != "" && status != "all" {
		query = query.Where("status = ?", status)
	}
	err := query.Find(&items).Error
	return items, err
}

// GetById retrieves a single service request by id with its Room relation preloaded.
func (r *serviceRequestRepository) GetById(id string) (*ServiceRequest, error) {
	var item ServiceRequest
	err := r.db.Preload("Room").Where("id = ?", id).First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// AssignTask sets status to assigned_to_housekeeper and updates reception notes, optional assignee, and optional priority.
func (r *serviceRequestRepository) AssignTask(id string, assignedUserId string, notes string, priority string) error {
	updates := map[string]interface{}{
		"status":               StatusAssignedToHousekeeper,
		"notes_from_reception": notes,
		"updated_at":           time.Now(),
	}
	if assignedUserId != "" {
		updates["assigned_to_user_id"] = assignedUserId
	}
	if priority != "" {
		updates["priority"] = priority
	}
	return r.db.Model(&ServiceRequest{}).Where("id = ?", id).Updates(updates).Error
}

// CompleteTask marks the request completed with damage charge, resolution duration, and optional SLA breach details.
func (r *serviceRequestRepository) CompleteTask(id string, damageCharge int, resMinutes int, isBreached bool, breachReason string) error {
	now := time.Now()
	updates := map[string]interface{}{
		"status":                    StatusCompleted,
		"damage_charge":             damageCharge,
		"actual_resolution_minutes": resMinutes,
		"is_resolution_breached":    isBreached,
		"completed_at":              &now,
		"updated_at":                now,
	}
	if isBreached && breachReason != "" {
		updates["breach_reason"] = breachReason
	}
	return r.db.Model(&ServiceRequest{}).Where("id = ?", id).Updates(updates).Error
}

// Cancel updates the service request status to cancelled.
func (r *serviceRequestRepository) Cancel(id string) error {
	return r.db.Model(&ServiceRequest{}).Where("id = ?", id).Update("status", StatusCancelled).Error
}
