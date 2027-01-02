package payment

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	service PaymentService
}

// NewPaymentHandler creates a new PaymentHandler backed by the given PaymentService.
func NewPaymentHandler(service PaymentService) *PaymentHandler {
	return &PaymentHandler{service: service}
}

// GetPayments handles GET requests to list payments using query filter parameters and pagination.
func (h *PaymentHandler) GetPayments(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	filter := PaymentFilter{
		ReservationId: c.Query("reservation_id"),
		Status:        c.Query("status"),
		PaymentMethod: c.Query("payment_method"),
		PaymentType:   c.Query("payment_type"),
		Search:        c.Query("search"),
		StartDate:     c.Query("start_date"),
		EndDate:       c.Query("end_date"),
		Page:          page,
		Limit:         limit,
	}

	data, total, err := h.service.GetPayments(filter)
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

// GetPaymentById handles GET requests to retrieve a single payment by its id path parameter.
func (h *PaymentHandler) GetPaymentById(c *gin.Context) {
	data, err := h.service.GetPaymentById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// GetReservationPayments handles GET requests to fetch the payment summary and history for a reservationId.
func (h *PaymentHandler) GetReservationPayments(c *gin.Context) {
	data, err := h.service.GetReservationPayments(c.Param("reservationId"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// GetSummaryStats handles GET requests to retrieve aggregated payment totals filtered by optional start_date and end_date.
func (h *PaymentHandler) GetSummaryStats(c *gin.Context) {
	data, err := h.service.GetSummaryStats(c.Query("start_date"), c.Query("end_date"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// CreatePayment handles POST requests to record a new payment for a reservation.
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	var req CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.CreatePayment(&req, c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Payment recorded successfully", "data": data})
}

// VerifyPayment handles PUT/POST requests to verify or update the status of a payment record.
func (h *PaymentHandler) VerifyPayment(c *gin.Context) {
	var req VerifyPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.VerifyPayment(c.Param("id"), c.GetString("user_id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Payment verification updated", "data": data})
}

// RefundPayment handles POST requests to process a full or partial refund against an existing payment.
func (h *PaymentHandler) RefundPayment(c *gin.Context) {
	var req RefundPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.RefundPayment(c.Param("id"), c.GetString("user_id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Refund processed successfully", "data": data})
}

// DeletePayment handles DELETE requests to remove a payment record by its id path parameter.
func (h *PaymentHandler) DeletePayment(c *gin.Context) {
	if err := h.service.DeletePayment(c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Payment deleted successfully"})
}

// HandleWebhook handles POST requests for external payment gateway status callbacks.
func (h *PaymentHandler) HandleWebhook(c *gin.Context) {
	var rawBody []byte
	if c.GetBool(ctxWebhookVerified) {
		if b, ok := c.Get(ctxWebhookRawBody); ok {
			rawBody, _ = b.([]byte)
		}
	} else {
		var status int
		var err error
		rawBody, status, err = readAndVerifyWebhook(c)
		if err != nil {
			c.JSON(status, gin.H{"success": false, "message": err.Error()})
			return
		}
	}

	var req PaymentWebhookRequest
	if err := json.Unmarshal(rawBody, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if req.GatewayOrderId == "" || req.Status == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "gateway_order_id and status are required"})
		return
	}
	if req.RawPayload == "" {
		req.RawPayload = string(rawBody)
	}
	data, err := h.service.HandleWebhook(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Webhook processed", "data": data})
}
