package smartlock

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SmartLockHandler struct {
	service SmartLockService
}

// NewSmartLockHandler creates a new SmartLockHandler backed by the given SmartLockService.
func NewSmartLockHandler(service SmartLockService) *SmartLockHandler {
	return &SmartLockHandler{service: service}
}

// GetUnitCredentials handles GET requests to retrieve access credentials for a room unitId.
func (h *SmartLockHandler) GetUnitCredentials(c *gin.Context) {
	unitId := c.Param("unitId")
	data, err := h.service.GetCredentialsByUnit(unitId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// GetReservationCredentials handles GET requests to retrieve access credentials for a reservationId.
func (h *SmartLockHandler) GetReservationCredentials(c *gin.Context) {
	resId := c.Param("reservationId")
	data, err := h.service.GetCredentialsByReservation(resId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// GenerateCredential handles POST requests to issue a new smart lock access credential (auto-generating a 6-digit PIN if omitted).
func (h *SmartLockHandler) GenerateCredential(c *gin.Context) {
	var req CreateCredentialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.GenerateCredential(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Access credential created", "data": data})
}

// RevokeCredential handles POST/DELETE requests to revoke an access credential by id.
func (h *SmartLockHandler) RevokeCredential(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.RevokeCredential(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Access credential revoked"})
}

// GetAccessLogs handles GET requests to list paginated smart lock access logs with optional unit_id filter.
func (h *SmartLockHandler) GetAccessLogs(c *gin.Context) {
	unitId := c.Query("unit_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	data, total, err := h.service.GetAccessLogs(unitId, page, limit)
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

// RecordAccessLog handles POST requests to record a smart lock unlock event log.
func (h *SmartLockHandler) RecordAccessLog(c *gin.Context) {
	var req RecordAccessLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.RecordLog(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Access log recorded", "data": data})
}
