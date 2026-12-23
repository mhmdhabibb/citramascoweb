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

// NewHousekeepingHandler creates a new HousekeepingHandler backed by the given HousekeepingService.
func NewHousekeepingHandler(service HousekeepingService) *HousekeepingHandler {
	return &HousekeepingHandler{service: service}
}

// extractBearerToken parses the Bearer token from the Authorization request header, returning "" if absent or malformed.
func extractBearerToken(c *gin.Context) string {
	authHeader := c.GetHeader("Authorization")
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return strings.TrimSpace(parts[1])
	}
	return ""
}

// GetDirtyRooms handles GET requests to list all room units currently marked dirty along with any active cleaning task.
func (h *HousekeepingHandler) GetDirtyRooms(c *gin.Context) {
	items, err := h.service.GetDirtyRooms()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

// GetAvailableStaff handles GET requests to list housekeeping staff filtered by shift status at the optional "at" timestamp.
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

// GetTasks handles GET requests to list housekeeping tasks filtered by status, room_unit_id, assigned_to, and shift_name.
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

// GetTaskById handles GET requests to retrieve a single housekeeping task by its id path parameter.
func (h *HousekeepingHandler) GetTaskById(c *gin.Context) {
	id := c.Param("id")
	task, err := h.service.GetTaskById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": task})
}

// AssignDirtyRoom handles POST requests to assign one or more housekeeping staff members to clean a dirty room unit.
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

// StartTask handles POST/PUT requests to transition an assigned housekeeping task to in_progress.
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

// CompleteTask handles POST/PUT requests to complete a housekeeping task and mark its room unit as Vacant Clean.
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

// CleanRoomUnit handles POST/PUT requests to directly mark a room unit clean (completing any active task if present).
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

// CancelTask handles POST/DELETE requests to cancel an active housekeeping task.
func (h *HousekeepingHandler) CancelTask(c *gin.Context) {
	id := c.Param("id")
	task, err := h.service.CancelTask(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Housekeeping task cancelled", "data": task})
}
