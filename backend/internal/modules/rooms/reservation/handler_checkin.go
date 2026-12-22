package reservation

import (
	"citramascoweb-backend/internal/dto"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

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
