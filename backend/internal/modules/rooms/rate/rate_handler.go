package rate

import (
	"citramascoweb-backend/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

type rateHandler struct {
	rateService RateServiceInterface
}

// NewRommRateHandler creates a rateHandler backed by rateService.
// Kept for compatibility alongside NewRoomRateHandler.
func NewRommRateHandler(rateService RateServiceInterface) *rateHandler {
	return &rateHandler{rateService: rateService}
}

// NewRoomRateHandler creates a rateHandler backed by rateService.
func NewRoomRateHandler(rateService RateServiceInterface) *rateHandler {
	return &rateHandler{rateService: rateService}
}

// GetAll handles GET requests to retrieve all room rates.
// Returns HTTP 200 with the rates list or HTTP 500 on service error.
func (h *rateHandler) GetAll(c *gin.Context) {
	rates, err := h.rateService.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": rates})
}

// GetById handles GET requests to fetch a room rate by its ":id" path parameter.
// Returns HTTP 200 with the rate or HTTP 404 if not found.
func (h *rateHandler) GetById(c *gin.Context) {
	rate, err := h.rateService.GetById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": rate})
}

// GetByStatus handles GET requests to filter room rates by the "is_active"
// query parameter ("true" for active, any other value for inactive).
func (h *rateHandler) GetByStatus(c *gin.Context) {
	status := c.Query("is_active") == "true"
	rates, err := h.rateService.GetByStatus(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": rates})
}

// Create handles POST requests to create a room rate from JSON dto.CreateRoomRateRequest.
// Returns HTTP 201 on success or HTTP 400 on binding or service error.
func (h *rateHandler) Create(c *gin.Context) {
	var req dto.CreateRoomRateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.rateService.Create(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Room rate created successfully"})
}

// Store delegates to Create to handle POST requests for creating a room rate.
func (h *rateHandler) Store(c *gin.Context) {
	h.Create(c)
}

// Update handles PUT/PATCH requests to update the room rate identified by ":id".
// Returns HTTP 200 on success or HTTP 400 on binding or service error.
func (h *rateHandler) Update(c *gin.Context) {
	var req dto.UpdateRoomRateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.rateService.Update(c.Param("id"), &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room rate updated successfully"})
}

// UpdateStatus handles PATCH requests to toggle the is_active flag on the
// room rate identified by ":id".
func (h *rateHandler) UpdateStatus(c *gin.Context) {
	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.rateService.UpdateStatus(c.Param("id"), req.IsActive); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room rate status updated successfully"})
}

// Delete handles DELETE requests to remove the room rate identified by ":id".
// Returns HTTP 200 on success or HTTP 400 on service error.
func (h *rateHandler) Delete(c *gin.Context) {
	if err := h.rateService.Delete(c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room rate deleted successfully"})
}
