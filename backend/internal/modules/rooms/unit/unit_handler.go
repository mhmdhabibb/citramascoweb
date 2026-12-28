package unit

import (
	"citramascoweb-backend/internal/dto"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type roomUnitHandler struct {
	service RoomUnitServiceInterface
}

// NewRoomUnitHandler creates a roomUnitHandler backed by service.
func NewRoomUnitHandler(service RoomUnitServiceInterface) *roomUnitHandler {
	return &roomUnitHandler{service: service}
}

// GetAll handles GET requests to list room units filtered by optional room_id,
// floor_id, check_in_date, and check_out_date query parameters.
func (h *roomUnitHandler) GetAll(c *gin.Context) {
	roomId := c.Query("room_id")
	floorId := c.Query("floor_id")
	checkInStr := c.Query("check_in_date")
	checkOutStr := c.Query("check_out_date")

	var checkInPtr, checkOutPtr *time.Time
	if checkInStr != "" && checkOutStr != "" {
		if ci, err := dto.ParseCustomDate(checkInStr); err == nil && ci != nil {
			t := time.Time(*ci)
			checkInPtr = &t
		}
		if co, err := dto.ParseCustomDate(checkOutStr); err == nil && co != nil {
			t := time.Time(*co)
			checkOutPtr = &t
		}
	}

	units, err := h.service.GetByFilterWithDates(roomId, floorId, checkInPtr, checkOutPtr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": units})
}

// GetById handles GET requests to fetch a room unit by its ":id" path parameter.
// Returns HTTP 200 with the unit or HTTP 404 if not found.
func (h *roomUnitHandler) GetById(c *gin.Context) {
	id := c.Param("id")
	unit, err := h.service.GetById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": unit})
}

// GetNextAvailable handles GET requests to retrieve the next available room unit
// for the room type specified by the ":roomId" path parameter.
func (h *roomUnitHandler) GetNextAvailable(c *gin.Context) {
	roomId := c.Param("roomId")
	unit, err := h.service.GetNextAvailableUnit(roomId)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Tidak ada unit kamar yang tersedia untuk tipe ini"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": unit})
}

// Create handles POST requests to create a room unit from JSON dto.CreateRoomUnitRequest.
// Returns HTTP 201 on success or HTTP 400 on binding or service error.
func (h *roomUnitHandler) Create(c *gin.Context) {
	var req dto.CreateRoomUnitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.service.Create(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Room unit added successfully"})
}

// CreateBulk handles POST requests to insert multiple room units in one call.
// Returns HTTP 201 with created units and skipped duplicate numbers.
func (h *roomUnitHandler) CreateBulk(c *gin.Context) {
	var req dto.BulkCreateRoomUnitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	created, skipped, err := h.service.CreateBulk(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Room units added successfully",
		"data": gin.H{
			"created":       created,
			"skipped":       skipped,
			"created_count": len(created),
			"skipped_count": len(skipped),
		},
	})
}

// Update handles PUT/PATCH requests to update the room unit identified by ":id".
// Returns HTTP 200 on success or HTTP 400 on binding or service error.
func (h *roomUnitHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateRoomUnitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.service.Update(id, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room unit updated successfully"})
}

// UpdateStatus handles PATCH requests to update the operational status of the
// room unit identified by ":id" from JSON dto.UpdateRoomUnitStatusRequest.
func (h *roomUnitHandler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateRoomUnitStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.service.UpdateStatus(id, req.Status); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room status changed successfully"})
}

// ForceUpdateAllToVacantClean handles PATCH requests to reset all non-deleted
// room units to the Vacant Clean status loaded from the room_status table.
func (h *roomUnitHandler) ForceUpdateAllToVacantClean(c *gin.Context) {
	affected, rs, err := h.service.ForceUpdateAllToVacantClean()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "All room units updated to Vacant Clean status",
		"data": gin.H{
			"updated_count": affected,
			"room_status":   rs,
		},
	})
}

// Delete handles DELETE requests to remove the room unit identified by ":id".
// Returns HTTP 200 on success or HTTP 400 on service error.
func (h *roomUnitHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room unit deleted successfully"})
}

// ---------------------------------------------------------------------------
// RoomStatus Handlers
// ---------------------------------------------------------------------------

// GetAllStatuses handles GET requests to retrieve all room status master records.
// Returns HTTP 200 with the list or HTTP 500 on service error.
func (h *roomUnitHandler) GetAllStatuses(c *gin.Context) {
	statuses, err := h.service.GetAllStatuses()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": statuses})
}

// GetStatusById handles GET requests to fetch a room status master record by ":id".
// Returns HTTP 200 with the status or HTTP 404 if not found.
func (h *roomUnitHandler) GetStatusById(c *gin.Context) {
	id := c.Param("id")
	status, err := h.service.GetStatusById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": status})
}

// CreateStatus handles POST requests to create a room status master record.
// Returns HTTP 201 on success or HTTP 400 on binding or service error.
func (h *roomUnitHandler) CreateStatus(c *gin.Context) {
	var req dto.CreateRoomStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.service.CreateStatus(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Room status created successfully"})
}

// UpdateStatusModel handles PUT/PATCH requests to update the room status master
// record identified by ":id". Returns HTTP 200 on success or HTTP 400 on error.
func (h *roomUnitHandler) UpdateStatusModel(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateRoomStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.service.UpdateStatusModel(id, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room status updated successfully"})
}

// DeleteStatus handles DELETE requests to remove the room status master record ":id".
// Returns HTTP 200 on success or HTTP 400 on service error.
func (h *roomUnitHandler) DeleteStatus(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteStatus(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room status deleted successfully"})
}
