package payment

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetPaymentMethods handles GET requests to list configured payment methods, optionally restricted to active ones.
func (h *PaymentHandler) GetPaymentMethods(c *gin.Context) {
	data, err := h.service.GetPaymentMethods(c.Query("active_only") == "true")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// CreatePaymentMethod handles POST requests to bind and create a new payment method configuration.
func (h *PaymentHandler) CreatePaymentMethod(c *gin.Context) {
	var req CreatePaymentMethodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.CreatePaymentMethod(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Payment method created", "data": data})
}

// UpdatePaymentMethod handles PUT/PATCH requests to update an existing payment method configuration by id.
func (h *PaymentHandler) UpdatePaymentMethod(c *gin.Context) {
	var req UpdatePaymentMethodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.UpdatePaymentMethod(c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Payment method updated", "data": data})
}

// DeletePaymentMethod handles DELETE requests to remove a payment method configuration by id.
func (h *PaymentHandler) DeletePaymentMethod(c *gin.Context) {
	if err := h.service.DeletePaymentMethod(c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Payment method deleted"})
}
