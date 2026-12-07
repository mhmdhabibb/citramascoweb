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

func NewRoomUnitHandler(service RoomUnitServiceInterface) *roomUnitHandler {
	return &roomUnitHandler{service: service}
}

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

func (h *roomUnitHandler) GetById(c *gin.Context) {
	id := c.Param("id")
	unit, err := h.service.GetById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": unit})
}

func (h *roomUnitHandler) GetNextAvailable(c *gin.Context) {
	roomId := c.Param("roomId")
	unit, err := h.service.GetNextAvailableUnit(roomId)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "Tidak ada unit kamar yang tersedia untuk tipe ini"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": unit})
}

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

func (h *roomUnitHandler) GetAllStatuses(c *gin.Context) {
	statuses, err := h.service.GetAllStatuses()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": statuses})
}

func (h *roomUnitHandler) GetStatusById(c *gin.Context) {
	id := c.Param("id")
	status, err := h.service.GetStatusById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": status})
}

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

func (h *roomUnitHandler) DeleteStatus(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteStatus(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room status deleted successfully"})
}
