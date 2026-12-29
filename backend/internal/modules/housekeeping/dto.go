package housekeeping

import "citramascoweb-backend/internal/modules/rooms/unit"

type AssigneeInput struct {
	UserId      string  `json:"user_id"`
	StaffName   string  `json:"staff_name"`
	EmployeeId  *string `json:"employee_id,omitempty"`
	ShiftName   string  `json:"shift_name"`
	ShiftCode   string  `json:"shift_code"`
	ShiftStart  string  `json:"shift_start"`
	ShiftEnd    string  `json:"shift_end"`
	IsOvernight *bool   `json:"is_overnight,omitempty"`
}

type AssignHousekeepingRequest struct {
	RoomUnitId        string          `json:"room_unit_id" binding:"required"`
	ReservationId     *string         `json:"reservation_id,omitempty"`
	Assignees         []AssigneeInput `json:"assignees,omitempty"`
	AssignedToUserIds []string        `json:"assigned_to_user_ids,omitempty"`
	AssignedToUserId  string          `json:"assigned_to_user_id,omitempty"`
	ShiftName         string          `json:"shift_name,omitempty"`
	ShiftCode         string          `json:"shift_code,omitempty"`
	ShiftStart        string          `json:"shift_start,omitempty"`
	ShiftEnd          string          `json:"shift_end,omitempty"`
	IsOvernight       *bool           `json:"is_overnight,omitempty"`
	AssignedAt        string          `json:"assigned_at,omitempty"`
	Priority          string          `json:"priority,omitempty"`
	Notes             string          `json:"notes,omitempty"`
	EnforceShift      *bool           `json:"enforce_shift,omitempty"`
	Force             bool            `json:"force,omitempty"`
}

type CompleteHousekeepingRequest struct {
	Notes          string                 `json:"notes"`
	Outcome        string                 `json:"outcome,omitempty"` // CLEAN (default) or OOO
	Remarks        string                 `json:"remarks,omitempty"`
	OOOReason      string                 `json:"ooo_reason,omitempty"`
	StatusIn       string                 `json:"status_in,omitempty"`
	PersonCount    int                    `json:"person_count,omitempty"`
	CreateApproval *bool                  `json:"create_approval,omitempty"`
	ItemMovements  []ApprovalItemInput    `json:"item_movements,omitempty"`
	ReportedBy     string                 `json:"reported_by,omitempty"`
}

type DirtyRoomUnitItem struct {
	RoomUnit          unit.RoomUnit     `json:"room_unit"`
	OperationalStatus string            `json:"operational_status"`
	ActiveTask        *HousekeepingTask `json:"active_task,omitempty"`
}

type HKStaffShiftItem struct {
	UserId      string `json:"user_id"`
	EmployeeId  string `json:"employee_id,omitempty"`
	StaffName   string `json:"staff_name"`
	ShiftName   string `json:"shift_name"`
	ShiftCode   string `json:"shift_code"`
	ShiftStart  string `json:"shift_start"`
	ShiftEnd    string `json:"shift_end"`
	IsOvernight bool   `json:"is_overnight"`
	IsDayOff    bool   `json:"is_day_off"`
	IsOnShift   bool   `json:"is_on_shift"`
	Source      string `json:"source"`
}

// --- Settings & Attendants ---

type UpdateSettingsRequest struct {
	RequireInspection  *bool `json:"require_inspection,omitempty"`
	MaxCleaningMinutes *int  `json:"max_cleaning_minutes,omitempty"`
}

type SaveAttendantRequest struct {
	UserId         *string `json:"user_id,omitempty"`
	Name           string  `json:"name" binding:"required"`
	Shift          string  `json:"shift"`
	AssignedFloors []int   `json:"assigned_floors"`
	Active         *bool   `json:"active,omitempty"`
}

// --- OOO Tickets & Room Actions ---

type CreateOOOTicketRequest struct {
	RoomUnitId string `json:"room_unit_id" binding:"required"`
	Reason     string `json:"reason" binding:"required"`
	ReportedBy string `json:"reported_by,omitempty"`
}

type CloseOOOTicketRequest struct {
	ResolutionNote string `json:"resolution_note"`
}

type OverrideRoomStatusRequest struct {
	NextStatus string `json:"next_status" binding:"required"`
	Reason     string `json:"reason" binding:"required"`
}

type InspectRoomRequest struct {
	Notes string `json:"notes"`
}

type RoomPriorityRequest struct {
	RequestClean bool   `json:"request_clean"`
	Priority     string `json:"priority,omitempty"`
	Notes        string `json:"notes,omitempty"`
}

// --- Manager HK Room & Supply Approvals ---

type ApprovalItemInput struct {
	InventoryItemId *string `json:"inventory_item_id,omitempty"`
	ItemKey         string  `json:"key,omitempty"`
	Name            string  `json:"name"`
	Category        string  `json:"category,omitempty"`
	Unit            string  `json:"unit,omitempty"`
	QtyIn           int     `json:"in"`
	QtyOut          int     `json:"out"`
}

type CreateRoomApprovalRequest struct {
	TaskId        *string             `json:"task_id,omitempty"`
	RoomUnitId    string              `json:"room_unit_id" binding:"required"`
	RoomNumber    string              `json:"room_number,omitempty"`
	FloorNumber   int                 `json:"floor_number,omitempty"`
	RoomTypeName  string              `json:"room_type_name,omitempty"`
	StatusIn      string              `json:"status_in,omitempty"`
	StatusOut     string              `json:"status_out,omitempty"`
	TimeIn        string              `json:"time_in,omitempty"`
	TimeOut       string              `json:"time_out,omitempty"`
	PersonCount   int                 `json:"person_count,omitempty"`
	ReportedBy    string              `json:"reported_by,omitempty"`
	Remarks       string              `json:"remarks,omitempty"`
	ItemMovements []ApprovalItemInput `json:"item_movements,omitempty"`
}

type ApprovalDecisionRequest struct {
	Decision string `json:"decision" binding:"required"` // Approved | Rejected
	Note     string `json:"note,omitempty"`
}

type ApprovalSummary struct {
	Total    int `json:"total"`
	Pending  int `json:"pending"`
	Approved int `json:"approved"`
	Rejected int `json:"rejected"`
}

// --- Homestay Area Checklist ---

type UpsertAreaCheckRequest struct {
	AreaId    string `json:"area_id" binding:"required"`
	CheckDate string `json:"check_date" binding:"required"` // YYYY-MM-DD
	Status    string `json:"status" binding:"required"`     // done | issue | pending
	Note      string `json:"note,omitempty"`
	Severity  string `json:"severity,omitempty"` // low | medium | urgent
	Shift     string `json:"shift,omitempty"`
	CheckedBy string `json:"checked_by,omitempty"`
}

type MarkRemainingDoneRequest struct {
	CheckDate string `json:"check_date" binding:"required"` // YYYY-MM-DD
	Shift     string `json:"shift,omitempty"`
	CheckedBy string `json:"checked_by,omitempty"`
}

type AreaSubmissionItemSnapshot struct {
	AreaId    string  `json:"area_id"`
	AreaCode  string  `json:"area_code"`
	Label     string  `json:"label"`
	Status    string  `json:"status"`
	Note      string  `json:"note,omitempty"`
	Severity  *string `json:"severity,omitempty"`
	CheckedBy string  `json:"checked_by,omitempty"`
	CheckedAt string  `json:"checked_at,omitempty"`
}

type CreateAreaSubmissionRequest struct {
	DateKey     string `json:"date_key" binding:"required"` // YYYY-MM-DD
	Recipient   string `json:"recipient"`                   // supervisor | manager | both
	Note        string `json:"note,omitempty"`
	Shift       string `json:"shift,omitempty"`
	SubmittedBy string `json:"submitted_by,omitempty"`
}

type AreaChecklistDayItem struct {
	Area  HousekeepingArea       `json:"area"`
	Entry *HousekeepingAreaCheck `json:"entry"`
}

type AreaChecklistDayStats struct {
	Total   int `json:"total"`
	Done    int `json:"done"`
	Issue   int `json:"issue"`
	Pending int `json:"pending"`
	Pct     int `json:"pct"`
}

type AreaChecklistDailyResponse struct {
	Date             string                      `json:"date"`
	Stats            AreaChecklistDayStats       `json:"stats"`
	Items            []AreaChecklistDayItem      `json:"items"`
	LatestSubmission *HousekeepingAreaSubmission `json:"latest_submission"`
}

type AreaChecklistMonthlyRow struct {
	Area    HousekeepingArea                 `json:"area"`
	Entries map[string]HousekeepingAreaCheck `json:"entries"` // key: DD ("01".."31")
}

type AreaChecklistMonthlyResponse struct {
	Month        string                    `json:"month"`
	DaysInMonth  int                       `json:"days_in_month"`
	TotalAreas   int                       `json:"total_areas"`
	MonthDone    int                       `json:"month_done"`
	TargetCells  int                       `json:"target_cells"`
	MonthPct     int                       `json:"month_pct"`
	Rows         []AreaChecklistMonthlyRow `json:"rows"`
}

// --- Lost & Found ---

type CreateLostAndFoundRequest struct {
	ItemName             string  `json:"item_name" binding:"required"`
	FoundDate            string  `json:"found_date"` // YYYY-MM-DD
	Description          string  `json:"description,omitempty"`
	LocationFound        string  `json:"location_found" binding:"required"`
	RoomUnitId           *string `json:"room_unit_id,omitempty"`
	RoomNumber           string  `json:"room_number,omitempty"`
	FoundBy              string  `json:"found_by,omitempty"`
	ReceivedBySupervisor string  `json:"received_by_supervisor,omitempty"`
	PhotoURL             string  `json:"photo_url,omitempty"`
}

type UpdateLostAndFoundRequest struct {
	ItemName             *string `json:"item_name,omitempty"`
	FoundDate            *string `json:"found_date,omitempty"`
	Description          *string `json:"description,omitempty"`
	LocationFound        *string `json:"location_found,omitempty"`
	RoomUnitId           *string `json:"room_unit_id,omitempty"`
	RoomNumber           *string `json:"room_number,omitempty"`
	FoundBy              *string `json:"found_by,omitempty"`
	ReceivedBySupervisor *string `json:"received_by_supervisor,omitempty"`
	PhotoURL             *string `json:"photo_url,omitempty"`
}

type ReturnLostAndFoundRequest struct {
	ReturnedDate string `json:"returned_date" binding:"required"` // YYYY-MM-DD
	OwnerName    string `json:"owner_name" binding:"required"`
	OwnerPhone   string `json:"owner_phone,omitempty"`
	OwnerAddress string `json:"owner_address,omitempty"`
	HandledBy    string `json:"handled_by,omitempty"`
}

type EmailLogLostAndFoundRequest struct {
	EmailSentTo string `json:"email_sent_to" binding:"required"`
}

type LostAndFoundSummary struct {
	Total       int `json:"total"`
	Stored      int `json:"stored"`
	Returned    int `json:"returned"`
	LoggedToday int `json:"logged_today"`
}

// --- Housekeeping Dashboard ---

type DashboardRoomCounts struct {
	Total       int `json:"total"`
	Dirty       int `json:"dirty"`
	InProgress  int `json:"in_progress"`
	Clean       int `json:"clean"`
	OOO         int `json:"ooo"`
	VacantDirty int `json:"vacant_dirty"`
	ReadyPct    int `json:"ready_pct"`
}

type DashboardFloorStat struct {
	FloorNumber int `json:"floor_number"`
	Total       int `json:"total"`
	Clean       int `json:"clean"`
	Dirty       int `json:"dirty"`
	InProgress  int `json:"in_progress"`
	OOO         int `json:"ooo"`
}

type DashboardDirtyQueueItem struct {
	RoomUnitId        string `json:"room_unit_id"`
	RoomNumber        string `json:"room_number"`
	FloorNumber       int    `json:"floor_number"`
	RoomTypeName      string `json:"room_type_name"`
	OperationalStatus string `json:"operational_status"`
	TaskId            string `json:"task_id,omitempty"`
	TaskStatus        string `json:"task_status,omitempty"`
	Priority          string `json:"priority,omitempty"`
	HasCheckInToday   bool   `json:"has_check_in_today"`
}

type DashboardChecklistSummary struct {
	Total            int                         `json:"total"`
	Done             int                         `json:"done"`
	Pending          int                         `json:"pending"`
	Issues           int                         `json:"issues"`
	Pct              int                         `json:"pct"`
	TodaySubmission  *HousekeepingAreaSubmission `json:"today_submission"`
}

type DashboardApprovalSummary struct {
	Pending  int                        `json:"pending"`
	Approved int                        `json:"approved"`
	Rejected int                        `json:"rejected"`
	Recent   []HousekeepingRoomApproval `json:"recent"`
}

type HousekeepingDashboardResponse struct {
	Date            string                     `json:"date"`
	Counts          DashboardRoomCounts        `json:"counts"`
	DirtyQueue      []DashboardDirtyQueueItem  `json:"dirty_queue"`
	FloorStats      []DashboardFloorStat       `json:"floor_stats"`
	ChecklistToday  DashboardChecklistSummary  `json:"checklist_today"`
	LostAndFound    LostAndFoundSummary        `json:"lost_and_found"`
	Approvals       DashboardApprovalSummary   `json:"approvals"`
	OpenOOOTickets  int                        `json:"open_ooo_tickets"`
}
