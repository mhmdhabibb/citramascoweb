package sla

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SLAHandler struct {
	service SLAService
}

// NewSLAHandler creates a new SLAHandler backed by the given SLAService.
func NewSLAHandler(service SLAService) *SLAHandler {
	return &SLAHandler{service: service}
}

// Policies
// GetPolicies handles GET requests to list all SLA policies.
func (h *SLAHandler) GetPolicies(c *gin.Context) {
	data, err := h.service.GetPolicies()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// CreatePolicy handles POST requests to bind and create a new SLA policy.
func (h *SLAHandler) CreatePolicy(c *gin.Context) {
	var req CreateSLAPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.CreatePolicy(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "SLA Policy created", "data": data})
}

// UpdatePolicy handles PUT/PATCH requests to update an existing SLA policy by id.
func (h *SLAHandler) UpdatePolicy(c *gin.Context) {
	id := c.Param("id")
	var req UpdateSLAPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.UpdatePolicy(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "SLA Policy updated", "data": data})
}

// DeletePolicy handles DELETE requests to remove an SLA policy by id.
func (h *SLAHandler) DeletePolicy(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeletePolicy(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "SLA Policy deleted"})
}

// Tasks
// GetTasks handles GET requests to list operational tasks with optional status, task_type, assigned_to, page, and limit filters.
func (h *SLAHandler) GetTasks(c *gin.Context) {
	status := c.Query("status")
	taskType := c.Query("task_type")
	assignedTo := c.Query("assigned_to")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	data, total, err := h.service.GetTasks(status, taskType, assignedTo, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// GetTaskById handles GET requests to retrieve a single operational task by id.
func (h *SLAHandler) GetTaskById(c *gin.Context) {
	id := c.Param("id")
	data, err := h.service.GetTaskById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// CreateTask handles POST requests to create a new operational task reported by the authenticated user.
func (h *SLAHandler) CreateTask(c *gin.Context) {
	userId := c.GetString("user_id")
	var req CreateOperationalTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.CreateTask(userId, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Task created", "data": data})
}

// AssignTask handles POST/PUT requests to assign an operational task to a staff member.
func (h *SLAHandler) AssignTask(c *gin.Context) {
	id := c.Param("id")
	var req AssignTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.AssignTask(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Task assigned", "data": data})
}

// UpdateTaskStatus handles PUT/PATCH requests to transition an operational task status and evaluate SLA breaches.
func (h *SLAHandler) UpdateTaskStatus(c *gin.Context) {
	id := c.Param("id")
	var req UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.UpdateTaskStatus(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Task status updated", "data": data})
}

// GetPerformance handles GET requests to retrieve daily staff SLA performance snapshots for an optional date range.
func (h *SLAHandler) GetPerformance(c *gin.Context) {
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	data, err := h.service.GetDailyPerformance(startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}
