package housekeeping

import (
	"citramascoweb-backend/internal/modules/rooms/unit"
	"time"

	"gorm.io/gorm"
)

const (
	TaskStatusPending    = "pending"
	TaskStatusAssigned   = "assigned"
	TaskStatusInProgress = "in_progress"
	TaskStatusCompleted  = "completed"
	TaskStatusCancelled  = "cancelled"
)

type HousekeepingTask struct {
	Id                string                     `gorm:"type:varchar(191);primaryKey" json:"id"`
	TaskNumber        string                     `gorm:"type:varchar(50);uniqueIndex;not null" json:"task_number"`
	RoomUnitId        string                     `gorm:"type:varchar(191);index;not null" json:"room_unit_id"`
	RoomUnit          *unit.RoomUnit             `gorm:"foreignKey:RoomUnitId;references:Id" json:"room_unit,omitempty"`
	ReservationId     *string                    `gorm:"type:varchar(191);index" json:"reservation_id,omitempty"`
	ShiftName         string                     `gorm:"type:varchar(100)" json:"shift_name"`
	ShiftCode         string                     `gorm:"type:varchar(50)" json:"shift_code"`
	ShiftStart        string                     `gorm:"type:varchar(20)" json:"shift_start"`
	ShiftEnd          string                     `gorm:"type:varchar(20)" json:"shift_end"`
	AssignedAt        time.Time                  `json:"assigned_at"`
	AssignedByUserId  *string                    `gorm:"type:varchar(191)" json:"assigned_by_user_id,omitempty"`
	Priority          string                     `gorm:"type:varchar(20);default:'medium'" json:"priority"`
	Status            string                     `gorm:"type:varchar(50);default:'assigned'" json:"status"`
	Notes             string                     `gorm:"type:text" json:"notes"`
	StartedAt         *time.Time                 `json:"started_at,omitempty"`
	CompletedAt       *time.Time                 `json:"completed_at,omitempty"`
	CompletedByUserId *string                    `gorm:"type:varchar(191)" json:"completed_by_user_id,omitempty"`
	Assignees         []HousekeepingTaskAssignee `gorm:"foreignKey:TaskId" json:"assignees,omitempty"`
	CreatedAt         time.Time                  `json:"created_at"`
	UpdatedAt         time.Time                  `json:"updated_at"`
	DeletedAt         gorm.DeletedAt             `gorm:"index" json:"-"`
}

func (HousekeepingTask) TableName() string {
	return "housekeeping_tasks"
}

type HousekeepingTaskAssignee struct {
	Id         string    `gorm:"type:varchar(191);primaryKey" json:"id"`
	TaskId     string    `gorm:"type:varchar(191);index;not null" json:"task_id"`
	UserId     string    `gorm:"type:varchar(191);index;not null" json:"user_id"`
	StaffName  string    `gorm:"type:varchar(150)" json:"staff_name"`
	EmployeeId *string   `gorm:"type:varchar(191)" json:"employee_id,omitempty"`
	ShiftName  string    `gorm:"type:varchar(100)" json:"shift_name"`
	ShiftStart string    `gorm:"type:varchar(20)" json:"shift_start"`
	ShiftEnd   string    `gorm:"type:varchar(20)" json:"shift_end"`
	Status     string    `gorm:"type:varchar(50);default:'assigned'" json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (HousekeepingTaskAssignee) TableName() string {
	return "housekeeping_task_assignees"
}
