package housekeeping

import (
	"citramascoweb-backend/internal/modules/notification"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"time"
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

	// Dashboard & Operations
	GetDashboard(dateISO string) (*HousekeepingDashboardResponse, error)
	GetSettings() (*HousekeepingSettings, error)
	UpdateSettings(callerUserId, callerName string, req *UpdateSettingsRequest) (*HousekeepingSettings, error)
	GetAttendants(includeInactive bool) ([]HousekeepingAttendant, error)
	CreateAttendant(req *SaveAttendantRequest) (*HousekeepingAttendant, error)
	UpdateAttendant(id string, req *SaveAttendantRequest) (*HousekeepingAttendant, error)
	DeleteAttendant(id string) error
	GetOOOTickets(status, roomUnitId string) ([]HousekeepingOOOTicket, error)
	CreateOOOTicket(callerUserId, callerRole, callerName string, req *CreateOOOTicketRequest) (*HousekeepingOOOTicket, error)
	CloseOOOTicket(id, callerUserId, callerRole, callerName string, req *CloseOOOTicketRequest) (*HousekeepingOOOTicket, error)
	InspectRoomUnit(roomUnitId, callerUserId, callerRole, callerName string, req *InspectRoomRequest) (*unit.RoomUnit, error)
	OverrideRoomStatus(roomUnitId, callerUserId, callerRole, callerName string, req *OverrideRoomStatusRequest) (*unit.RoomUnit, error)
	RequestRoomPriority(roomUnitId, callerUserId, callerRole, callerName string, req *RoomPriorityRequest) (*unit.RoomUnit, error)
	GetAuditLogs(roomUnitId, action string, limit int) ([]HousekeepingAuditLog, error)

	// Room Cleaning & Supply Approvals
	GetRoomApprovals(status, search string) ([]HousekeepingRoomApproval, error)
	GetRoomApprovalById(id string) (*HousekeepingRoomApproval, error)
	CreateRoomApproval(callerUserId, callerName string, req *CreateRoomApprovalRequest) (*HousekeepingRoomApproval, error)
	DecideRoomApproval(id, callerUserId, callerRole, callerName string, req *ApprovalDecisionRequest) (*HousekeepingRoomApproval, error)

	// Homestay Area Checklist
	GetChecklistAreas() ([]HousekeepingArea, error)
	GetAreaChecklistDaily(dateISO string) (*AreaChecklistDailyResponse, error)
	GetAreaChecklistMonthly(monthKey string) (*AreaChecklistMonthlyResponse, error)
	UpsertAreaCheck(callerUserId, callerRole, callerName string, req *UpsertAreaCheckRequest) (*HousekeepingAreaCheck, error)
	DeleteAreaCheck(areaId, dateISO string) error
	MarkRemainingAreasDone(callerUserId, callerRole, callerName string, req *MarkRemainingDoneRequest) (*AreaChecklistDailyResponse, error)
	GetAreaSubmissions(dateKey, monthKey string) ([]HousekeepingAreaSubmission, error)
	CreateAreaSubmission(callerUserId, callerRole, callerName string, req *CreateAreaSubmissionRequest) (*HousekeepingAreaSubmission, error)

	// Lost & Found
	GetLostAndFoundItems(status, search, roomNumber string) ([]LostAndFoundItem, error)
	GetLostAndFoundById(id string) (*LostAndFoundItem, error)
	CreateLostAndFound(callerUserId, callerName string, req *CreateLostAndFoundRequest) (*LostAndFoundItem, error)
	UpdateLostAndFound(id string, req *UpdateLostAndFoundRequest) (*LostAndFoundItem, error)
	ReturnLostAndFound(id, callerName string, req *ReturnLostAndFoundRequest) (*LostAndFoundItem, error)
	LogLostAndFoundEmail(id string, req *EmailLogLostAndFoundRequest) (*LostAndFoundItem, error)
	DeleteLostAndFound(id string) error
}

type housekeepingService struct {
	repo     HousekeepingRepository
	notifier *notification.NotificationService
}

// NewHousekeepingService creates a new HousekeepingService using the given repository and optional notifier.
func NewHousekeepingService(repo HousekeepingRepository, notifier *notification.NotificationService) HousekeepingService {
	return &housekeepingService{
		repo:     repo,
		notifier: notifier,
	}
}

// GetDirtyRooms lists all dirty room units paired with their resolved operational status and any active housekeeping task.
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

// GetAvailableHKStaff merges HRIS shift roster entries with local RBAC housekeeping users, optionally filtering to staff currently on shift.
func (s *housekeepingService) GetAvailableHKStaff(token string, targetTime time.Time, onlyOnShift bool) ([]HKStaffShiftItem, error) {
	loc := wibLocation()
	if targetTime.IsZero() {
		targetTime = time.Now().In(loc)
	} else {
		targetTime = targetTime.In(loc)
	}

	rosterMap := fetchHRISShiftRoster(token, targetTime.Format("2006-01-02"))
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

		item := buildStaffShiftItemFromRoster(uid, entry, targetTime)
		if !onlyOnShift || item.IsOnShift {
			items = append(items, item)
		}
	}

	for _, uid := range localHKUsers {
		if uid == "" || seen[uid] {
			continue
		}
		seen[uid] = true

		item := HKStaffShiftItem{UserId: uid, StaffName: uid, Source: "local_rbac"}
		if entry, ok := rosterMap[uid]; ok {
			item = buildStaffShiftItemFromRoster(uid, entry, targetTime)
		}
		if !onlyOnShift || item.IsOnShift {
			items = append(items, item)
		}
	}

	return items, nil
}

// buildStaffShiftItemFromRoster converts an HRIS shift roster entry into an HKStaffShiftItem and evaluates shift status at targetTime.
func buildStaffShiftItemFromRoster(uid string, entry hrisShiftRoster, targetTime time.Time) HKStaffShiftItem {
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
	return item
}

// GetTasks retrieves housekeeping tasks matching the provided optional filters.
func (s *housekeepingService) GetTasks(status, roomUnitId, assignedTo, shiftName string) ([]HousekeepingTask, error) {
	return s.repo.GetTasks(status, roomUnitId, assignedTo, shiftName)
}

// GetTaskById retrieves a single housekeeping task by its ID.
func (s *housekeepingService) GetTaskById(id string) (*HousekeepingTask, error) {
	return s.repo.GetTaskById(id)
}
