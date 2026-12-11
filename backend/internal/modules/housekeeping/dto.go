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
	Notes string `json:"notes"`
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
