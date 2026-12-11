package housekeeping

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type HousekeepingHandler struct {
	service HousekeepingService
}

func NewHousekeepingHandler(service HousekeepingService) *HousekeepingHandler {
	return &HousekeepingHandler{service: service}
}

func extractBearerToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return strings.TrimSpace(parts[1])
	}
	return ""
}

func (h *HousekeepingHandler) GetDirtyRooms(c *gin.Context) {
	items, err := h.service.GetDirtyRooms()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

func (h *HousekeepingHandler) GetAvailableStaff(c *gin.Context) {
	token := extractBearerToken(c)
	onlyOnShift := strings.EqualFold(strings.TrimSpace(c.DefaultQuery("only_on_shift", "true")), "true")
	targetTime := time.Now().In(wibLocation())
	if at := strings.TrimSpace(c.Query("at")); at != "" {
		parsed, err := parseAssignedAtTime(at)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		targetTime = parsed
	}

	staff, err := h.service.GetAvailableHKStaff(token, targetTime, onlyOnShift)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": staff})
}

func (h *HousekeepingHandler) GetTasks(c *gin.Context) {
	status := c.Query("status")
	roomUnitId := c.Query("room_unit_id")
	assignedTo := c.Query("assigned_to")
	shiftName := c.Query("shift_name")

	tasks, err := h.service.GetTasks(status, roomUnitId, assignedTo, shiftName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tasks})
}

func (h *HousekeepingHandler) GetTaskById(c *gin.Context) {
	id := c.Param("id")
	task, err := h.service.GetTaskById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": task})
}

func (h *HousekeepingHandler) AssignDirtyRoom(c *gin.Context) {
	var req AssignHousekeepingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId := c.GetString("user_id")
	token := extractBearerToken(c)
	task, err := h.service.AssignDirtyRoom(userId, token, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Housekeeping staff assigned to dirty room successfully",
		"data":    task,
	})
}

func (h *HousekeepingHandler) StartTask(c *gin.Context) {
	id := c.Param("id")
	userId := c.GetString("user_id")
	role := c.GetString("role")
	task, err := h.service.StartTask(id, userId, role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Housekeeping task started", "data": task})
}

func (h *HousekeepingHandler) CompleteTask(c *gin.Context) {
	id := c.Param("id")
	var req CompleteHousekeepingRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	}
	userId := c.GetString("user_id")
	role := c.GetString("role")
	task, err := h.service.CompleteTask(id, userId, role, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room cleaned and status updated to Vacant Clean", "data": task})
}

func (h *HousekeepingHandler) CleanRoomUnit(c *gin.Context) {
	roomUnitId := c.Param("roomUnitId")
	var req CompleteHousekeepingRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	}
	userId := c.GetString("user_id")
	role := c.GetString("role")
	updatedUnit, err := h.service.CleanRoomUnit(roomUnitId, userId, role, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room cleaned and status updated to Vacant Clean", "data": updatedUnit})
}

func (h *HousekeepingHandler) CancelTask(c *gin.Context) {
	id := c.Param("id")
	task, err := h.service.CancelTask(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Housekeeping task cancelled", "data": task})
}
