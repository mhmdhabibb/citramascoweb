package rate

import "time"

type RoomRateStatus string

type RoomRate struct {
	Id                string    `gorm:"primaryKey" json:"id"`
	Name              string    `json:"name"`
	BaseRate          int       `json:"base_rate"`
	WeekendRate       int       `json:"weekend_rate"`
	MinPredictionRate *int      `json:"min_prediction_rate"`
	MaxPredictionRate *int      `json:"max_prediction_rate"`
	IsActive          bool      `json:"is_active" gorm:"default:'false'"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
