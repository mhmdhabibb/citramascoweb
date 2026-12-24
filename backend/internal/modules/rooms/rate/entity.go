package rate

import (
	"citramascoweb-backend/internal/modules/rooms/category"
	"citramascoweb-backend/internal/modules/rooms/types"
	"time"
)

type RoomRateStatus string

type RoomRate struct {
	Id                string             `gorm:"primaryKey" json:"id"`
	Name              string             `json:"name"`
	CategoryId        string             `gorm:"type:varchar(191);index" json:"category_id"`
	Category          *category.Category `gorm:"foreignKey:CategoryId;references:Id" json:"category,omitempty"`
	TypeId            string             `gorm:"type:varchar(191);index" json:"type_id"`
	Type              *types.Types       `gorm:"foreignKey:TypeId;references:Id" json:"type,omitempty"`
	WindowType        string             `gorm:"type:varchar(50)" json:"window_type"` // window | no_window
	BaseRate          int                `json:"base_rate"`
	WeekendRate       int                `json:"weekend_rate"`
	MinPredictionRate *int               `json:"min_prediction_rate"`
	MaxPredictionRate *int               `json:"max_prediction_rate"`
	IsActive          bool               `json:"is_active" gorm:"default:false"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
}
