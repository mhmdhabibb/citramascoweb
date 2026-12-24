package dto

type CreateRoomRateRequest struct {
	Name              string `json:"name" binding:"required"`
	CategoryId        string `json:"category_id" binding:"required"`
	TypeId            string `json:"type_id" binding:"required"`
	WindowType        string `json:"window_type" binding:"required"` // window | no_window
	BaseRate          int    `json:"base_rate" binding:"required"`
	WeekendRate       int    `json:"weekend_rate" binding:"required"`
	MinPredictionRate *int   `json:"min_prediction_rate"`
	MaxPredictionRate *int   `json:"max_prediction_rate"`
	IsActive          *bool  `json:"is_active"`
}
type UpdateRoomRateRequest struct {
	Name              string `json:"name"`
	CategoryId        string `json:"category_id"`
	TypeId            string `json:"type_id"`
	WindowType        string `json:"window_type"` // window | no_window
	BaseRate          int    `json:"base_rate"`
	WeekendRate       int    `json:"weekend_rate"`
	MinPredictionRate *int   `json:"min_prediction_rate"`
	MaxPredictionRate *int   `json:"max_prediction_rate"`
	IsActive          *bool  `json:"is_active"`
}
