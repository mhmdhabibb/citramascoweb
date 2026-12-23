package reservation

import (
	"citramascoweb-backend/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetLogs handles HTTP requests to retrieve activity logs for the reservation identified by the "id" path parameter.
// It returns 200 with the logs or 500 on service error.
func (h *reservationHandler) GetLogs(c *gin.Context) {
	logs, err := h.reservationService.GetLogs(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": logs})
}

// CreateLog handles HTTP requests to create a reservation log entry from a JSON CreateReservationLogRequest body.
// It falls back to the "id" path parameter for ReservationId and "user_id" context value for HandledById, returning 201 on success.
func (h *reservationHandler) CreateLog(c *gin.Context) {
	var req dto.CreateReservationLogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	if idParam := c.Param("id"); idParam != "" && req.ReservationId == "" {
		req.ReservationId = idParam
	}
	if userId := c.GetString("user_id"); userId != "" && req.HandledById == nil {
		req.HandledById = &userId
	}

	logEntry, err := h.reservationService.CreateLog(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Reservation log created successfully", "data": logEntry})
}

// DeleteLog handles HTTP requests to delete a reservation log identified by the "logId" path parameter.
// It returns 200 on success or 500 on service error.
func (h *reservationHandler) DeleteLog(c *gin.Context) {
	if err := h.reservationService.DeleteLog(c.Param("logId")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation log deleted successfully"})
}

// GetItems handles HTTP requests to retrieve per-night items for the reservation identified by the "id" path parameter.
// It returns 200 with the items or 500 on service error.
func (h *reservationHandler) GetItems(c *gin.Context) {
	items, err := h.reservationService.GetItems(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

// CreateItem handles HTTP requests to create a reservation stay item from a JSON CreateReservationItemRequest body.
// It defaults ReservationId from the "id" path parameter if omitted and returns 201 on success.
func (h *reservationHandler) CreateItem(c *gin.Context) {
	var req dto.CreateReservationItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	if idParam := c.Param("id"); idParam != "" && req.ReservationId == "" {
		req.ReservationId = idParam
	}

	item, err := h.reservationService.CreateItem(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Reservation item created successfully", "data": item})
}

// DeleteItem handles HTTP requests to delete a reservation item identified by the "itemId" path parameter.
// It returns 200 on success or 500 on service error.
func (h *reservationHandler) DeleteItem(c *gin.Context) {
	if err := h.reservationService.DeleteItem(c.Param("itemId")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation item deleted successfully"})
}

// GetExtras handles HTTP requests to retrieve extras/inclusions attached to the reservation identified by the "id" path parameter.
// It returns 200 with the extras or 500 on service error.
func (h *reservationHandler) GetExtras(c *gin.Context) {
	extras, err := h.reservationService.GetExtras(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": extras})
}

// AddExtra handles HTTP requests to add an extra or inclusion to the reservation identified by the "id" path parameter.
// It binds a JSON ReservationExtraInput body and returns 201 with the created extra or 400 on error.
func (h *reservationHandler) AddExtra(c *gin.Context) {
	var req dto.ReservationExtraInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	extra, err := h.reservationService.AddExtra(c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Reservation extra added successfully", "data": extra})
}

// DeleteExtra handles HTTP requests to remove an extra/inclusion from the reservation identified by "id".
// It reads the extra identifier from the "extraId" path parameter (falling back to "inclusionId") and returns 200 on success.
func (h *reservationHandler) DeleteExtra(c *gin.Context) {
	extraId := c.Param("extraId")
	if extraId == "" {
		extraId = c.Param("inclusionId")
	}
	if err := h.reservationService.DeleteExtra(c.Param("id"), extraId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation extra deleted successfully"})
}

// GetGuests handles HTTP requests to retrieve guests attached to the reservation identified by the "id" path parameter.
// It returns 200 with the guests or 500 on service error.
func (h *reservationHandler) GetGuests(c *gin.Context) {
	guests, err := h.reservationService.GetGuests(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": guests})
}

// AddGuest handles HTTP requests to add a guest to the reservation identified by the "id" path parameter.
// It reads an optional "reservation_room_id" query parameter and returns 201 with the created guest or 400 on error.
func (h *reservationHandler) AddGuest(c *gin.Context) {
	var req dto.ReservationGuestInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	var roomRowId *string
	if rId := c.Query("reservation_room_id"); rId != "" {
		roomRowId = &rId
	}

	g, err := h.reservationService.AddGuest(c.Param("id"), &req, roomRowId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Guest added to reservation", "data": g})
}

// DeleteGuest handles HTTP requests to remove a reservation guest row identified by the "guestRowId" path parameter.
// It returns 200 on success or 500 on service error.
func (h *reservationHandler) DeleteGuest(c *gin.Context) {
	if err := h.reservationService.DeleteGuest(c.Param("guestRowId")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Guest removed from reservation"})
}

// GetPayments handles HTTP requests to retrieve payments recorded for the reservation identified by the "id" path parameter.
// It returns 200 with the payments or 500 on service error.
func (h *reservationHandler) GetPayments(c *gin.Context) {
	payments, err := h.reservationService.GetPayments(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": payments})
}

// AddPayment handles HTTP requests to record a payment against the reservation identified by the "id" path parameter.
// It passes the authenticated "user_id" context value to the service and returns 201 with the created payment or 400 on error.
func (h *reservationHandler) AddPayment(c *gin.Context) {
	var req dto.CreateReservationPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	p, err := h.reservationService.AddPayment(c.Param("id"), &req, c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Payment recorded successfully", "data": p})
}

// DeletePayment handles HTTP requests to remove a reservation payment identified by the "paymentId" path parameter.
// It returns 200 on success or 500 on service error.
func (h *reservationHandler) DeletePayment(c *gin.Context) {
	if err := h.reservationService.DeletePayment(c.Param("paymentId")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Payment removed successfully"})
}

// GetInclusions handles HTTP requests to list the inclusions catalog, optionally filtered by "active_only" or "activeOnly" query parameter.
// It returns 200 with the catalog list or 500 on service error.
func (h *reservationHandler) GetInclusions(c *gin.Context) {
	activeOnly := c.Query("active_only") == "true" || c.Query("activeOnly") == "true"
	list, err := h.reservationService.ListInclusions(activeOnly)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

// CreateInclusion handles HTTP requests to create a new inclusion catalog item from a JSON CreateInclusionRequest body.
// It returns 201 with the created inclusion or 400 on binding/service error.
func (h *reservationHandler) CreateInclusion(c *gin.Context) {
	var req dto.CreateInclusionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	inc, err := h.reservationService.CreateInclusion(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Inclusion created successfully", "data": inc})
}

// UpdateInclusion handles HTTP requests to update an inclusion catalog item identified by the "id" path parameter
// using a JSON UpdateInclusionRequest body. It returns 200 with the updated inclusion or 400 on error.
func (h *reservationHandler) UpdateInclusion(c *gin.Context) {
	var req dto.UpdateInclusionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	inc, err := h.reservationService.UpdateInclusion(c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Inclusion updated successfully", "data": inc})
}

// DeleteInclusion handles HTTP requests to delete an inclusion catalog item identified by the "id" path parameter.
// It returns 200 on success or 500 on service error.
func (h *reservationHandler) DeleteInclusion(c *gin.Context) {
	if err := h.reservationService.DeleteInclusion(c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Inclusion deleted successfully"})
}
