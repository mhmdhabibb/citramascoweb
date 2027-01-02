package review

import (
	"citramascoweb-backend/internal/modules/rooms/room"
	"citramascoweb-backend/internal/modules/rooms/category"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"time"

	"gorm.io/gorm"
)

type ReviewStatus string

const (
	ReviewStatusPublished ReviewStatus = "published"
	ReviewStatusHidden    ReviewStatus = "hidden"
	ReviewStatusRejected  ReviewStatus = "rejected"
)

// IsValidReviewStatus reports whether status is one of the allowed moderation values.
func IsValidReviewStatus(status ReviewStatus) bool {
	switch status {
	case ReviewStatusPublished, ReviewStatusHidden, ReviewStatusRejected:
		return true
	default:
		return false
	}
}

// RoomReview stores a verified guest review linked to both a room SKU and its
// room category so reviews and rating summaries can be queried at either level.
type RoomReview struct {
	Id            string             `gorm:"type:varchar(191);primaryKey" json:"id"`
	ReservationId string             `gorm:"type:varchar(191);not null;uniqueIndex:idx_review_res_room" json:"reservation_id"`
	RoomId        string             `gorm:"type:varchar(191);not null;index;uniqueIndex:idx_review_res_room" json:"room_id"`
	CategoryId    string             `gorm:"type:varchar(191);not null;index" json:"category_id"`
	RoomUnitId    *string            `gorm:"type:varchar(191);index" json:"room_unit_id"`
	GuestId       *string            `gorm:"type:varchar(191);index" json:"guest_id"`
	GuestName     string             `gorm:"type:varchar(191)" json:"guest_name"`
	BookingCode   string             `gorm:"type:varchar(191);index" json:"booking_code"`
	Rating        int                `gorm:"not null" json:"rating"`
	Headline      string             `gorm:"type:varchar(200)" json:"headline"`
	Comment       string             `gorm:"type:text;not null" json:"comment"`
	Status        ReviewStatus       `gorm:"type:varchar(30);not null;default:'published';index" json:"status"`
	IsVerified    bool               `gorm:"not null;default:true" json:"is_verified"`
	PublishedAt   *time.Time         `json:"published_at"`
	Room          *rooms.Room        `gorm:"foreignKey:RoomId;references:Id" json:"room,omitempty"`
	Category      *category.Category `gorm:"foreignKey:CategoryId;references:Id" json:"category,omitempty"`
	RoomUnit      *unit.RoomUnit     `gorm:"foreignKey:RoomUnitId;references:Id" json:"room_unit,omitempty"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
	DeletedAt     gorm.DeletedAt     `gorm:"index" json:"-"`
}

func (RoomReview) TableName() string {
	return "room_reviews"
}
