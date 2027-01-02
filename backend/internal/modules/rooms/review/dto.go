package review

// CreateReviewRequest represents the payload submitted by a guest from the
// "Write a Review" modal for a completed (checked-out) stay.
type CreateReviewRequest struct {
	ReservationId string `json:"reservation_id" binding:"required"`
	RoomId        string `json:"room_id"`
	Rating        int    `json:"rating" binding:"required,min=1,max=5"`
	Headline      string `json:"headline"`
	Comment       string `json:"comment" binding:"required"`
	GuestName     string `json:"guest_name"`
}

// UpdateReviewStatusRequest updates a review's moderation visibility.
type UpdateReviewStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// ReviewFilter specifies optional query filters and pagination for listing reviews.
type ReviewFilter struct {
	RoomId        string
	CategoryId    string
	ReservationId string
	Status        string
	Rating        int
	Search        string
	Page          int
	Limit         int
}

// RatingSummary aggregates rating metrics for published reviews.
type RatingSummary struct {
	CategoryId    string        `json:"category_id,omitempty"`
	RoomId        string        `json:"room_id,omitempty"`
	AverageRating float64       `json:"average_rating"`
	TotalReviews  int64         `json:"total_reviews"`
	Breakdown     map[int]int64 `json:"breakdown"`
}

// ReviewListResponse wraps paginated reviews together with total counts.
type ReviewListResponse struct {
	Items      []RoomReview `json:"items"`
	Total      int64        `json:"total"`
	Page       int          `json:"page"`
	Limit      int          `json:"limit"`
	TotalPages int          `json:"total_pages"`
}
