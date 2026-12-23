package housekeeping

import (
	"citramascoweb-backend/internal/modules/rooms/unit"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// parseAssignedAtTime parses a timestamp string into the WIB timezone, defaulting to now when raw is empty.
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

// normalizeAssignees merges Assignees, AssignedToUserIds, and AssignedToUserId from req while deduplicating by user or employee ID.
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

type resolvedAssignee struct {
	StaffName   string
	EmployeeId  *string
	ShiftName   string
	ShiftCode   string
	ShiftStart  string
	ShiftEnd    string
	IsOvernight bool
	IsDayOff    bool
}

// resolveAssigneeShift populates missing staff and shift fields for an assignee from the HRIS roster map and request-level defaults.
func resolveAssigneeShift(a AssigneeInput, req *AssignHousekeepingRequest, rosterMap map[string]hrisShiftRoster) resolvedAssignee {
	res := resolvedAssignee{
		StaffName:   strings.TrimSpace(a.StaffName),
		EmployeeId:  a.EmployeeId,
		ShiftName:   strings.TrimSpace(a.ShiftName),
		ShiftCode:   strings.TrimSpace(a.ShiftCode),
		ShiftStart:  strings.TrimSpace(a.ShiftStart),
		ShiftEnd:    strings.TrimSpace(a.ShiftEnd),
		IsOvernight: a.IsOvernight != nil && *a.IsOvernight,
	}

	var rosterEntry *hrisShiftRoster
	if r, ok := rosterMap[a.UserId]; ok {
		rosterEntry = &r
	} else if a.EmployeeId != nil && *a.EmployeeId != "" {
		if r, ok := rosterMap[*a.EmployeeId]; ok {
			rosterEntry = &r
		}
	}

	if rosterEntry != nil {
		res.IsDayOff = rosterEntry.IsDayOff
		if res.StaffName == "" && rosterEntry.Employee != nil {
			res.StaffName = rosterEntry.Employee.Name
		}
		if (res.EmployeeId == nil || *res.EmployeeId == "") && rosterEntry.EmployeeId != "" {
			idCopy := rosterEntry.EmployeeId
			res.EmployeeId = &idCopy
		}
		if rosterEntry.ShiftMaster != nil {
			if res.ShiftName == "" {
				res.ShiftName = rosterEntry.ShiftMaster.Name
			}
			if res.ShiftCode == "" {
				res.ShiftCode = rosterEntry.ShiftMaster.Code
			}
			if res.ShiftStart == "" {
				res.ShiftStart = rosterEntry.ShiftMaster.StartTime
			}
			if res.ShiftEnd == "" {
				res.ShiftEnd = rosterEntry.ShiftMaster.EndTime
			}
			if a.IsOvernight == nil {
				res.IsOvernight = rosterEntry.ShiftMaster.IsOvernight
			}
		}
	}

	if res.ShiftName == "" {
		res.ShiftName = strings.TrimSpace(req.ShiftName)
	}
	if res.ShiftCode == "" {
		res.ShiftCode = strings.TrimSpace(req.ShiftCode)
	}
	if res.ShiftStart == "" {
		res.ShiftStart = strings.TrimSpace(req.ShiftStart)
		if a.IsOvernight == nil && req.IsOvernight != nil {
			res.IsOvernight = *req.IsOvernight
		}
	}
	if res.ShiftEnd == "" {
		res.ShiftEnd = strings.TrimSpace(req.ShiftEnd)
	}
	if res.StaffName == "" {
		res.StaffName = a.UserId
	}
	return res
}

// AssignDirtyRoom validates room eligibility and active shift constraints, creates the housekeeping task with assignees, and notifies assigned staff.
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
	enforceShift := req.EnforceShift == nil || *req.EnforceShift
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
		resolved := resolveAssigneeShift(a, req, rosterMap)
		if enforceShift {
			if resolved.IsDayOff {
				return nil, fmt.Errorf("%s is on Day Off for %s", resolved.StaffName, assignedAt.Format("2006-01-02"))
			}
			if resolved.ShiftStart != "" && resolved.ShiftEnd != "" {
				if !IsWithinShiftWindow(assignedAt, resolved.ShiftStart, resolved.ShiftEnd, resolved.IsOvernight, 30) {
					return nil, fmt.Errorf("staff %s (%s: %s-%s) is not on shift at %s", resolved.StaffName, resolved.ShiftName, resolved.ShiftStart, resolved.ShiftEnd, assignedAt.Format("15:04"))
				}
			}
		}
		if taskShiftName == "" {
			taskShiftName = resolved.ShiftName
		}
		if taskShiftCode == "" {
			taskShiftCode = resolved.ShiftCode
		}
		if taskShiftStart == "" {
			taskShiftStart = resolved.ShiftStart
		}
		if taskShiftEnd == "" {
			taskShiftEnd = resolved.ShiftEnd
		}

		assigneeRows = append(assigneeRows, HousekeepingTaskAssignee{
			Id:         uuid.New().String(),
			TaskId:     taskId,
			UserId:     a.UserId,
			StaffName:  resolved.StaffName,
			EmployeeId: resolved.EmployeeId,
			ShiftName:  resolved.ShiftName,
			ShiftStart: resolved.ShiftStart,
			ShiftEnd:   resolved.ShiftEnd,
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
