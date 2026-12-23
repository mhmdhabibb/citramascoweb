package floor

import (
	"citramascoweb-backend/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

type floorHandler struct {
	service FloorServiceInterface
}

// NewFloorHandler creates a floorHandler backed by service.
func NewFloorHandler(service FloorServiceInterface) *floorHandler {
	return &floorHandler{service: service}
}

// GetAll handles GET requests to retrieve all floors ordered by floor number.
// Returns HTTP 200 with the floor list or HTTP 500 on service error.
func (h *floorHandler) GetAll(c *gin.Context) {
	floors, err := h.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": floors})
}

// GetById handles GET requests to retrieve a floor by its ":id" path parameter.
// Returns HTTP 200 with the floor or HTTP 404 if not found.
func (h *floorHandler) GetById(c *gin.Context) {
	id := c.Param("id")
	fl, err := h.service.GetById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": fl})
}

// Create handles POST requests to create a floor from JSON dto.CreateFloorRequest.
// Returns HTTP 201 on success or HTTP 400 on binding or service error.
func (h *floorHandler) Create(c *gin.Context) {
	var req dto.CreateFloorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.service.Create(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Floor created successfully"})
}

// Update handles PUT/PATCH requests to update the floor identified by ":id".
// Returns HTTP 200 on success or HTTP 400 on binding or service error.
func (h *floorHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateFloorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.service.Update(id, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Floor updated successfully"})
}

// Delete handles DELETE requests to remove the floor identified by ":id".
// Returns HTTP 200 on success or HTTP 400 on service error.
func (h *floorHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Floor deleted successfully"})
}
