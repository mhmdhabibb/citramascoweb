package housekeeping

import (
	"citramascoweb-backend/internal/modules/notification"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type HousekeepingService interface {
	GetDirtyRooms() ([]DirtyRoomUnitItem, error)
	GetAvailableHKStaff(token string, targetTime time.Time, onlyOnShift bool) ([]HKStaffShiftItem, error)
	GetTasks(status, roomUnitId, assignedTo, shiftName string) ([]HousekeepingTask, error)
	GetTaskById(id string) (*HousekeepingTask, error)
	AssignDirtyRoom(assignedByUserId, token string, req *AssignHousekeepingRequest) (*HousekeepingTask, error)
	StartTask(taskId, callerUserId, callerRole string) (*HousekeepingTask, error)
	CompleteTask(taskId, callerUserId, callerRole string, req *CompleteHousekeepingRequest) (*HousekeepingTask, error)
	CleanRoomUnit(roomUnitId, callerUserId, callerRole string, req *CompleteHousekeepingRequest) (*unit.RoomUnit, error)
	CancelTask(taskId string) (*HousekeepingTask, error)
}

type housekeepingService struct {
	repo     HousekeepingRepository
	notifier *notification.NotificationService
}

func NewHousekeepingService(repo HousekeepingRepository, notifier *notification.NotificationService) HousekeepingService {
	return &housekeepingService{
		repo:     repo,
		notifier: notifier,
	}
}

func (s *housekeepingService) GetDirtyRooms() ([]DirtyRoomUnitItem, error) {
	dirtyUnits, err := s.repo.GetDirtyRoomUnits()
	if err != nil {
		return nil, err
	}

	items := make([]DirtyRoomUnitItem, 0, len(dirtyUnits))
	for _, u := range dirtyUnits {
		var activeTask *HousekeepingTask
		if t, err := s.repo.GetActiveTaskByRoomUnitId(u.Id); err == nil && t != nil {
			activeTask = t
		}
		items = append(items, DirtyRoomUnitItem{
			RoomUnit:          u,
			OperationalStatus: unit.ResolveOperationalStatus(u.Status, u.RoomStatus),
			ActiveTask:        activeTask,
		})
	}
	return items, nil
}

func (s *housekeepingService) GetAvailableHKStaff(token string, targetTime time.Time, onlyOnShift bool) ([]HKStaffShiftItem, error) {
	loc := wibLocation()
	if targetTime.IsZero() {
		targetTime = time.Now().In(loc)
	} else {
		targetTime = targetTime.In(loc)
	}

	dateStr := targetTime.Format("2006-01-02")
	rosterMap := fetchHRISShiftRoster(token, dateStr)
	localHKUsers, err := s.repo.GetHousekeepingRoleUserIds()
	if err != nil {
		localHKUsers = nil
	}

	items := make([]HKStaffShiftItem, 0)
	seen := make(map[string]bool)

	for _, entry := range rosterMap {
		uid := entry.UserId
		if uid == "" && entry.Employee != nil {
			uid = entry.Employee.UserId
		}
		if uid == "" {
			uid = entry.EmployeeId
		}
		if uid == "" || seen[uid] {
			continue
		}
		seen[uid] = true

		staffName := uid
		if entry.Employee != nil && entry.Employee.Name != "" {
			staffName = entry.Employee.Name
		}

		item := HKStaffShiftItem{
			UserId:     uid,
			EmployeeId: entry.EmployeeId,
			StaffName:  staffName,
			IsDayOff:   entry.IsDayOff,
			Source:     "hris",
		}
		if entry.ShiftMaster != nil {
			item.ShiftName = entry.ShiftMaster.Name
			item.ShiftCode = entry.ShiftMaster.Code
			item.ShiftStart = entry.ShiftMaster.StartTime
			item.ShiftEnd = entry.ShiftMaster.EndTime
			item.IsOvernight = entry.ShiftMaster.IsOvernight
			if !entry.IsDayOff {
				item.IsOnShift = IsWithinShiftWindow(targetTime, entry.ShiftMaster.StartTime, entry.ShiftMaster.EndTime, entry.ShiftMaster.IsOvernight, 30)
			}
		}

		if onlyOnShift && !item.IsOnShift {
			continue
		}
		items = append(items, item)
	}

	for _, uid := range localHKUsers {
		if uid == "" || seen[uid] {
			continue
		}
		seen[uid] = true
		item := HKStaffShiftItem{
			UserId:    uid,
			StaffName: uid,
			IsOnShift: false,
			Source:    "local_rbac",
		}
		if entry, ok := rosterMap[uid]; ok {
			item.EmployeeId = entry.EmployeeId
			item.IsDayOff = entry.IsDayOff
			if entry.Employee != nil && entry.Employee.Name != "" {
				item.StaffName = entry.Employee.Name
			}
			if entry.ShiftMaster != nil {
				item.ShiftName = entry.ShiftMaster.Name
				item.ShiftCode = entry.ShiftMaster.Code
				item.ShiftStart = entry.ShiftMaster.StartTime
				item.ShiftEnd = entry.ShiftMaster.EndTime
				item.IsOvernight = entry.ShiftMaster.IsOvernight
				if !entry.IsDayOff {
					item.IsOnShift = IsWithinShiftWindow(targetTime, entry.ShiftMaster.StartTime, entry.ShiftMaster.EndTime, entry.ShiftMaster.IsOvernight, 30)
				}
			}
			item.Source = "hris"
		}
		if onlyOnShift && !item.IsOnShift {
			continue
		}
		items = append(items, item)
	}

	return items, nil
}

func (s *housekeepingService) GetTasks(status, roomUnitId, assignedTo, shiftName string) ([]HousekeepingTask, error) {
	return s.repo.GetTasks(status, roomUnitId, assignedTo, shiftName)
}

func (s *housekeepingService) GetTaskById(id string) (*HousekeepingTask, error) {
	return s.repo.GetTaskById(id)
}

func parseAssignedAtTime(raw string) (time.Time, error) {
	loc := wibLocation()
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Now().In(loc), nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.In(loc), nil
	}
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid assigned_at format '%s'", raw)
}

func normalizeAssignees(req *AssignHousekeepingRequest) []AssigneeInput {
	seen := make(map[string]bool)
	out := make([]AssigneeInput, 0)

	add := func(in AssigneeInput) {
		in.UserId = strings.TrimSpace(in.UserId)
		key := in.UserId
		if key == "" && in.EmployeeId != nil {
			key = strings.TrimSpace(*in.EmployeeId)
			in.UserId = key
		}
		if key == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, in)
	}

	for _, a := range req.Assignees {
		add(a)
	}
	for _, uid := range req.AssignedToUserIds {
		add(AssigneeInput{
			UserId:      uid,
			ShiftName:   req.ShiftName,
			ShiftCode:   req.ShiftCode,
			ShiftStart:  req.ShiftStart,
			ShiftEnd:    req.ShiftEnd,
			IsOvernight: req.IsOvernight,
		})
	}
	if strings.TrimSpace(req.AssignedToUserId) != "" {
		add(AssigneeInput{
			UserId:      req.AssignedToUserId,
			ShiftName:   req.ShiftName,
			ShiftCode:   req.ShiftCode,
			ShiftStart:  req.ShiftStart,
			ShiftEnd:    req.ShiftEnd,
			IsOvernight: req.IsOvernight,
		})
	}

	return out
}

func (s *housekeepingService) AssignDirtyRoom(assignedByUserId, token string, req *AssignHousekeepingRequest) (*HousekeepingTask, error) {
	if req == nil || strings.TrimSpace(req.RoomUnitId) == "" {
		return nil, errors.New("room_unit_id is required")
	}

	assignees := normalizeAssignees(req)
	if len(assignees) == 0 {
		return nil, errors.New("at least one housekeeping staff assignee is required")
	}

	roomUnit, err := s.repo.GetRoomUnitById(req.RoomUnitId)
	if err != nil {
		return nil, err
	}

	if !roomUnit.IsActive || unit.IsMaintenanceStatus(roomUnit.Status, roomUnit.RoomStatus) {
		return nil, fmt.Errorf("room %s is under maintenance and cannot be assigned for cleaning", roomUnit.RoomNumber)
	}
	if unit.IsOccupiedStatus(roomUnit.Status, roomUnit.RoomStatus) {
		return nil, fmt.Errorf("room %s is currently occupied and cannot be assigned for checkout cleaning", roomUnit.RoomNumber)
	}
	if !req.Force && !unit.IsDirtyStatus(roomUnit.Status, roomUnit.RoomStatus) {
		return nil, fmt.Errorf("room %s is not dirty (current status: %s)", roomUnit.RoomNumber, unit.ResolveOperationalStatus(roomUnit.Status, roomUnit.RoomStatus))
	}

	if active, err := s.repo.GetActiveTaskByRoomUnitId(req.RoomUnitId); err == nil && active != nil {
		return nil, fmt.Errorf("room unit %s already has an active housekeeping task (%s)", roomUnit.RoomNumber, active.TaskNumber)
	}

	assignedAt, err := parseAssignedAtTime(req.AssignedAt)
	if err != nil {
		return nil, err
	}

	enforceShift := true
	if req.EnforceShift != nil {
		enforceShift = *req.EnforceShift
	}

	rosterMap := fetchHRISShiftRoster(token, assignedAt.Format("2006-01-02"))
	now := time.Now()
	taskId := uuid.New().String()
	taskNumber := fmt.Sprintf("HK-%s-%s", assignedAt.Format("060102"), strings.ToUpper(taskId[:4]))

	taskShiftName := strings.TrimSpace(req.ShiftName)
	taskShiftCode := strings.TrimSpace(req.ShiftCode)
	taskShiftStart := strings.TrimSpace(req.ShiftStart)
	taskShiftEnd := strings.TrimSpace(req.ShiftEnd)

	assigneeRows := make([]HousekeepingTaskAssignee, 0, len(assignees))
	notifyIds := make([]string, 0, len(assignees))

	for _, a := range assignees {
		shiftName := strings.TrimSpace(a.ShiftName)
		shiftCode := strings.TrimSpace(a.ShiftCode)
		shiftStart := strings.TrimSpace(a.ShiftStart)
		shiftEnd := strings.TrimSpace(a.ShiftEnd)
		isOvernight := a.IsOvernight != nil && *a.IsOvernight
		isDayOff := false
		staffName := strings.TrimSpace(a.StaffName)

		var rosterEntry *hrisShiftRoster
		if r, ok := rosterMap[a.UserId]; ok {
			rosterEntry = &r
		} else if a.EmployeeId != nil && *a.EmployeeId != "" {
			if r, ok := rosterMap[*a.EmployeeId]; ok {
				rosterEntry = &r
			}
		}

		if rosterEntry != nil {
			isDayOff = rosterEntry.IsDayOff
			if staffName == "" && rosterEntry.Employee != nil {
				staffName = rosterEntry.Employee.Name
			}
			if rosterEntry.ShiftMaster != nil {
				if shiftName == "" {
					shiftName = rosterEntry.ShiftMaster.Name
				}
				if shiftCode == "" {
					shiftCode = rosterEntry.ShiftMaster.Code
				}
				if shiftStart == "" {
					shiftStart = rosterEntry.ShiftMaster.StartTime
				}
				if shiftEnd == "" {
					shiftEnd = rosterEntry.ShiftMaster.EndTime
				}
				if a.IsOvernight == nil {
					isOvernight = rosterEntry.ShiftMaster.IsOvernight
				}
			}
		}

		if shiftName == "" {
			shiftName = taskShiftName
		}
		if shiftCode == "" {
			shiftCode = taskShiftCode
		}
		if shiftStart == "" {
			shiftStart = taskShiftStart
			if a.IsOvernight == nil && req.IsOvernight != nil {
				isOvernight = *req.IsOvernight
			}
		}
		if shiftEnd == "" {
			shiftEnd = taskShiftEnd
		}
		if staffName == "" {
			staffName = a.UserId
		}

		if enforceShift {
			if isDayOff {
				return nil, fmt.Errorf("%s is on Day Off for %s", staffName, assignedAt.Format("2006-01-02"))
			}
			if shiftStart != "" && shiftEnd != "" {
				if !IsWithinShiftWindow(assignedAt, shiftStart, shiftEnd, isOvernight, 30) {
					return nil, fmt.Errorf("staff %s (%s: %s-%s) is not on shift at %s", staffName, shiftName, shiftStart, shiftEnd, assignedAt.Format("15:04"))
				}
			}
		}

		if taskShiftName == "" {
			taskShiftName = shiftName
		}
		if taskShiftCode == "" {
			taskShiftCode = shiftCode
		}
		if taskShiftStart == "" {
			taskShiftStart = shiftStart
		}
		if taskShiftEnd == "" {
			taskShiftEnd = shiftEnd
		}

		empId := a.EmployeeId
		if (empId == nil || *empId == "") && rosterEntry != nil && rosterEntry.EmployeeId != "" {
			idCopy := rosterEntry.EmployeeId
			empId = &idCopy
		}

		assigneeRows = append(assigneeRows, HousekeepingTaskAssignee{
			Id:         uuid.New().String(),
			TaskId:     taskId,
			UserId:     a.UserId,
			StaffName:  staffName,
			EmployeeId: empId,
			ShiftName:  shiftName,
			ShiftStart: shiftStart,
			ShiftEnd:   shiftEnd,
			Status:     TaskStatusAssigned,
			CreatedAt:  now,
			UpdatedAt:  now,
		})
		notifyIds = append(notifyIds, a.UserId)
	}

	priority := strings.ToLower(strings.TrimSpace(req.Priority))
	if priority == "" {
		priority = "medium"
	}

	var assignedByPtr *string
	if strings.TrimSpace(assignedByUserId) != "" {
		assignedByPtr = &assignedByUserId
	}

	task := &HousekeepingTask{
		Id:               taskId,
		TaskNumber:       taskNumber,
		RoomUnitId:       req.RoomUnitId,
		ReservationId:    req.ReservationId,
		ShiftName:        taskShiftName,
		ShiftCode:        taskShiftCode,
		ShiftStart:       taskShiftStart,
		ShiftEnd:         taskShiftEnd,
		AssignedAt:       assignedAt,
		AssignedByUserId: assignedByPtr,
		Priority:         priority,
		Status:           TaskStatusAssigned,
		Notes:            strings.TrimSpace(req.Notes),
		Assignees:        assigneeRows,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.repo.CreateTask(task); err != nil {
		return nil, err
	}

	if s.notifier != nil {
		_ = s.notifier.NotifyHousekeepingAssigned(notifyIds, roomUnit.RoomNumber, roomUnit.Id, task.Id, taskShiftName)
	}

	return s.repo.GetTaskById(task.Id)
}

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
	if req != nil {
		notes = req.Notes
	}
	var completedByPtr *string
	if strings.TrimSpace(callerUserId) != "" {
		completedByPtr = &callerUserId
	}

	if err := s.repo.CompleteTaskAndMarkUnitClean(task, task.RoomUnitId, completedByPtr, notes); err != nil {
		return nil, err
	}

	if s.notifier != nil {
		roomName := "Room"
		roomCode := ""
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
