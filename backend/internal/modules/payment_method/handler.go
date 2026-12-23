package payment_method

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type PaymentMethodHandler struct {
	service PaymentMethodService
}

// NewPaymentMethodHandler constructs a PaymentMethodHandler backed by the given PaymentMethodService.
func NewPaymentMethodHandler(service PaymentMethodService) *PaymentMethodHandler {
	return &PaymentMethodHandler{service: service}
}

// GetAll handles GET /payment-methods with optional active_only, category, and search query filters.
func (h *PaymentMethodHandler) GetAll(c *gin.Context) {
	activeOnly := c.Query("active_only") == "true"
	category := c.Query("category")
	search := c.Query("search")

	data, err := h.service.GetAll(activeOnly, category, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// GetById handles GET /payment-methods/:id and returns the matching payment method or HTTP 404.
func (h *PaymentMethodHandler) GetById(c *gin.Context) {
	id := c.Param("id")
	data, err := h.service.GetById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// Create handles POST /payment-methods, binding CreatePaymentMethodRequest and returning HTTP 201 on success.
func (h *PaymentMethodHandler) Create(c *gin.Context) {
	var req CreatePaymentMethodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.Create(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Payment method created", "data": data})
}

// Update handles PUT/PATCH /payment-methods/:id, binding UpdatePaymentMethodRequest and updating the record.
func (h *PaymentMethodHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req UpdatePaymentMethodRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Payment method updated", "data": data})
}

// UpdateStatus handles PATCH /payment-methods/:id/status, toggling the active flag for the payment method.
func (h *PaymentMethodHandler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	var req UpdatePaymentMethodStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.UpdateStatus(id, *req.IsActive)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Payment method status updated", "data": data})
}

// Delete handles DELETE /payment-methods/:id and soft-deletes the specified payment method.
func (h *PaymentMethodHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Payment method deleted"})
}
