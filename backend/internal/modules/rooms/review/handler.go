package review

import (
	"citramascoweb-backend/internal/modules/system/upload"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type ReviewHandler struct {
	service ReviewService
}

func NewReviewHandler(service ReviewService) *ReviewHandler {
	return &ReviewHandler{service: service}
}

func formatReviewMediaURLs(c *gin.Context, rev *RoomReview) *RoomReview {
	if rev == nil {
		return nil
	}
	cp := *rev
	if cp.Room != nil {
		roomCopy := *cp.Room
		roomCopy.Image = upload.ResolvePublicURL(c, "rooms", roomCopy.Image)
		cp.Room = &roomCopy
	}
	return &cp
}

func formatReviewsMediaURLs(c *gin.Context, list []RoomReview) []RoomReview {
	if list == nil {
		return nil
	}
	out := make([]RoomReview, len(list))
	for i := range list {
		out[i] = *formatReviewMediaURLs(c, &list[i])
	}
	return out
}

func parseReviewFilter(c *gin.Context, forcedStatus string) ReviewFilter {
	rating, _ := strconv.Atoi(c.Query("rating"))
	page, _ := strconv.Atoi(c.Query("page"))
	limit, _ := strconv.Atoi(c.Query("limit"))
	status := forcedStatus
	if status == "" {
		status = strings.ToLower(strings.TrimSpace(c.Query("status")))
	}
	return ReviewFilter{
		RoomId:        strings.TrimSpace(c.Query("room_id")),
		CategoryId:    strings.TrimSpace(c.Query("category_id")),
		ReservationId: strings.TrimSpace(c.Query("reservation_id")),
		Status:        status,
		Rating:        rating,
		Search:        strings.TrimSpace(c.Query("search")),
		Page:          page,
		Limit:         limit,
	}
}

// Create handles POST /api/reviews to submit and auto-publish a verified review
// for a checked-out reservation.
func (h *ReviewHandler) Create(c *gin.Context) {
	var req CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	created, err := h.service.Create(&req)
	if err != nil {
		code := http.StatusBadRequest
		switch {
		case errors.Is(err, ErrReviewDuplicate):
			code = http.StatusConflict
		case strings.Contains(strings.ToLower(err.Error()), "not found"):
			code = http.StatusNotFound
		}
		c.JSON(code, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Review published successfully!",
		"data":    formatReviewMediaURLs(c, created),
	})
}

// ListPublic handles GET /api/reviews returning only published reviews.
func (h *ReviewHandler) ListPublic(c *gin.Context) {
	filter := parseReviewFilter(c, string(ReviewStatusPublished))
	res, err := h.service.List(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	res.Items = formatReviewsMediaURLs(c, res.Items)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": res})
}

// ListAdmin handles GET /api/reviews/admin returning reviews across all statuses.
func (h *ReviewHandler) ListAdmin(c *gin.Context) {
	filter := parseReviewFilter(c, "")
	res, err := h.service.List(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	res.Items = formatReviewsMediaURLs(c, res.Items)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": res})
}

// GetSummary handles GET /api/reviews/summary filtered by optional category_id or room_id.
func (h *ReviewHandler) GetSummary(c *gin.Context) {
	summary, err := h.service.GetSummary(c.Query("category_id"), c.Query("room_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": summary})
}

// ListByCategory handles GET /api/reviews/categories/:categoryId returning published
// reviews and their rating summary for a room category.
func (h *ReviewHandler) ListByCategory(c *gin.Context) {
	categoryId := strings.TrimSpace(c.Param("categoryId"))
	filter := parseReviewFilter(c, string(ReviewStatusPublished))
	filter.CategoryId = categoryId

	list, err := h.service.List(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	summary, err := h.service.GetSummary(categoryId, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	list.Items = formatReviewsMediaURLs(c, list.Items)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"summary": summary,
			"reviews": list,
		},
	})
}

// ListByRoom handles GET /api/reviews/rooms/:roomId returning published reviews
// and their rating summary for a specific room SKU.
func (h *ReviewHandler) ListByRoom(c *gin.Context) {
	roomId := strings.TrimSpace(c.Param("roomId"))
	filter := parseReviewFilter(c, string(ReviewStatusPublished))
	filter.RoomId = roomId

	list, err := h.service.List(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	summary, err := h.service.GetSummary("", roomId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	list.Items = formatReviewsMediaURLs(c, list.Items)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"summary": summary,
			"reviews": list,
		},
	})
}

// GetByReservation handles GET /api/reviews/reservation/:reservationId so the
// member portal knows whether a stay has already been reviewed.
func (h *ReviewHandler) GetByReservation(c *gin.Context) {
	items, err := h.service.GetByReservation(c.Param("reservationId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    formatReviewsMediaURLs(c, items),
	})
}

// GetById handles GET /api/reviews/:id.
func (h *ReviewHandler) GetById(c *gin.Context) {
	rev, err := h.service.GetById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": formatReviewMediaURLs(c, rev)})
}

// UpdateStatus handles PATCH /api/reviews/:id/status for admin/manager moderation.
func (h *ReviewHandler) UpdateStatus(c *gin.Context) {
	var req UpdateReviewStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	updated, err := h.service.UpdateStatus(c.Param("id"), req.Status)
	if err != nil {
		code := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			code = http.StatusNotFound
		}
		c.JSON(code, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Review status updated",
		"data":    formatReviewMediaURLs(c, updated),
	})
}

// Delete handles DELETE /api/reviews/:id for admin/manager moderation.
func (h *ReviewHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Param("id")); err != nil {
		code := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			code = http.StatusNotFound
		}
		c.JSON(code, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Review deleted"})
}
