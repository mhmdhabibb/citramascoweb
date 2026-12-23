package sla

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
)

// GetTasks normalizes pagination parameters and returns filtered operational tasks with total count.
func (s *slaService) GetTasks(status, taskType, assignedTo string, page, limit int) ([]OperationalTask, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	offset := (page - 1) * limit
	return s.repo.FindTasks(status, taskType, assignedTo, limit, offset)
}

// GetTaskById retrieves a single operational task by its ID.
func (s *slaService) GetTaskById(id string) (*OperationalTask, error) {
	return s.repo.FindTaskById(id)
}

// CreateTask generates a TSK- prefixed task number, defaults priority to medium, creates the task, and reloads it.
func (s *slaService) CreateTask(userId string, req *CreateOperationalTaskRequest) (*OperationalTask, error) {
	now := time.Now()
	taskNo := fmt.Sprintf("TSK-%s-%04d", now.Format("060102"), rand.Intn(10000))

	priority := req.Priority
	if priority == "" {
		priority = "medium"
	}

	task := &OperationalTask{
		Id:               uuid.New().String(),
		TaskNumber:       taskNo,
		SLAPolicyId:      req.SLAPolicyId,
		RoomUnitId:       req.RoomUnitId,
		ReservationId:    req.ReservationId,
		Title:            req.Title,
		Description:      req.Description,
		TaskType:         req.TaskType,
		Priority:         priority,
		ReportedByUserId: &userId,
		AssignedToUserId: req.AssignedToUserId,
		Status:           "pending",
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.repo.CreateTask(task); err != nil {
		return nil, err
	}
	return s.repo.FindTaskById(task.Id)
}

// AssignTask assigns an operational task to a user, marks it in_progress, and records initial response time and SLA breach status.
func (s *slaService) AssignTask(taskId string, req *AssignTaskRequest) (*OperationalTask, error) {
	task, err := s.repo.FindTaskById(taskId)
	if err != nil {
		return nil, err
	}
	task.AssignedToUserId = &req.AssignedToUserId
	task.Status = "in_progress"
	now := time.Now()
	if task.AcknowledgedAt == nil {
		task.AcknowledgedAt = &now
		respMin := int(now.Sub(task.CreatedAt).Minutes())
		task.ActualResponseMinutes = &respMin

		if task.SLAPolicy != nil && respMin > task.SLAPolicy.TargetResponseMinutes {
			task.IsResponseBreached = true
		}
	}
	task.UpdatedAt = now
	if err := s.repo.UpdateTask(task); err != nil {
		return nil, err
	}
	return task, nil
}

// UpdateTaskStatus transitions task status, tracks response/resolution/inspection timestamps and SLA breaches, and syncs cleaning room units to Vacant Clean when resolved or inspected.
func (s *slaService) UpdateTaskStatus(taskId string, req *UpdateTaskStatusRequest) (*OperationalTask, error) {
	task, err := s.repo.FindTaskById(taskId)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	task.Status = req.Status
	task.UpdatedAt = now

	if req.Status == "in_progress" && task.AcknowledgedAt == nil {
		task.AcknowledgedAt = &now
		respMin := int(now.Sub(task.CreatedAt).Minutes())
		task.ActualResponseMinutes = &respMin
		if task.SLAPolicy != nil && respMin > task.SLAPolicy.TargetResponseMinutes {
			task.IsResponseBreached = true
		}
	}

	if req.Status == "resolved" && task.ResolvedAt == nil {
		task.ResolvedAt = &now
		resMin := int(now.Sub(task.CreatedAt).Minutes())
		task.ActualResolutionMinutes = &resMin
		if task.SLAPolicy != nil && resMin > task.SLAPolicy.TargetResolutionMinutes {
			task.IsResolutionBreached = true
			if req.BreachReason != nil {
				task.BreachReason = req.BreachReason
			} else {
				defaultReason := "Waktu penanganan melebihi batas SLA yang ditentukan"
				task.BreachReason = &defaultReason
			}
		}
	}

	if req.Status == "inspected" && task.InspectedAt == nil {
		task.InspectedAt = &now
	}

	if err := s.repo.UpdateTask(task); err != nil {
		return nil, err
	}
	if strings.EqualFold(task.TaskType, "cleaning") && task.RoomUnitId != nil && *task.RoomUnitId != "" && (req.Status == "resolved" || req.Status == "inspected") {
		_ = s.repo.MarkRoomUnitVacantClean(*task.RoomUnitId)
	}
	return s.repo.FindTaskById(taskId)
}

// GetDailyPerformance returns daily staff SLA performance snapshots for the given date range.
func (s *slaService) GetDailyPerformance(startDate, endDate string) ([]StaffSLAPerformanceDaily, error) {
	return s.repo.FindPerformanceSnapshots(startDate, endDate)
}
