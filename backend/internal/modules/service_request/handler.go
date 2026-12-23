package service_request

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type serviceRequestHandler struct {
	service ServiceRequestServiceInterface
}

// NewServiceRequestHandler creates a new service request handler backed by the given service.
func NewServiceRequestHandler(service ServiceRequestServiceInterface) *serviceRequestHandler {
	return &serviceRequestHandler{service: service}
}

// Create handles POST requests to submit a new guest room service request.
func (h *serviceRequestHandler) Create(c *gin.Context) {
	var dto CreateServiceRequestDto
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	userId := c.GetString("user_id")
	result, err := h.service.CreateRequest(&dto, userId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Room service report successfully sent to Receptionist.",
		"data":    result,
	})
}

// GetAll handles GET requests to list service requests, optionally filtered by the status query parameter.
func (h *serviceRequestHandler) GetAll(c *gin.Context) {
	status := c.Query("status")
	items, err := h.service.GetAll(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

// GetById handles GET requests to retrieve a single service request by its id path parameter.
func (h *serviceRequestHandler) GetById(c *gin.Context) {
	id := c.Param("id")
	item, err := h.service.GetById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

// AssignToHousekeeping handles POST/PUT requests to forward a service request to the housekeeping team.
func (h *serviceRequestHandler) AssignToHousekeeping(c *gin.Context) {
	id := c.Param("id")
	var dto AssignTaskDto
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.service.AssignToHousekeeping(id, &dto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Task successfully forwarded to Housekeeping team.",
	})
}

// CompleteRequest handles POST/PUT requests to mark a service request completed with optional damage charges.
func (h *serviceRequestHandler) CompleteRequest(c *gin.Context) {
	id := c.Param("id")
	var dto CompleteTaskDto
	_ = c.ShouldBindJSON(&dto)

	userId := c.GetString("user_id")
	if err := h.service.CompleteRequest(id, &dto, userId); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Task successfully completed by Housekeeping.",
	})
}

// CancelRequest handles POST/DELETE requests to cancel a service request by its id path parameter.
func (h *serviceRequestHandler) CancelRequest(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.CancelRequest(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Room service report successfully cancelled.",
	})
}
