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

const (
	OOOTicketStatusOpen   = "Open"
	OOOTicketStatusClosed = "Closed"

	ApprovalStatusPending  = "Pending Approval"
	ApprovalStatusApproved = "Approved"
	ApprovalStatusRejected = "Rejected"

	AreaGroupFacility = "facility"
	AreaGroupCorridor = "corridor"

	AreaCheckStatusPending = "pending"
	AreaCheckStatusDone    = "done"
	AreaCheckStatusIssue   = "issue"

	LostFoundStatusStored   = "stored"
	LostFoundStatusReturned = "returned"

	DefaultSettingsID = "default"
)

// HousekeepingSettings stores global housekeeping rules (inspection gate, cleaning SLA duration).
type HousekeepingSettings struct {
	Id                 string    `gorm:"type:varchar(50);primaryKey" json:"id"`
	RequireInspection  bool      `gorm:"default:false" json:"require_inspection"`
	MaxCleaningMinutes int       `gorm:"default:45" json:"max_cleaning_minutes"`
	UpdatedByUserId    *string   `gorm:"type:varchar(191)" json:"updated_by_user_id,omitempty"`
	UpdatedBy          string    `gorm:"type:varchar(150)" json:"updated_by,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (HousekeepingSettings) TableName() string {
	return "housekeeping_settings"
}

// HousekeepingAttendant stores the housekeeping staff shift roster and assigned floors.
type HousekeepingAttendant struct {
	Id             string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	UserId         *string        `gorm:"type:varchar(191);index" json:"user_id,omitempty"`
	Name           string         `gorm:"type:varchar(150);not null" json:"name"`
	Shift          string         `gorm:"type:varchar(50);not null;default:'Shift 1'" json:"shift"`
	AssignedFloors string         `gorm:"type:varchar(100);default:'1,2,3,4,5'" json:"-"`
	Floors         []int          `gorm:"-" json:"assigned_floors"`
	Active         bool           `gorm:"default:true" json:"active"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (HousekeepingAttendant) TableName() string {
	return "housekeeping_attendants"
}

// HousekeepingOOOTicket tracks Out-of-Order maintenance tickets raised from housekeeping.
type HousekeepingOOOTicket struct {
	Id             string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	TicketNumber   string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"ticket_number"`
	RoomUnitId     string         `gorm:"type:varchar(191);index;not null" json:"room_unit_id"`
	RoomNumber     string         `gorm:"type:varchar(50);index" json:"room_number"`
	Reason         string         `gorm:"type:text;not null" json:"reason"`
	Status         string         `gorm:"type:varchar(30);index;not null;default:'Open'" json:"status"`
	ReportedById   *string        `gorm:"type:varchar(191)" json:"reported_by_id,omitempty"`
	ReportedBy     string         `gorm:"type:varchar(150)" json:"reported_by"`
	ResolvedById   *string        `gorm:"type:varchar(191)" json:"resolved_by_id,omitempty"`
	ResolvedBy     string         `gorm:"type:varchar(150)" json:"resolved_by,omitempty"`
	ResolutionNote string         `gorm:"type:text" json:"resolution_note,omitempty"`
	ResolvedAt     *time.Time     `json:"resolved_at,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (HousekeepingOOOTicket) TableName() string {
	return "housekeeping_ooo_tickets"
}

// HousekeepingAuditLog records housekeeping status transitions, overrides, inspections, and approvals.
type HousekeepingAuditLog struct {
	Id         string    `gorm:"type:varchar(191);primaryKey" json:"id"`
	Action     string    `gorm:"type:varchar(60);index;not null" json:"action"`
	RoomUnitId *string   `gorm:"type:varchar(191);index" json:"room_unit_id,omitempty"`
	RoomNumber string    `gorm:"type:varchar(50);index" json:"room_number"`
	PrevStatus string    `gorm:"type:varchar(50)" json:"prev_status"`
	NextStatus string    `gorm:"type:varchar(50)" json:"next_status"`
	Reason     string    `gorm:"type:text" json:"reason"`
	ActorId    *string   `gorm:"type:varchar(191);index" json:"actor_id,omitempty"`
	ActorName  string    `gorm:"type:varchar(150)" json:"actor_name"`
	ActorRole  string    `gorm:"type:varchar(80)" json:"actor_role"`
	CreatedAt  time.Time `json:"created_at"`
}

func (HousekeepingAuditLog) TableName() string {
	return "housekeeping_audit_logs"
}

// HousekeepingRoomApproval stores a room cleaning & supply movement sheet awaiting manager approval.
type HousekeepingRoomApproval struct {
	Id               string                     `gorm:"type:varchar(191);primaryKey" json:"id"`
	RequestNo        string                     `gorm:"type:varchar(60);uniqueIndex;not null" json:"request_no"`
	TaskId           *string                    `gorm:"type:varchar(191);index" json:"task_id,omitempty"`
	RoomUnitId       string                     `gorm:"type:varchar(191);index;not null" json:"room_unit_id"`
	RoomNumber       string                     `gorm:"type:varchar(50);index" json:"room_number"`
	FloorNumber      int                        `gorm:"default:1" json:"floor_number"`
	RoomTypeName     string                     `gorm:"type:varchar(150)" json:"room_type_name"`
	StatusIn         string                     `gorm:"type:varchar(30)" json:"status_in"`
	StatusOut        string                     `gorm:"type:varchar(30);default:'VC'" json:"status_out"`
	TimeIn           *time.Time                 `json:"time_in,omitempty"`
	TimeOut          *time.Time                 `json:"time_out,omitempty"`
	PersonCount      int                        `gorm:"default:2" json:"person_count"`
	ReportedByUserId *string                    `gorm:"type:varchar(191)" json:"reported_by_user_id,omitempty"`
	ReportedBy       string                     `gorm:"type:varchar(150)" json:"reported_by"`
	Remarks          string                     `gorm:"type:text" json:"remarks"`
	TotalIn          int                        `gorm:"default:0" json:"total_in"`
	TotalOut         int                        `gorm:"default:0" json:"total_out"`
	ApprovalStatus   string                     `gorm:"type:varchar(40);index;not null;default:'Pending Approval'" json:"approval_status"`
	ApprovedByUserId *string                    `gorm:"type:varchar(191)" json:"approved_by_user_id,omitempty"`
	ApprovedBy       string                     `gorm:"type:varchar(150)" json:"approved_by,omitempty"`
	ApprovalNote     string                     `gorm:"type:text" json:"approval_note,omitempty"`
	DecidedAt        *time.Time                 `json:"decided_at,omitempty"`
	InventoryApplied bool                       `gorm:"default:false" json:"inventory_applied"`
	Items            []HousekeepingApprovalItem `gorm:"foreignKey:ApprovalId" json:"items,omitempty"`
	CreatedAt        time.Time                  `json:"created_at"`
	UpdatedAt        time.Time                  `json:"updated_at"`
	DeletedAt        gorm.DeletedAt             `gorm:"index" json:"-"`
}

func (HousekeepingRoomApproval) TableName() string {
	return "housekeeping_room_approvals"
}

// HousekeepingApprovalItem represents a single Linen / Guest Supplies / Mini Bar IN-OUT movement row.
type HousekeepingApprovalItem struct {
	Id              string    `gorm:"type:varchar(191);primaryKey" json:"id"`
	ApprovalId      string    `gorm:"type:varchar(191);index;not null" json:"approval_id"`
	InventoryItemId *string   `gorm:"type:varchar(191);index" json:"inventory_item_id,omitempty"`
	ItemKey         string    `gorm:"type:varchar(100)" json:"key"`
	Name            string    `gorm:"type:varchar(150);not null" json:"name"`
	Category        string    `gorm:"type:varchar(80)" json:"category"`
	Unit            string    `gorm:"type:varchar(40)" json:"unit"`
	QtyIn           int       `gorm:"default:0" json:"in"`
	QtyOut          int       `gorm:"default:0" json:"out"`
	CreatedAt       time.Time `json:"created_at"`
}

func (HousekeepingApprovalItem) TableName() string {
	return "housekeeping_approval_items"
}

// HousekeepingArea defines a shared homestay facility or floor corridor for daily area checklists.
type HousekeepingArea struct {
	Id        string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	Code      string         `gorm:"type:varchar(80);uniqueIndex;not null" json:"code"`
	Group     string         `gorm:"column:area_group;type:varchar(40);not null" json:"group"`
	FloorTag  string         `gorm:"type:varchar(20)" json:"floor_tag,omitempty"`
	Label     string         `gorm:"type:varchar(150);not null" json:"label"`
	Hint      string         `gorm:"type:text" json:"hint"`
	SortOrder int            `gorm:"default:0" json:"sort_order"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (HousekeepingArea) TableName() string {
	return "housekeeping_areas"
}

// HousekeepingAreaCheck stores a single daily check entry for an area on a specific calendar date (YYYY-MM-DD).
type HousekeepingAreaCheck struct {
	Id              string     `gorm:"type:varchar(191);primaryKey" json:"id"`
	AreaId          string     `gorm:"type:varchar(191);uniqueIndex:idx_hk_area_check_date;not null" json:"area_id"`
	AreaCode        string     `gorm:"type:varchar(80);index;not null" json:"area_code"`
	CheckDate       string     `gorm:"type:varchar(10);uniqueIndex:idx_hk_area_check_date;index;not null" json:"check_date"`
	Status          string     `gorm:"type:varchar(20);not null;default:'pending'" json:"status"`
	Note            string     `gorm:"type:text" json:"note"`
	Severity        *string    `gorm:"type:varchar(20)" json:"severity,omitempty"`
	CheckedByUserId *string    `gorm:"type:varchar(191)" json:"checked_by_user_id,omitempty"`
	CheckedBy       string     `gorm:"type:varchar(150)" json:"checked_by"`
	CheckedByRole   string     `gorm:"type:varchar(80)" json:"role"`
	Shift           string     `gorm:"type:varchar(100)" json:"shift"`
	CheckedAt       *time.Time `json:"checked_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (HousekeepingAreaCheck) TableName() string {
	return "housekeeping_area_checks"
}

// HousekeepingAreaSubmission records a submitted daily area checklist snapshot sent to Supervisor/Manager.
type HousekeepingAreaSubmission struct {
	Id                string    `gorm:"type:varchar(191);primaryKey" json:"id"`
	DateKey           string    `gorm:"type:varchar(10);index;not null" json:"date_key"`
	SubmittedByUserId *string   `gorm:"type:varchar(191)" json:"submitted_by_user_id,omitempty"`
	SubmittedBy       string    `gorm:"type:varchar(150)" json:"submitted_by"`
	Role              string    `gorm:"type:varchar(80)" json:"role"`
	Shift             string    `gorm:"type:varchar(100)" json:"shift"`
	Recipient         string    `gorm:"type:varchar(30);not null;default:'supervisor'" json:"recipient"`
	Note              string    `gorm:"type:text" json:"note"`
	TotalAreas        int       `gorm:"default:0" json:"total_areas"`
	DoneCount         int       `gorm:"default:0" json:"done_count"`
	IssueCount        int       `gorm:"default:0" json:"issue_count"`
	PendingCount      int       `gorm:"default:0" json:"pending_count"`
	ItemsJSON         string    `gorm:"type:text" json:"-"`
	Items             []AreaSubmissionItemSnapshot `gorm:"-" json:"items,omitempty"`
	SubmittedAt       time.Time `json:"submitted_at"`
	CreatedAt         time.Time `json:"created_at"`
}

func (HousekeepingAreaSubmission) TableName() string {
	return "housekeeping_area_submissions"
}

// LostAndFoundItem stores items found by Housekeeping and handed over to Front Desk.
type LostAndFoundItem struct {
	Id                   string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	ReportNo             string         `gorm:"type:varchar(60);uniqueIndex;not null" json:"report_no"`
	ItemName             string         `gorm:"type:varchar(191);not null" json:"item_name"`
	FoundDate            string         `gorm:"type:varchar(10);index;not null" json:"found_date"`
	Description          string         `gorm:"type:text" json:"description"`
	LocationFound        string         `gorm:"type:varchar(191);not null" json:"location_found"`
	RoomUnitId           *string        `gorm:"type:varchar(191);index" json:"room_unit_id,omitempty"`
	RoomNumber           string         `gorm:"type:varchar(50);index" json:"room_number"`
	FoundByUserId        *string        `gorm:"type:varchar(191)" json:"found_by_user_id,omitempty"`
	FoundBy              string         `gorm:"type:varchar(150)" json:"found_by"`
	ReceivedBySupervisor string         `gorm:"type:varchar(150)" json:"received_by_supervisor"`
	PhotoURL             string         `gorm:"type:text" json:"photo_url"`
	Status               string         `gorm:"type:varchar(30);index;not null;default:'stored'" json:"status"`
	ReturnedDate         *string        `gorm:"type:varchar(10)" json:"returned_date,omitempty"`
	OwnerName            string         `gorm:"type:varchar(150)" json:"owner_name"`
	OwnerPhone           string         `gorm:"type:varchar(60)" json:"owner_phone"`
	OwnerAddress         string         `gorm:"type:text" json:"owner_address"`
	ReturnedHandledBy    string         `gorm:"type:varchar(150)" json:"returned_handled_by"`
	EmailSentTo          string         `gorm:"type:varchar(191)" json:"email_sent_to"`
	EmailSentAt          *time.Time     `json:"email_sent_at,omitempty"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`
}

func (LostAndFoundItem) TableName() string {
	return "housekeeping_lost_and_found"
}
