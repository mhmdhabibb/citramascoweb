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

func (s *housekeepingService) GetTasks(status, roomUnitId, assignedTo, shiftName string) ([]HousekeepingTask, error) {
	return s.repo.GetTasks(status, roomUnitId, assignedTo, shiftName)
}

func (s *housekeepingService) GetTaskById(id string) (*HousekeepingTask, error) {
	return s.repo.GetTaskById(id)
}
