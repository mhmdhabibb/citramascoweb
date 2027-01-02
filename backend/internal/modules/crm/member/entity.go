package member

import (
	"citramascoweb-backend/internal/modules/crm/guest"
	"time"

	"gorm.io/gorm"
)

const (
	MemberStatusActive   = "active"
	MemberStatusInactive = "inactive"
	MemberStatusSuspend  = "suspended"

	MemberTierDefault = "member"
)

// Member represents a registered CM Living guest portal account, optionally
// linked to a guests record so reservations and profile data stay unified.
type Member struct {
	Id           string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	MemberCode   string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"member_code"`
	GuestId      *string        `gorm:"type:varchar(191);index" json:"guest_id"`
	Guest        *guest.Guest   `gorm:"foreignKey:GuestId;references:Id" json:"guest,omitempty"`
	FullName     string         `gorm:"type:varchar(191);not null" json:"full_name"`
	Email        string         `gorm:"type:varchar(191);uniqueIndex;not null" json:"email"`
	Phone        string         `gorm:"type:varchar(50);index" json:"phone"`
	PasswordHash string         `gorm:"type:varchar(255);not null" json:"-"`
	Tier         string         `gorm:"type:varchar(30);not null;default:'member'" json:"tier"`
	Status       string         `gorm:"type:varchar(30);not null;default:'active'" json:"status"`
	LastLoginAt  *time.Time     `json:"last_login_at"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Member) TableName() string {
	return "members"
}
