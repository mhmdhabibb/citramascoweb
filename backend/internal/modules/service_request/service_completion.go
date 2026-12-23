package service_request

import (
	"citramascoweb-backend/config"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// CompleteRequest computes SLA resolution time and breach status by priority, completes the task, updates daily staff SLA stats, and notifies frontdesk.
func (s *serviceRequestService) CompleteRequest(id string, dto *CompleteTaskDto, userId string) error {
	item, err := s.repo.GetById(id)
	if err != nil {
		return errors.New("report not found")
	}

	charge := 0
	if dto != nil {
		charge = dto.DamageCharge
	}

	now := time.Now()
	resMinutes := int(now.Sub(item.CreatedAt).Minutes())

	targetMinutes := 60
	switch item.Priority {
	case PriorityUrgent:
		targetMinutes = 30
	case PriorityHigh:
		targetMinutes = 45
	case PriorityMedium:
		targetMinutes = 60
	case PriorityLow:
		targetMinutes = 120
	}

	isBreached := resMinutes > targetMinutes
	breachReason := ""
	if isBreached {
		breachReason = fmt.Sprintf("Waktu penanganan (%d menit) melebihi batas target SLA (%d menit)", resMinutes, targetMinutes)
	}

	if err := s.repo.CompleteTask(id, charge, resMinutes, isBreached, breachReason); err != nil {
		return err
	}

	// Update SLA Performance harian untuk staf yang mengerjakan
	staffId := ""
	if item.AssignedToUserId != nil && *item.AssignedToUserId != "" {
		staffId = *item.AssignedToUserId
	} else if userId != "" {
		staffId = userId
	}

	if staffId != "" {
		s.updateStaffDailySLA(staffId, isBreached, resMinutes)
	}

	// Otomatis kirim notifikasi ke Frontdesk bahwa tugas telah selesai
	if s.notifService != nil {
		roomName := "Room"
		if item.Room.Name != "" {
			roomName = item.Room.Name
		}
		_ = s.notifService.NotifyRoomCleaned(roomName, item.Room.Code, item.RoomId)
	}

	return nil
}

// updateStaffDailySLA inserts or updates the daily SLA compliance and average resolution time snapshot for staffId in WIB.
func (s *serviceRequestService) updateStaffDailySLA(staffId string, isBreached bool, resMinutes int) {
	if config.DB == nil {
		return
	}
	loc := time.FixedZone("WIB", 7*3600)
	today := time.Now().In(loc).Truncate(24 * time.Hour)

	type DailyPerf struct {
		Id                       string
		TotalTasksAssigned       int
		TotalTasksCompleted      int
		TotalBreachedTasks       int
		SLAComplianceRate        float64
		AvgResolutionTimeMinutes float64
	}

	var record DailyPerf
	err := config.DB.Table("staff_sla_performance_daily").
		Where("snapshot_date = ? AND staff_id = ?", today, staffId).
		First(&record).Error

	if err != nil {
		breachedCount := 0
		compliance := 100.0
		if isBreached {
			breachedCount = 1
			compliance = 0.0
		}
		config.DB.Table("staff_sla_performance_daily").Create(map[string]interface{}{
			"id":                          uuid.New().String(),
			"snapshot_date":               today,
			"staff_id":                    staffId,
			"department":                  "housekeeping",
			"total_tasks_assigned":        1,
			"total_tasks_completed":       1,
			"total_breached_tasks":        breachedCount,
			"sla_compliance_rate":         compliance,
			"avg_resolution_time_minutes": float64(resMinutes),
			"created_at":                  time.Now(),
		})
	} else {
		completed := record.TotalTasksCompleted + 1
		breached := record.TotalBreachedTasks
		if isBreached {
			breached++
		}
		compliance := float64(completed-breached) / float64(completed) * 100.0
		avgRes := (record.AvgResolutionTimeMinutes*float64(record.TotalTasksCompleted) + float64(resMinutes)) / float64(completed)

		config.DB.Table("staff_sla_performance_daily").
			Where("id = ?", record.Id).
			Updates(map[string]interface{}{
				"total_tasks_completed":       completed,
				"total_breached_tasks":        breached,
				"sla_compliance_rate":         compliance,
				"avg_resolution_time_minutes": avgRes,
			})
	}
}

// CancelRequest delegates cancellation of the service request identified by id to the repository.
func (s *serviceRequestService) CancelRequest(id string) error {
	return s.repo.Cancel(id)
}
