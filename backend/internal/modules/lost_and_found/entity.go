package lost_and_found

import (
	"time"

	"gorm.io/gorm"
)

const (
	StatusStored   = "stored"
	StatusReturned = "returned"
)

// LostAndFoundReport stores items found by housekeeping (Image #1) and
// their handover / disposition when returned to the owner (Image #2).
type LostAndFoundReport struct {
	Id       string `gorm:"type:varchar(191);primaryKey" json:"id"`
	ReportNo string `gorm:"type:varchar(60);uniqueIndex;not null" json:"report_no"`

	// Step 1: Found Item Report (Image #1)
	ItemName             string  `gorm:"type:varchar(191);not null" json:"item_name"`
	FoundDate            string  `gorm:"type:varchar(10);index;not null" json:"found_date"` // YYYY-MM-DD
	Description          string  `gorm:"type:text" json:"description"`
	LocationFound        string  `gorm:"type:varchar(191);not null" json:"location_found"`
	RoomUnitId           *string `gorm:"type:varchar(191);index" json:"room_unit_id,omitempty"`
	RoomNumber           string  `gorm:"type:varchar(50);index" json:"room_number"`
	FoundByUserId        *string `gorm:"type:varchar(191);index" json:"found_by_user_id,omitempty"`
	FoundBy              string  `gorm:"type:varchar(150)" json:"found_by"`
	ReceivedBySupervisor string  `gorm:"type:varchar(150)" json:"received_by_supervisor"`
	PhotoURL             string  `gorm:"type:text" json:"photo_url"`

	// Step 2: Disposisi Barang Diterimakan / Returned to Owner (Image #2)
	// Owner details can be linked from guests or members (owner_guest_id / owner_member_id).
	Status                  string     `gorm:"type:varchar(30);index;not null;default:'stored'" json:"status"`
	ReturnedDate            *string    `gorm:"type:varchar(10)" json:"returned_date,omitempty"` // YYYY-MM-DD
	OwnerGuestId            *string    `gorm:"type:varchar(191);index" json:"owner_guest_id,omitempty"`
	OwnerMemberId           *string    `gorm:"type:varchar(191);index" json:"owner_member_id,omitempty"`
	OwnerName               string     `gorm:"type:varchar(150)" json:"owner_name"`
	OwnerPhone              string     `gorm:"type:varchar(60)" json:"owner_phone"`
	OwnerAddress            string     `gorm:"type:text" json:"owner_address"`
	ReturnedHandledByUserId *string    `gorm:"type:varchar(191)" json:"returned_handled_by_user_id,omitempty"`
	ReturnedHandledBy       string     `gorm:"type:varchar(150)" json:"returned_handled_by"`

	// Optional guest notification tracking
	EmailSentTo string     `gorm:"type:varchar(191)" json:"email_sent_to"`
	EmailSentAt *time.Time `json:"email_sent_at,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (LostAndFoundReport) TableName() string {
	return "lost_and_found_reports"
}
