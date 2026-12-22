package reservation

import (
	"citramascoweb-backend/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *reservationHandler) GetLogs(c *gin.Context) {
	logs, err := h.reservationService.GetLogs(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": logs})
}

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

func (h *reservationHandler) DeleteLog(c *gin.Context) {
	if err := h.reservationService.DeleteLog(c.Param("logId")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation log deleted successfully"})
}

func (h *reservationHandler) GetItems(c *gin.Context) {
	items, err := h.reservationService.GetItems(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}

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

func (h *reservationHandler) DeleteItem(c *gin.Context) {
	if err := h.reservationService.DeleteItem(c.Param("itemId")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation item deleted successfully"})
}

func (h *reservationHandler) GetExtras(c *gin.Context) {
	extras, err := h.reservationService.GetExtras(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": extras})
}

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

func (h *reservationHandler) GetGuests(c *gin.Context) {
	guests, err := h.reservationService.GetGuests(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": guests})
}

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

func (h *reservationHandler) DeleteGuest(c *gin.Context) {
	if err := h.reservationService.DeleteGuest(c.Param("guestRowId")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Guest removed from reservation"})
}

func (h *reservationHandler) GetPayments(c *gin.Context) {
	payments, err := h.reservationService.GetPayments(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": payments})
}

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

func (h *reservationHandler) DeletePayment(c *gin.Context) {
	if err := h.reservationService.DeletePayment(c.Param("paymentId")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Payment removed successfully"})
}

func (h *reservationHandler) GetInclusions(c *gin.Context) {
	activeOnly := c.Query("active_only") == "true" || c.Query("activeOnly") == "true"
	list, err := h.reservationService.ListInclusions(activeOnly)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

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

func (h *reservationHandler) DeleteInclusion(c *gin.Context) {
	if err := h.reservationService.DeleteInclusion(c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Inclusion deleted successfully"})
}
