package reservation

import (
	"citramascoweb-backend/internal/dto"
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
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservations retrieved successfully", "data": reservations})
}

func (h *reservationHandler) GetById(c *gin.Context) {
	id := c.Param("id")
	reservation, err := h.reservationService.GetById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Detail of reservation ", "data": reservation})
}

func (h *reservationHandler) GetCurrentByRoomUnit(c *gin.Context) {
	roomUnitId := c.Param("roomUnitId")
	if roomUnitId == "" {
		roomUnitId = c.Query("room_unit_id")
	}
	roomNumber := c.Query("room_number")

	var (
		reservation *Reservation
		err         error
	)
	if roomNumber != "" {
		reservation, err = h.reservationService.GetCurrentByRoomNumber(roomNumber)
	} else {
		reservation, err = h.reservationService.GetCurrentByRoomUnitId(roomUnitId)
	}
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "No active checked-in guest found for this room unit"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Current reservation retrieved successfully", "data": reservation})
}

func (h *reservationHandler) Store(c *gin.Context) {
	var req dto.CreateReservationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	userId := c.GetString("user_id")
	created, err := h.reservationService.Store(&req, userId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation created successfully!", "data": created})
}

func (h *reservationHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateReservationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	updated, err := h.reservationService.Update(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation updated successfully!", "data": updated})
}

func (h *reservationHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.reservationService.Delete(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation deleted successfully!"})
}

func (h *reservationHandler) ApproveReservation(c *gin.Context) {
	id := c.Param("id")
	if err := h.reservationService.ApproveReservation(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation approved successfully!"})
}

func (h *reservationHandler) CancelReservation(c *gin.Context) {
	id := c.Param("id")
	if err := h.reservationService.CancelReservation(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation cancelled successfully!"})
}

func (h *reservationHandler) RejectReservation(c *gin.Context) {
	id := c.Param("id")
	if err := h.reservationService.RejectReservation(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation rejected successfully!"})
}
