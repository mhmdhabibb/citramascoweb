package housekeeping

import (
	"citramascoweb-backend/internal/modules/rooms/unit"
	"errors"
	"fmt"
	"strings"
	"time"
)

// isAssignedToUser reports whether userId matches any assignee's UserId or EmployeeId on task.
func isAssignedToUser(task *HousekeepingTask, userId string) bool {
	if task == nil || strings.TrimSpace(userId) == "" {
		return false
	}
	for _, a := range task.Assignees {
		if a.UserId == userId || (a.EmployeeId != nil && *a.EmployeeId == userId) {
			return true
		}
	}
	return false
}

// StartTask transitions a pending or assigned housekeeping task to in_progress after verifying housekeeping role assignment.
func (s *housekeepingService) StartTask(taskId, callerUserId, callerRole string) (*HousekeepingTask, error) {
	task, err := s.repo.GetTaskById(taskId)
	if err != nil {
		return nil, err
	}
	if task.Status != TaskStatusPending && task.Status != TaskStatusAssigned {
		return nil, fmt.Errorf("cannot start housekeeping task in status '%s'", task.Status)
	}
	if strings.EqualFold(strings.TrimSpace(callerRole), "housekeeping") && len(task.Assignees) > 0 && !isAssignedToUser(task, callerUserId) {
		return nil, errors.New("only assigned housekeeping staff can start this task")
	}

	now := time.Now()
	task.Status = TaskStatusInProgress
	task.StartedAt = &now
	task.UpdatedAt = now
	for i := range task.Assignees {
		task.Assignees[i].Status = TaskStatusInProgress
		task.Assignees[i].UpdatedAt = now
	}

	if err := s.repo.UpdateTask(task); err != nil {
		return nil, err
	}
	return s.repo.GetTaskById(taskId)
}

// CompleteTask marks an active housekeeping task completed, updates the room unit to Vacant Clean, and notifies frontdesk.
func (s *housekeepingService) CompleteTask(taskId, callerUserId, callerRole string, req *CompleteHousekeepingRequest) (*HousekeepingTask, error) {
	task, err := s.repo.GetTaskById(taskId)
	if err != nil {
		return nil, err
	}
	if task.Status == TaskStatusCompleted || task.Status == TaskStatusCancelled {
		return nil, fmt.Errorf("housekeeping task is already '%s'", task.Status)
	}
	if strings.EqualFold(strings.TrimSpace(callerRole), "housekeeping") && len(task.Assignees) > 0 && !isAssignedToUser(task, callerUserId) {
		return nil, errors.New("only assigned housekeeping staff can complete cleaning for this room")
	}

	notes := ""
	outcome := "CLEAN"
	if req != nil {
		notes = strings.TrimSpace(req.Notes)
		if notes == "" {
			notes = strings.TrimSpace(req.Remarks)
		}
		if strings.EqualFold(strings.TrimSpace(req.Outcome), "OOO") {
			outcome = "OOO"
		}
	}
	if outcome == "OOO" {
		oooReason := ""
		reportedBy := callerUserId
		if req != nil {
			oooReason = strings.TrimSpace(req.OOOReason)
			if oooReason == "" {
				oooReason = notes
			}
			if strings.TrimSpace(req.ReportedBy) != "" {
				reportedBy = strings.TrimSpace(req.ReportedBy)
			}
		}
		if oooReason == "" {
			return nil, errors.New("ooo_reason is required when marking a room Out of Order")
		}
		if _, err := s.CreateOOOTicket(callerUserId, callerRole, reportedBy, &CreateOOOTicketRequest{
			RoomUnitId: task.RoomUnitId,
			Reason:     oooReason,
			ReportedBy: reportedBy,
		}); err != nil {
			return nil, err
		}
		now := time.Now()
		task.Status = TaskStatusCancelled
		task.Notes = oooReason
		task.UpdatedAt = now
		_ = s.repo.UpdateTask(task)
		return s.repo.GetTaskById(taskId)
	}

	var completedByPtr *string
	if strings.TrimSpace(callerUserId) != "" {
		completedByPtr = &callerUserId
	}

	prevStatus := ""
	roomNumber := ""
	if task.RoomUnit != nil {
		prevStatus = task.RoomUnit.Status
		roomNumber = task.RoomUnit.RoomNumber
	}

	if err := s.repo.CompleteTaskAndMarkUnitClean(task, task.RoomUnitId, completedByPtr, notes); err != nil {
		return nil, err
	}

	reportedBy := callerUserId
	if req != nil && strings.TrimSpace(req.ReportedBy) != "" {
		reportedBy = strings.TrimSpace(req.ReportedBy)
	}
	s.recordAudit("COMPLETED_CLEAN", &task.RoomUnitId, roomNumber, prevStatus, unit.StatusVacantClean, notes, callerUserId, reportedBy, callerRole)

	if req != nil && (len(req.ItemMovements) > 0 || (req.CreateApproval != nil && *req.CreateApproval)) {
		timeIn := ""
		if task.StartedAt != nil {
			timeIn = task.StartedAt.Format(time.RFC3339)
		}
		tid := task.Id
		_, _ = s.CreateRoomApproval(callerUserId, reportedBy, &CreateRoomApprovalRequest{
			TaskId:        &tid,
			RoomUnitId:    task.RoomUnitId,
			RoomNumber:    roomNumber,
			StatusIn:      req.StatusIn,
			StatusOut:     unit.StatusVacantClean,
			TimeIn:        timeIn,
			TimeOut:       time.Now().Format(time.RFC3339),
			PersonCount:   req.PersonCount,
			ReportedBy:    reportedBy,
			Remarks:       notes,
			ItemMovements: req.ItemMovements,
		})
	}

	if s.notifier != nil {
		roomName, roomCode := "Room", ""
		if task.RoomUnit != nil {
			if task.RoomUnit.RoomNumber != "" {
				roomName = fmt.Sprintf("Room %s", task.RoomUnit.RoomNumber)
				roomCode = task.RoomUnit.RoomNumber
			} else if task.RoomUnit.Room.Name != "" {
				roomName = task.RoomUnit.Room.Name
				roomCode = task.RoomUnit.Room.Code
			}
		}
		_ = s.notifier.NotifyRoomCleaned(roomName, roomCode, task.RoomUnitId)
	}

	return s.repo.GetTaskById(taskId)
}

// CleanRoomUnit completes an active task for the unit if one exists, or directly transitions an eligible dirty/vacant-clean unit to Vacant Clean.
func (s *housekeepingService) CleanRoomUnit(roomUnitId, callerUserId, callerRole string, req *CompleteHousekeepingRequest) (*unit.RoomUnit, error) {
	if active, err := s.repo.GetActiveTaskByRoomUnitId(roomUnitId); err == nil && active != nil {
		if _, err := s.CompleteTask(active.Id, callerUserId, callerRole, req); err != nil {
			return nil, err
		}
		return s.repo.GetRoomUnitById(roomUnitId)
	}

	roomUnit, err := s.repo.GetRoomUnitById(roomUnitId)
	if err != nil {
		return nil, err
	}
	if unit.IsOccupiedStatus(roomUnit.Status, roomUnit.RoomStatus) || unit.IsMaintenanceStatus(roomUnit.Status, roomUnit.RoomStatus) {
		return nil, fmt.Errorf("room %s cannot be marked clean from status '%s'", roomUnit.RoomNumber, roomUnit.Status)
	}
	if !unit.IsDirtyStatus(roomUnit.Status, roomUnit.RoomStatus) && !unit.IsVacantCleanStatus(roomUnit.Status, roomUnit.RoomStatus) {
		return nil, fmt.Errorf("room %s is not dirty (status: %s)", roomUnit.RoomNumber, roomUnit.Status)
	}

	notes := ""
	if req != nil {
		notes = req.Notes
	}
	var completedByPtr *string
	if strings.TrimSpace(callerUserId) != "" {
		completedByPtr = &callerUserId
	}

	if err := s.repo.CompleteTaskAndMarkUnitClean(nil, roomUnitId, completedByPtr, notes); err != nil {
		return nil, err
	}
	if s.notifier != nil {
		roomName := fmt.Sprintf("Room %s", roomUnit.RoomNumber)
		_ = s.notifier.NotifyRoomCleaned(roomName, roomUnit.RoomNumber, roomUnit.Id)
	}
	return s.repo.GetRoomUnitById(roomUnitId)
}

// CancelTask marks a non-completed, non-cancelled housekeeping task and its assignees as cancelled.
func (s *housekeepingService) CancelTask(taskId string) (*HousekeepingTask, error) {
	task, err := s.repo.GetTaskById(taskId)
	if err != nil {
		return nil, err
	}
	if task.Status == TaskStatusCompleted || task.Status == TaskStatusCancelled {
		return nil, fmt.Errorf("cannot cancel housekeeping task in status '%s'", task.Status)
	}

	now := time.Now()
	task.Status = TaskStatusCancelled
	task.UpdatedAt = now
	for i := range task.Assignees {
		task.Assignees[i].Status = TaskStatusCancelled
		task.Assignees[i].UpdatedAt = now
	}

	if err := s.repo.UpdateTask(task); err != nil {
		return nil, err
	}
	return s.repo.GetTaskById(taskId)
}
