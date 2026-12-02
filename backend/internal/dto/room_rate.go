package dto

type CreateRoomRateRequest struct {
	Name              string `json:"name" binding:"required"`
	BaseRate          int    `json:"base_rate" binding:"required"`
	WeekendRate       int    `json:"weekend_rate" binding:"required"`
	MinPredictionRate *int   `json:"min_prediction_rate"`
	MaxPredictionRate *int   `json:"max_prediction_rate"`
	IsActive          *bool  `json:"is_active"`
}
type UpdateRoomRateRequest struct {
	Name              string `json:"name"`
	BaseRate          int    `json:"base_rate"`
	WeekendRate       int    `json:"weekend_rate"`
	MinPredictionRate *int   `json:"min_prediction_rate"`
	MaxPredictionRate *int   `json:"max_prediction_rate"`
	IsActive          *bool  `json:"is_active"`
}
