package lost_and_found

// CreateReportRequest matches the "LOST AND FOUND REPORT" form (Image #1).
type CreateReportRequest struct {
	ItemName             string  `json:"item_name" form:"item_name"`
	FoundDate            string  `json:"found_date" form:"found_date"`
	Description          string  `json:"description" form:"description"`
	LocationFound        string  `json:"location_found" form:"location_found"`
	RoomUnitId           *string `json:"room_unit_id" form:"room_unit_id"`
	RoomNumber           string  `json:"room_number" form:"room_number"`
	FoundBy              string  `json:"found_by" form:"found_by"`
	ReceivedBySupervisor string  `json:"received_by_supervisor" form:"received_by_supervisor"`
	PhotoURL             string  `json:"photo_url" form:"photo_url"`
}

// UpdateReportRequest allows editing an existing lost & found report.
type UpdateReportRequest struct {
	ItemName             *string `json:"item_name" form:"item_name"`
	FoundDate            *string `json:"found_date" form:"found_date"`
	Description          *string `json:"description" form:"description"`
	LocationFound        *string `json:"location_found" form:"location_found"`
	RoomUnitId           *string `json:"room_unit_id" form:"room_unit_id"`
	RoomNumber           *string `json:"room_number" form:"room_number"`
	FoundBy              *string `json:"found_by" form:"found_by"`
	ReceivedBySupervisor *string `json:"received_by_supervisor" form:"received_by_supervisor"`
	PhotoURL             *string `json:"photo_url" form:"photo_url"`
}

// ReturnItemRequest matches the "DISPOSISI BARANG DITERIMAKAN" modal (Image #2).
// Provide owner_guest_id and/or owner_member_id to auto-fill owner_name, owner_phone,
// and owner_address from the guests / members table.
type ReturnItemRequest struct {
	ReturnedDate  string  `json:"returned_date" binding:"required"`
	OwnerGuestId  *string `json:"owner_guest_id"`
	OwnerMemberId *string `json:"owner_member_id"`
	OwnerName     string  `json:"owner_name"`
	OwnerPhone    string  `json:"owner_phone"`
	OwnerAddress  string  `json:"owner_address"`
	HandledBy     string  `json:"handled_by"`
}

// OwnerOption represents a selectable owner pulled from the members or guests table.
type OwnerOption struct {
	Source     string  `json:"source"` // "member" | "guest"
	GuestId    *string `json:"guest_id,omitempty"`
	MemberId   *string `json:"member_id,omitempty"`
	MemberCode string  `json:"member_code,omitempty"`
	Name       string  `json:"name"`
	Email      string  `json:"email,omitempty"`
	Phone      string  `json:"phone,omitempty"`
	Address    string  `json:"address,omitempty"`
}

// LogEmailRequest records that Front Desk notified a guest by email.
type LogEmailRequest struct {
	EmailSentTo string `json:"email_sent_to" binding:"required"`
}

// ReportFilter filters the lost & found reports list.
type ReportFilter struct {
	Status     string
	Search     string
	RoomNumber string
	Date       string
	Page       int
	Limit      int
}

// Summary holds KPI counters for the Front Desk log header.
type Summary struct {
	Total       int `json:"total"`
	Stored      int `json:"stored"`
	Returned    int `json:"returned"`
	LoggedToday int `json:"logged_today"`
}

// ListResponse wraps paginated reports and KPI summary counters.
type ListResponse struct {
	Items   []LostAndFoundReport `json:"items"`
	Total   int64                `json:"total"`
	Page    int                  `json:"page"`
	Limit   int                  `json:"limit"`
	Summary Summary              `json:"summary"`
}
