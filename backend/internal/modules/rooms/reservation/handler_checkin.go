package reservation

import (
	"citramascoweb-backend/internal/dto"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CheckAvailability handles HTTP requests to check room availability for a date range
// supplied via query parameters (CheckAvailabilityRequest). It returns 200 with availability results or 400 on error.
func (h *reservationHandler) CheckAvailability(c *gin.Context) {
	log.Printf("[DEBUG][RESERVATION-HANDLER] Processing availability check request")

	var req dto.CheckAvailabilityRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		log.Printf("[WARN][RESERVATION-HANDLER] Query binding failed: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid query parameters. Please provide valid check-in and check-out dates.",
		})
		return
	}

	log.Printf("[DEBUG][RESERVATION-HANDLER] Checking dates range: %s to %s (Room ID: '%s')", req.CheckInDate, req.CheckOutDate, req.RoomId)

	result, err := h.reservationService.CheckAvailability(&req)
	if err != nil {
		log.Printf("[ERROR][RESERVATION-HANDLER] Service failed to check room availability: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Room availability has been checked successfully.",
		"data":    result,
	})
}

// CalculateQuote handles HTTP requests to calculate a reservation pricing quote from a JSON CalculateQuoteRequest body.
// It returns 200 with the computed quote breakdown or 400 on binding/service error.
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

// GetAvailableUnits handles HTTP requests to list available and all physical room units with status
// for the given date range query parameters and optional "exclude_reservation_id". It returns 200 with unit counts and lists or 400 on error.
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

// CheckIn handles HTTP requests to check in a reservation identified by the "id" path parameter.
// When a JSON CheckInRequest body is present (ContentLength > 0), it delegates to CheckInWithForm; otherwise it performs a basic CheckIn.
// It returns 200 on success or 400 on binding/service error.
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
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error(), "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Check-in successful, room status changed to Occupied"})
}

// CheckOut handles HTTP requests to check out a reservation identified by the "id" path parameter.
// If a JSON CheckOutRequest body is provided, it passes those details to CheckOutWithDetails.
// It returns 200 on success or 400 on binding/service error.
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
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error(), "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Check-out successful, room status changed to Dirty"})
}

// GetCheckInForm handles HTTP requests to retrieve the guest check-in registration form data
// for the reservation identified by the "id" path parameter. It returns 200 with the form or 404 if not found.
func (h *reservationHandler) GetCheckInForm(c *gin.Context) {
	id := c.Param("id")
	form, err := h.reservationService.GetCheckInForm(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": form})
}

// DownloadCheckInDocx handles HTTP requests to generate and download the guest check-in registration form
// as a .docx file for the reservation identified by the "id" path parameter. It returns 200 with attachment headers or 404 on error.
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

// GetFormOptions handles HTTP requests to fetch dropdown/catalog options for the reservation form,
// optionally filtered by "check_in_date" and "check_out_date" query parameters.
// It returns 200 with form options or 500 on service error.
func (h *reservationHandler) GetFormOptions(c *gin.Context) {
	checkInDate := c.Query("check_in_date")
	checkOutDate := c.Query("check_out_date")
	opts, err := h.reservationService.GetFormOptions(checkInDate, checkOutDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": opts})
}

// ValidateOffer handles HTTP requests to validate a promo/offer code supplied via either a JSON body
// or query parameters ("code", "room_id", "room_rate_id", "check_in_date", "check_out_date", "room_total").
// It returns 200 with the validation response or 400 on binding/service error.
func (h *reservationHandler) ValidateOffer(c *gin.Context) {
	var req dto.ValidateOfferRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	} else {
		req.Code = c.Query("code")
		req.RoomId = c.Query("room_id")
		if rateId := c.Query("room_rate_id"); rateId != "" {
			req.RoomRateId = &rateId
		}
		req.CheckInDate = c.Query("check_in_date")
		req.CheckOutDate = c.Query("check_out_date")
		if rt, err := strconv.ParseFloat(c.Query("room_total"), 64); err == nil {
			req.RoomTotal = rt
		}
	}

	resp, err := h.reservationService.ValidateOfferCode(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": resp})
}
