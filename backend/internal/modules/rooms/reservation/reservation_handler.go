package reservation

import (
	"citramascoweb-backend/internal/dto"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type reservationHandler struct {
	reservationService *reservationService
}

func NewReservationHandler(reservationService *reservationService) *reservationHandler {
	return &reservationHandler{reservationService: reservationService}
}

func (h *reservationHandler) GetAll(c *gin.Context) {
	reservations, err := h.reservationService.GetAll()
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Reservations retrieved successfully", "data": reservations})
}

func (h *reservationHandler) GetById(c *gin.Context) {
	id := c.Param("id")
	reservation, err := h.reservationService.GetById(id)
	if err != nil {
		c.JSON(404, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Detail of reservation ", "data": reservation})
}

func (h *reservationHandler) Store(c *gin.Context) {

	var req dto.CreateReservationRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}

	userId := c.GetString("user_id")
	created, err := h.reservationService.Store(&req, userId)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Reservation created successfully!", "data": created})
}

func (h *reservationHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateReservationRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}

	updated, err := h.reservationService.Update(id, &req)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Reservation updated successfully!", "data": updated})
}

func (h *reservationHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	err := h.reservationService.Delete(id)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Reservation deleted successfully!"})
}

func (h *reservationHandler) ApproveReservation(c *gin.Context) {
	id := c.Param("id")

	err := h.reservationService.ApproveReservation(id)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Reservation approved successfully!"})
}

func (h *reservationHandler) CancelReservation(c *gin.Context) {
	id := c.Param("id")
	err := h.reservationService.CancelReservation(id)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Reservation cancelled successfully!"})
}

func (h *reservationHandler) RejectReservation(c *gin.Context) {
	id := c.Param("id")
	err := h.reservationService.RejectReservation(id)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Reservation rejected successfully!"})
}

func (h *reservationHandler) CheckAvailability(c *gin.Context) {
	log.Printf("[DEBUG][RESERVATION-HANDLER] Processing availability check request")

	var req dto.CheckAvailabilityRequest
	// Menggunakan ShouldBindQuery untuk membaca query parameters (?check_in_date=...&check_out_date=...)
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Printf("[WARN][RESERVATION-HANDLER] Query binding failed: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid query parameters. Please provide valid check-in and check-out dates.",
		})
		return
	}

	log.Printf("[DEBUG][RESERVATION-HANDLER] Checking dates range: %s to %s (Room ID: '%s')", req.CheckInDate, req.CheckOutDate, req.RoomId)

	// Memanggil fungsi service yang sudah disinkronkan dengan status maintenance
	result, err := h.reservationService.CheckAvailability(&req)
	if err != nil {
		log.Printf("[ERROR][RESERVATION-HANDLER] Service failed to check room availability: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(), // Mengembalikan pesan error validasi dalam bahasa Inggris dari service
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Room availability has been checked successfully.",
		"data":    result,
	})
}

func (h *reservationHandler) CheckIn(c *gin.Context) {
	id := c.Param("id")
	userId := c.GetString("user_id")

	if c.Request.ContentLength > 0 {
		var req dto.CheckInRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error(), "message": err.Error()})
			return
		}
		updated, err := h.reservationService.CheckInWithForm(id, userId, &req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error(), "message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Check-in successful, room status changed to Occupied",
			"data":    updated,
		})
		return
	}

	if err := h.reservationService.CheckIn(id, userId); err != nil {
		c.JSON(400, gin.H{"success": false, "error": err.Error(), "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Check-in successful, room status changed to Occupied"})
}

func (h *reservationHandler) CheckOut(c *gin.Context) {
	id := c.Param("id")
	userId := c.GetString("user_id")
	var req *dto.CheckOutRequest
	if c.Request.ContentLength > 0 {
		var body dto.CheckOutRequest
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
			return
		}
		req = &body
	}
	if err := h.reservationService.CheckOutWithDetails(id, userId, req); err != nil {
		c.JSON(400, gin.H{"success": false, "error": err.Error(), "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Check-out successful, room status changed to Dirty"})
}

func (h *reservationHandler) GetCheckInForm(c *gin.Context) {
	id := c.Param("id")
	form, err := h.reservationService.GetCheckInForm(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": form})
}

func (h *reservationHandler) DownloadCheckInDocx(c *gin.Context) {
	id := c.Param("id")
	docxBytes, filename, err := h.reservationService.GenerateCheckInDocx(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", docxBytes)
}

// ---------------------------------------------------------------------------
// Reservation Logs & Items Handlers
// ---------------------------------------------------------------------------

func (h *reservationHandler) GetLogs(c *gin.Context) {
	reservationId := c.Param("id")
	logs, err := h.reservationService.GetLogs(reservationId)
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

	// Auto-fill reservation_id from param if not in body
	if idParam := c.Param("id"); idParam != "" && req.ReservationId == "" {
		req.ReservationId = idParam
	}

	// Auto-fill handled_by_id from context if available
	if userId := c.GetString("user_id"); userId != "" && req.HandledById == nil {
		req.HandledById = &userId
	}

	logEntry, err := h.reservationService.CreateLog(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Reservation log created successfully",
		"data":    logEntry,
	})
}

func (h *reservationHandler) DeleteLog(c *gin.Context) {
	logId := c.Param("logId")
	if err := h.reservationService.DeleteLog(logId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation log deleted successfully"})
}

func (h *reservationHandler) GetItems(c *gin.Context) {
	reservationId := c.Param("id")
	items, err := h.reservationService.GetItems(reservationId)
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

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Reservation item created successfully",
		"data":    item,
	})
}

func (h *reservationHandler) DeleteItem(c *gin.Context) {
	itemId := c.Param("itemId")
	if err := h.reservationService.DeleteItem(itemId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation item deleted successfully"})
}

// ---------------------------------------------------------------------------
// Quote, Available Units, Extras, Guests & Payments Handlers
// ---------------------------------------------------------------------------

func (h *reservationHandler) CalculateQuote(c *gin.Context) {
	var req dto.CalculateQuoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	quote, err := h.reservationService.CalculateQuote(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": quote})
}

func (h *reservationHandler) GetAvailableUnits(c *gin.Context) {
	var req dto.CheckAvailabilityRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid query parameters. Provide check_in_date and check_out_date."})
		return
	}

	excludeId := c.Query("exclude_reservation_id")
	availUnits, allUnits, err := h.reservationService.GetUnitsWithStatus(&req, excludeId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"available_count": len(availUnits),
			"total_count":     len(allUnits),
			"units":           availUnits,
			"all_units":       allUnits,
		},
	})
}

func (h *reservationHandler) GetExtras(c *gin.Context) {
	reservationId := c.Param("id")
	extras, err := h.reservationService.GetExtras(reservationId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": extras})
}

func (h *reservationHandler) AddExtra(c *gin.Context) {
	reservationId := c.Param("id")
	var req dto.ReservationExtraInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	extra, err := h.reservationService.AddExtra(reservationId, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Reservation extra added successfully", "data": extra})
}

func (h *reservationHandler) DeleteExtra(c *gin.Context) {
	reservationId := c.Param("id")
	extraId := c.Param("extraId")
	if err := h.reservationService.DeleteExtra(reservationId, extraId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation extra deleted successfully"})
}

func (h *reservationHandler) GetGuests(c *gin.Context) {
	reservationId := c.Param("id")
	guests, err := h.reservationService.GetGuests(reservationId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": guests})
}

func (h *reservationHandler) AddGuest(c *gin.Context) {
	reservationId := c.Param("id")
	var req dto.ReservationGuestInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	var roomRowId *string
	if rId := c.Query("reservation_room_id"); rId != "" {
		roomRowId = &rId
	}

	g, err := h.reservationService.AddGuest(reservationId, &req, roomRowId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Guest added to reservation", "data": g})
}

func (h *reservationHandler) DeleteGuest(c *gin.Context) {
	guestRowId := c.Param("guestRowId")
	if err := h.reservationService.DeleteGuest(guestRowId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Guest removed from reservation"})
}

func (h *reservationHandler) GetPayments(c *gin.Context) {
	reservationId := c.Param("id")
	payments, err := h.reservationService.GetPayments(reservationId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": payments})
}

func (h *reservationHandler) AddPayment(c *gin.Context) {
	reservationId := c.Param("id")
	var req dto.CreateReservationPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	userId := c.GetString("user_id")
	p, err := h.reservationService.AddPayment(reservationId, &req, userId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Payment recorded successfully", "data": p})
}

func (h *reservationHandler) DeletePayment(c *gin.Context) {
	paymentId := c.Param("paymentId")
	if err := h.reservationService.DeletePayment(paymentId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Payment removed successfully"})
}

