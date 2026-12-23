package facility

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type FacilityHandler struct {
	service FacilityService
}

// NewFacilityHandler creates a new FacilityHandler backed by the provided FacilityService.
func NewFacilityHandler(service FacilityService) *FacilityHandler {
	return &FacilityHandler{service: service}
}

// GetAllFacilities handles GET requests to list all facilities, returning 200 or 500.
func (h *FacilityHandler) GetAllFacilities(c *gin.Context) {
	data, err := h.service.GetAllFacilities()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// GetFacilityById handles GET requests for a single facility by path parameter "id",
// returning 200 with the facility or 404 if not found.
func (h *FacilityHandler) GetFacilityById(c *gin.Context) {
	id := c.Param("id")
	data, err := h.service.GetFacilityById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// CreateFacility handles POST requests to create a facility from a JSON
// CreateFacilityRequest, returning 201 on success or 400 on error.
func (h *FacilityHandler) CreateFacility(c *gin.Context) {
	var req CreateFacilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.CreateFacility(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Facility created", "data": data})
}

// UpdateFacility handles PUT/PATCH requests to update the facility identified by
// path parameter "id" using a JSON UpdateFacilityRequest, returning 200 or 400.
func (h *FacilityHandler) UpdateFacility(c *gin.Context) {
	id := c.Param("id")
	var req UpdateFacilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.UpdateFacility(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Facility updated", "data": data})
}

// DeleteFacility handles DELETE requests to remove the facility identified by
// path parameter "id", returning 200 on success or 400 on error.
func (h *FacilityHandler) DeleteFacility(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteFacility(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Facility deleted"})
}

// Room Type Facilities
// GetRoomFacilities handles GET requests to list facilities assigned to path parameter
// "roomTypeId", returning 200 on success or 500 on error.
func (h *FacilityHandler) GetRoomFacilities(c *gin.Context) {
	roomTypeId := c.Param("roomTypeId")
	data, err := h.service.GetFacilitiesByRoomType(roomTypeId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// SyncRoomFacilities handles requests to replace facilities assigned to path parameter
// "roomTypeId" using a JSON AssignFacilitiesRequest, returning 200 or 400.
func (h *FacilityHandler) SyncRoomFacilities(c *gin.Context) {
	roomTypeId := c.Param("roomTypeId")
	var req AssignFacilitiesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := h.service.SyncRoomTypeFacilities(roomTypeId, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Facilities synced for room type"})
}

// Room Type Images
// GetRoomImages handles GET requests to list images for path parameter "roomTypeId",
// returning 200 on success or 500 on error.
func (h *FacilityHandler) GetRoomImages(c *gin.Context) {
	roomTypeId := c.Param("roomTypeId")
	data, err := h.service.GetImagesByRoomType(roomTypeId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// AddRoomImage handles POST requests to add an image to path parameter "roomTypeId"
// using a JSON CreateRoomTypeImageRequest, returning 201 on success or 400 on error.
func (h *FacilityHandler) AddRoomImage(c *gin.Context) {
	roomTypeId := c.Param("roomTypeId")
	var req CreateRoomTypeImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.CreateRoomTypeImage(roomTypeId, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Image added to room type", "data": data})
}

// DeleteRoomImage handles DELETE requests to remove the room image identified by
// path parameter "imageId", returning 200 on success or 400 on error.
func (h *FacilityHandler) DeleteRoomImage(c *gin.Context) {
	imageId := c.Param("imageId")
	if err := h.service.DeleteRoomTypeImage(imageId); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room image deleted"})
}

// SetPrimaryRoomImage handles requests to mark path parameter "imageId" as the primary
// image for "roomTypeId", returning 200 on success or 400 on error.
func (h *FacilityHandler) SetPrimaryRoomImage(c *gin.Context) {
	roomTypeId := c.Param("roomTypeId")
	imageId := c.Param("imageId")
	if err := h.service.SetPrimaryImage(roomTypeId, imageId); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Primary image updated"})
}
