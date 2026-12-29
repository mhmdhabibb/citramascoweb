package housekeeping

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func callerIdentity(c *gin.Context) (userId, role, name string) {
	userId = c.GetString("user_id")
	role = c.GetString("role")
	name = strings.TrimSpace(c.GetString("name"))
	if name == "" {
		name = strings.TrimSpace(c.GetString("username"))
	}
	if name == "" {
		name = strings.TrimSpace(c.GetString("email"))
	}
	if name == "" {
		name = userId
	}
	return userId, role, name
}

// --- Dashboard ---

func (h *HousekeepingHandler) GetDashboard(c *gin.Context) {
	dateISO := c.Query("date")
	resp, err := h.service.GetDashboard(dateISO)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": resp})
}

// --- Settings ---

func (h *HousekeepingHandler) GetSettings(c *gin.Context) {
	settings, err := h.service.GetSettings()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": settings})
}

func (h *HousekeepingHandler) UpdateSettings(c *gin.Context) {
	var req UpdateSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId, _, name := callerIdentity(c)
	settings, err := h.service.UpdateSettings(userId, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Housekeeping settings updated", "data": settings})
}

// --- Attendants Roster ---

func (h *HousekeepingHandler) GetAttendants(c *gin.Context) {
	includeInactive := strings.EqualFold(c.Query("include_inactive"), "true")
	list, err := h.service.GetAttendants(includeInactive)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *HousekeepingHandler) CreateAttendant(c *gin.Context) {
	var req SaveAttendantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	att, err := h.service.CreateAttendant(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Housekeeping attendant created", "data": att})
}

func (h *HousekeepingHandler) UpdateAttendant(c *gin.Context) {
	id := c.Param("id")
	var req SaveAttendantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	att, err := h.service.UpdateAttendant(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Housekeeping attendant updated", "data": att})
}

func (h *HousekeepingHandler) DeleteAttendant(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteAttendant(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Housekeeping attendant deleted"})
}

// --- OOO Tickets ---

func (h *HousekeepingHandler) GetOOOTickets(c *gin.Context) {
	tickets, err := h.service.GetOOOTickets(c.Query("status"), c.Query("room_unit_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tickets})
}

func (h *HousekeepingHandler) CreateOOOTicket(c *gin.Context) {
	var req CreateOOOTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId, role, name := callerIdentity(c)
	ticket, err := h.service.CreateOOOTicket(userId, role, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "OOO ticket created", "data": ticket})
}

func (h *HousekeepingHandler) CloseOOOTicket(c *gin.Context) {
	id := c.Param("id")
	var req CloseOOOTicketRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	}
	userId, role, name := callerIdentity(c)
	ticket, err := h.service.CloseOOOTicket(id, userId, role, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "OOO ticket closed and room marked Dirty", "data": ticket})
}

// --- Room Supervisor Actions ---

func (h *HousekeepingHandler) InspectRoomUnit(c *gin.Context) {
	roomUnitId := c.Param("roomUnitId")
	var req InspectRoomRequest
	if c.Request.ContentLength > 0 {
		_ = c.ShouldBindJSON(&req)
	}
	userId, role, name := callerIdentity(c)
	updated, err := h.service.InspectRoomUnit(roomUnitId, userId, role, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room inspected and ready", "data": updated})
}

func (h *HousekeepingHandler) OverrideRoomStatus(c *gin.Context) {
	roomUnitId := c.Param("roomUnitId")
	var req OverrideRoomStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId, role, name := callerIdentity(c)
	updated, err := h.service.OverrideRoomStatus(roomUnitId, userId, role, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room status overridden", "data": updated})
}

func (h *HousekeepingHandler) RequestRoomPriority(c *gin.Context) {
	roomUnitId := c.Param("roomUnitId")
	var req RoomPriorityRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	}
	userId, role, name := callerIdentity(c)
	updated, err := h.service.RequestRoomPriority(roomUnitId, userId, role, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room cleaning priority updated", "data": updated})
}

// --- Audit Logs ---

func (h *HousekeepingHandler) GetAuditLogs(c *gin.Context) {
	limit := 100
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	logs, err := h.service.GetAuditLogs(c.Query("room_unit_id"), c.Query("action"), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": logs})
}

// --- Room Cleaning & Supply Approvals ---

func (h *HousekeepingHandler) GetRoomApprovals(c *gin.Context) {
	list, err := h.service.GetRoomApprovals(c.Query("status"), c.Query("search"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *HousekeepingHandler) GetRoomApprovalById(c *gin.Context) {
	approval, err := h.service.GetRoomApprovalById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": approval})
}

func (h *HousekeepingHandler) CreateRoomApproval(c *gin.Context) {
	var req CreateRoomApprovalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId, _, name := callerIdentity(c)
	approval, err := h.service.CreateRoomApproval(userId, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Housekeeping approval request submitted", "data": approval})
}

func (h *HousekeepingHandler) DecideRoomApproval(c *gin.Context) {
	var req ApprovalDecisionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId, role, name := callerIdentity(c)
	approval, err := h.service.DecideRoomApproval(c.Param("id"), userId, role, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Approval decision saved", "data": approval})
}

// --- Homestay Area Checklist ---

func (h *HousekeepingHandler) GetChecklistAreas(c *gin.Context) {
	areas, err := h.service.GetChecklistAreas()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": areas})
}

func (h *HousekeepingHandler) GetAreaChecklistDaily(c *gin.Context) {
	resp, err := h.service.GetAreaChecklistDaily(c.Query("date"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": resp})
}

func (h *HousekeepingHandler) GetAreaChecklistMonthly(c *gin.Context) {
	resp, err := h.service.GetAreaChecklistMonthly(c.Query("month"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": resp})
}

func (h *HousekeepingHandler) UpsertAreaCheck(c *gin.Context) {
	var req UpsertAreaCheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId, role, name := callerIdentity(c)
	entry, err := h.service.UpsertAreaCheck(userId, role, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Area checklist updated", "data": entry})
}

func (h *HousekeepingHandler) DeleteAreaCheck(c *gin.Context) {
	areaId := c.Query("area_id")
	dateISO := c.Query("date")
	if err := h.service.DeleteAreaCheck(areaId, dateISO); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Area checklist entry cleared"})
}

func (h *HousekeepingHandler) MarkRemainingAreasDone(c *gin.Context) {
	var req MarkRemainingDoneRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	}
	userId, role, name := callerIdentity(c)
	resp, err := h.service.MarkRemainingAreasDone(userId, role, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Remaining areas marked done", "data": resp})
}

func (h *HousekeepingHandler) GetAreaSubmissions(c *gin.Context) {
	list, err := h.service.GetAreaSubmissions(c.Query("date"), c.Query("month"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *HousekeepingHandler) CreateAreaSubmission(c *gin.Context) {
	var req CreateAreaSubmissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId, role, name := callerIdentity(c)
	sub, err := h.service.CreateAreaSubmission(userId, role, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Area checklist report submitted", "data": sub})
}

// --- Lost & Found ---

func (h *HousekeepingHandler) GetLostAndFoundItems(c *gin.Context) {
	list, err := h.service.GetLostAndFoundItems(c.Query("status"), c.Query("search"), c.Query("room_number"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *HousekeepingHandler) GetLostAndFoundById(c *gin.Context) {
	item, err := h.service.GetLostAndFoundById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

func (h *HousekeepingHandler) CreateLostAndFound(c *gin.Context) {
	var req CreateLostAndFoundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId, _, name := callerIdentity(c)
	item, err := h.service.CreateLostAndFound(userId, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Lost & found report submitted", "data": item})
}

func (h *HousekeepingHandler) UpdateLostAndFound(c *gin.Context) {
	var req UpdateLostAndFoundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	item, err := h.service.UpdateLostAndFound(c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Lost & found report updated", "data": item})
}

func (h *HousekeepingHandler) ReturnLostAndFound(c *gin.Context) {
	var req ReturnLostAndFoundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	_, _, name := callerIdentity(c)
	item, err := h.service.ReturnLostAndFound(c.Param("id"), name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Lost & found item marked as returned", "data": item})
}

func (h *HousekeepingHandler) LogLostAndFoundEmail(c *gin.Context) {
	var req EmailLogLostAndFoundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	item, err := h.service.LogLostAndFoundEmail(c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Guest email notification logged", "data": item})
}

func (h *HousekeepingHandler) DeleteLostAndFound(c *gin.Context) {
	if err := h.service.DeleteLostAndFound(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Lost & found report deleted"})
}
