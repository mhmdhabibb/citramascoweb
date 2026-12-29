package housekeeping

import (
	"citramascoweb-backend/internal/modules/rooms/unit"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type HousekeepingRepository interface {
	GetDirtyRoomUnits() ([]unit.RoomUnit, error)
	GetAllActiveRoomUnits() ([]unit.RoomUnit, error)
	GetRoomUnitById(id string) (*unit.RoomUnit, error)
	GetTasks(status, roomUnitId, assignedTo, shiftName string) ([]HousekeepingTask, error)
	GetTaskById(id string) (*HousekeepingTask, error)
	GetActiveTaskByRoomUnitId(roomUnitId string) (*HousekeepingTask, error)
	CreateTask(task *HousekeepingTask) error
	UpdateTask(task *HousekeepingTask) error
	CompleteTaskAndMarkUnitClean(task *HousekeepingTask, roomUnitId string, completedByUserId *string, notes string) error
	GetHousekeepingRoleUserIds() ([]string, error)
	GetCheckInTodayRoomUnitIds(dateISO string) (map[string]bool, error)
	UpdateRoomUnitStatus(roomUnitId, targetStatus string) error

	// Settings
	GetSettings() (*HousekeepingSettings, error)
	SaveSettings(settings *HousekeepingSettings) error

	// Attendants Roster
	GetAttendants(includeInactive bool) ([]HousekeepingAttendant, error)
	GetAttendantById(id string) (*HousekeepingAttendant, error)
	SaveAttendant(att *HousekeepingAttendant) error
	DeleteAttendant(id string) error

	// OOO Tickets
	GetOOOTickets(status, roomUnitId string) ([]HousekeepingOOOTicket, error)
	GetOOOTicketById(id string) (*HousekeepingOOOTicket, error)
	GetOpenOOOTicketByRoomUnitId(roomUnitId string) (*HousekeepingOOOTicket, error)
	CreateOOOTicket(ticket *HousekeepingOOOTicket) error
	CloseOOOTicketAndMarkDirty(ticket *HousekeepingOOOTicket) error

	// Audit Logs
	CreateAuditLog(entry *HousekeepingAuditLog) error
	GetAuditLogs(roomUnitId, action string, limit int) ([]HousekeepingAuditLog, error)

	// Room Cleaning & Supply Approvals
	GetRoomApprovals(status, search string) ([]HousekeepingRoomApproval, error)
	GetRoomApprovalById(id string) (*HousekeepingRoomApproval, error)
	CreateRoomApproval(approval *HousekeepingRoomApproval) error
	DecideRoomApproval(approval *HousekeepingRoomApproval, applyInventory bool) error

	// Homestay Area Checklist
	GetAreas(activeOnly bool) ([]HousekeepingArea, error)
	GetAreaByIdOrCode(idOrCode string) (*HousekeepingArea, error)
	SeedDefaultAreas() error
	GetAreaChecksByDate(dateISO string) ([]HousekeepingAreaCheck, error)
	GetAreaChecksByMonth(monthKey string) ([]HousekeepingAreaCheck, error)
	UpsertAreaCheck(check *HousekeepingAreaCheck) error
	DeleteAreaCheck(areaId, dateISO string) error
	GetAreaSubmissions(dateKey, monthKey string) ([]HousekeepingAreaSubmission, error)
	CreateAreaSubmission(sub *HousekeepingAreaSubmission) error

	// Lost & Found
	GetLostAndFoundItems(status, search, roomNumber string) ([]LostAndFoundItem, error)
	GetLostAndFoundById(id string) (*LostAndFoundItem, error)
	CreateLostAndFound(item *LostAndFoundItem) error
	UpdateLostAndFound(item *LostAndFoundItem) error
	DeleteLostAndFound(id string) error
	CountLostAndFoundByDate(dateISO string) (total, stored, returned, loggedToday int, err error)
}

type housekeepingRepository struct {
	db *gorm.DB
}

// NewHousekeepingRepository creates a new HousekeepingRepository backed by db.
func NewHousekeepingRepository(db *gorm.DB) HousekeepingRepository {
	return &housekeepingRepository{db: db}
}

// GetDirtyRoomUnits returns all active room units whose resolved status is dirty, ordered by floor and room number.
func (r *housekeepingRepository) GetDirtyRoomUnits() ([]unit.RoomUnit, error) {
	var allUnits []unit.RoomUnit
	err := r.db.Preload("Room").
		Preload("Floor").
		Preload("RoomStatus").
		Joins("LEFT JOIN floors ON floors.id = room_units.floor_id").
		Where("room_units.is_active = ?", true).
		Order("floors.floor_number ASC, room_units.room_number ASC").
		Find(&allUnits).Error
	if err != nil {
		return nil, err
	}
	unit.SyncRoomUnitStatuses(allUnits)

	dirty := make([]unit.RoomUnit, 0)
	for _, u := range allUnits {
		if unit.IsDirtyStatus(u.Status, u.RoomStatus) {
			u.OperationalStatus = unit.ResolveOperationalStatus(u.Status, u.RoomStatus)
			dirty = append(dirty, u)
		}
	}
	return dirty, nil
}

// GetRoomUnitById retrieves a room unit with Room, Floor, and RoomStatus preloaded and syncs its operational status.
func (r *housekeepingRepository) GetRoomUnitById(id string) (*unit.RoomUnit, error) {
	var u unit.RoomUnit
	err := r.db.Preload("Room").
		Preload("Floor").
		Preload("RoomStatus").
		Where("id = ?", id).
		First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("room unit not found")
		}
		return nil, err
	}
	u.SyncStatusFromRoomStatus()
	u.OperationalStatus = unit.ResolveOperationalStatus(u.Status, u.RoomStatus)
	return &u, nil
}

// GetTasks queries housekeeping tasks with optional status, roomUnitId, assignedTo, and shiftName filters ordered by assigned_at descending.
func (r *housekeepingRepository) GetTasks(status, roomUnitId, assignedTo, shiftName string) ([]HousekeepingTask, error) {
	var tasks []HousekeepingTask
	q := r.db.Model(&HousekeepingTask{}).
		Preload("RoomUnit").
		Preload("RoomUnit.Room").
		Preload("RoomUnit.Floor").
		Preload("RoomUnit.RoomStatus").
		Preload("Assignees")

	if strings.TrimSpace(status) != "" {
		q = q.Where("housekeeping_tasks.status = ?", strings.TrimSpace(status))
	}
	if strings.TrimSpace(roomUnitId) != "" {
		q = q.Where("housekeeping_tasks.room_unit_id = ?", strings.TrimSpace(roomUnitId))
	}
	if strings.TrimSpace(shiftName) != "" {
		q = q.Where("LOWER(housekeeping_tasks.shift_name) LIKE ?", "%"+strings.ToLower(strings.TrimSpace(shiftName))+"%")
	}
	if strings.TrimSpace(assignedTo) != "" {
		uid := strings.TrimSpace(assignedTo)
		q = q.Where("EXISTS (SELECT 1 FROM housekeeping_task_assignees a WHERE a.task_id = housekeeping_tasks.id AND (a.user_id = ? OR a.employee_id = ?))", uid, uid)
	}

	err := q.Order("housekeeping_tasks.assigned_at DESC, housekeeping_tasks.created_at DESC").Find(&tasks).Error
	return tasks, err
}

// GetTaskById retrieves a single housekeeping task by id with RoomUnit and Assignees preloaded.
func (r *housekeepingRepository) GetTaskById(id string) (*HousekeepingTask, error) {
	var task HousekeepingTask
	err := r.db.Preload("RoomUnit").
		Preload("RoomUnit.Room").
		Preload("RoomUnit.Floor").
		Preload("RoomUnit.RoomStatus").
		Preload("Assignees").
		Where("id = ?", id).
		First(&task).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("housekeeping task not found")
		}
		return nil, err
	}
	return &task, nil
}

// GetActiveTaskByRoomUnitId returns the latest pending, assigned, or in-progress housekeeping task for roomUnitId.
func (r *housekeepingRepository) GetActiveTaskByRoomUnitId(roomUnitId string) (*HousekeepingTask, error) {
	var task HousekeepingTask
	err := r.db.Preload("RoomUnit").
		Preload("RoomUnit.Room").
		Preload("RoomUnit.Floor").
		Preload("RoomUnit.RoomStatus").
		Preload("Assignees").
		Where("room_unit_id = ? AND status IN ?", roomUnitId, []string{TaskStatusPending, TaskStatusAssigned, TaskStatusInProgress}).
		Order("created_at DESC").
		First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// CreateTask inserts a housekeeping task and all of its assignee rows inside a database transaction.
func (r *housekeepingRepository) CreateTask(task *HousekeepingTask) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("RoomUnit", "Assignees").Create(task).Error; err != nil {
			return err
		}
		for i := range task.Assignees {
			a := task.Assignees[i]
			a.TaskId = task.Id
			if err := tx.Create(&a).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// UpdateTask saves updates to a housekeeping task and each of its assignee rows inside a database transaction.
func (r *housekeepingRepository) UpdateTask(task *HousekeepingTask) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("RoomUnit", "Assignees").Save(task).Error; err != nil {
			return err
		}
		for i := range task.Assignees {
			if err := tx.Save(&task.Assignees[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// CompleteTaskAndMarkUnitClean marks the task and assignees completed (if task is non-nil), sets the room unit to Vacant Clean, and resolves any open cleaning operational tasks.
func (r *housekeepingRepository) CompleteTaskAndMarkUnitClean(task *HousekeepingTask, roomUnitId string, completedByUserId *string, notes string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		if task != nil {
			updates := map[string]interface{}{
				"status":               TaskStatusCompleted,
				"completed_at":         now,
				"completed_by_user_id": completedByUserId,
				"updated_at":           now,
			}
			if strings.TrimSpace(notes) != "" {
				updates["notes"] = strings.TrimSpace(notes)
			}
			if err := tx.Model(&HousekeepingTask{}).Where("id = ?", task.Id).Updates(updates).Error; err != nil {
				return err
			}
			if err := tx.Model(&HousekeepingTaskAssignee{}).
				Where("task_id = ?", task.Id).
				Updates(map[string]interface{}{
					"status":     TaskStatusCompleted,
					"updated_at": now,
				}).Error; err != nil {
				return err
			}
		}

		if err := unit.SyncRoomUnitStatus(tx, roomUnitId, unit.StatusVacantClean); err != nil {
			return err
		}

		// Sync any open operational cleaning task for the same room unit
		_ = tx.Table("operational_tasks").
			Where("room_unit_id = ? AND LOWER(task_type) = ? AND status IN ?", roomUnitId, "cleaning", []string{"pending", "in_progress"}).
			Updates(map[string]interface{}{
				"status":      "resolved",
				"resolved_at": now,
				"updated_at":  now,
			}).Error

		return nil
	})
}

// GetHousekeepingRoleUserIds returns distinct user IDs assigned to the non-deleted "housekeeping" role.
func (r *housekeepingRepository) GetHousekeepingRoleUserIds() ([]string, error) {
	var userIds []string
	err := r.db.Table("user_roles").
		Distinct("user_roles.user_id").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("roles.slug = ? AND roles.deleted_at IS NULL", "housekeeping").
		Pluck("user_roles.user_id", &userIds).Error
	return userIds, err
}
