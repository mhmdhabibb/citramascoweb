package rooms

import (
	"citramascoweb-backend/internal/modules/rooms/facility"
	"citramascoweb-backend/internal/modules/rooms/category"
	"citramascoweb-backend/internal/modules/rooms/rate"
	"citramascoweb-backend/internal/modules/rooms/types"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type RoomStatus string

const (
	RoomStatusActive      RoomStatus = "active"
	RoomStatusInactive    RoomStatus = "inactive"
	RoomStatusMaintenance RoomStatus = "maintenance"
	RoomStatusDirty       RoomStatus = "dirty"
)

// Define Enum untuk RoomAvailabilityStatus (Keterisian)
type RoomAvailabilityStatus string

const (
	RoomAvailabilityAvailable RoomAvailabilityStatus = "available"
	RoomAvailabilityOccupied  RoomAvailabilityStatus = "occupied"
)

type Room struct {
	Id                 string                 `gorm:"type:varchar(191);primaryKey" json:"id"`
	Code               string                 `gorm:"type:varchar(50);index" json:"code"`
	Name               string                 `gorm:"type:varchar(100);not null" json:"name"`
	Slug               string                 `gorm:"type:varchar(100);index" json:"slug"`
	Image              string                 `gorm:"type:text" json:"image"`
	CategoryId         string                 `gorm:"type:varchar(191)" json:"category_id"`
	Category           category.Category      `gorm:"foreignKey:CategoryId;references:Id" json:"category"`
	TypeId             string                 `gorm:"type:varchar(191)" json:"type_id"`
	Type               types.Types            `gorm:"foreignKey:TypeId;references:Id" json:"type"`
	WindowType         string                 `gorm:"type:varchar(100);default:'Window Room'" json:"window_type"`
	Price              int                    `json:"price"`
	WeekendPrice       int                    `gorm:"default:0" json:"weekend_price"`
	ExtraPersonRate    int                    `gorm:"default:0" json:"extra_person_rate"`
	BaseRate           float64                `gorm:"type:decimal(12,2);default:0" json:"base_rate"`
	RoomRateId         *string                `gorm:"type:varchar(191);index" json:"room_rate_id"`
	RoomRate           *rate.RoomRate         `gorm:"foreignKey:RoomRateId;references:Id" json:"room_rate,omitempty"`
	Capacity           int                    `json:"capacity"` // adult
	AdultCapacity      int                    `gorm:"default:2" json:"adult_capacity"`
	ChildCapacity      *int                   `gorm:"default:0" json:"child_capacity"` // child ( 0 - 17 years old )
	Size               int                    `json:"size"`
	BedTypeId          *string                `gorm:"type:varchar(191)" json:"bed_type_id"`
	BedType            *types.BedType         `gorm:"foreignKey:BedTypeId;references:Id;constraint:-" json:"bed_type,omitempty"`
	Description        string                 `gorm:"type:text" json:"description"`
	IsActive           bool                   `gorm:"default:true" json:"is_active"`
	Status             RoomStatus             `gorm:"default:'active'" json:"status"`
	AvailabilityStatus RoomAvailabilityStatus `json:"availability_status"`
	Facilities         []RoomFacility         `gorm:"foreignKey:RoomId" json:"facilities,omitempty"`
	Photos             []RoomPhoto            `gorm:"foreignKey:RoomId" json:"photos,omitempty"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`
	DeletedAt          gorm.DeletedAt         `gorm:"index" json:"-"`
}

type RoomFacility struct {
	RoomId     string             `gorm:"type:varchar(191);primaryKey" json:"room_id"`
	FacilityId string             `gorm:"type:varchar(191);primaryKey" json:"facility_id"`
	Facility   *facility.Facility `gorm:"foreignKey:FacilityId;references:Id" json:"facility,omitempty"`
	CreatedAt  time.Time          `json:"created_at"`
}

func (RoomFacility) TableName() string {
	return "room_facilities"
}

type RoomPhoto struct {
	Id        string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	RoomId    string         `gorm:"type:varchar(191);index;not null" json:"room_id"`
	BedTypeId string         `gorm:"type:varchar(191);index" json:"bed_type_id"`
	BedType   *types.BedType `gorm:"foreignKey:BedTypeId;references:Id;constraint:-" json:"bed_type,omitempty"`
	ImageUrl  string         `gorm:"type:text;not null" json:"image_url"`
	IsPrimary bool           `gorm:"default:false" json:"is_primary"`
	SortOrder int            `gorm:"default:0" json:"sort_order"`
	CreatedAt time.Time      `json:"created_at"`
}

func (RoomPhoto) TableName() string {
	return "room_photos"
}

// MarshalJSON exposes preloaded Photos under both "photos" and "images" so
// frontend clients expecting room.images receive every photo with its bed_type_id.
func (r Room) MarshalJSON() ([]byte, error) {
	type Alias Room
	return json.Marshal(&struct {
		Alias
		Images []RoomPhoto `json:"images,omitempty"`
	}{
		Alias:  Alias(r),
		Images: r.Photos,
	})
}

// MarshalJSON includes "url" alongside "image_url" so frontend image uploaders
// and detail galleries can render persisted room photos after reload.
func (p RoomPhoto) MarshalJSON() ([]byte, error) {
	type Alias RoomPhoto
	return json.Marshal(&struct {
		Alias
		Url string `json:"url"`
	}{
		Alias: Alias(p),
		Url:   p.ImageUrl,
	})
}
