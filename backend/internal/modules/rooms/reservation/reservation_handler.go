package reservation

import (
	"citramascoweb-backend/internal/dto"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type reservationHandler struct {
	reservationService *reservationService
}

// NewReservationHandler constructs a reservationHandler backed by reservationService.
func NewReservationHandler(reservationService *reservationService) *reservationHandler {
	return &reservationHandler{reservationService: reservationService}
}

// GetAll handles HTTP requests to retrieve all reservations, optionally filtered
// by the "member_id" query parameter.
// It returns 200 with the list of reservations, or 400 if the service fails.
func (h *reservationHandler) GetAll(c *gin.Context) {
	if memberId := strings.TrimSpace(c.Query("member_id")); memberId != "" {
		reservations, err := h.reservationService.GetByMemberId(memberId)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservations filtered by member retrieved successfully", "data": reservations})
		return
	}
	reservations, err := h.reservationService.GetAll()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservations retrieved successfully", "data": reservations})
}

// GetByMemberId handles GET /api/reservations/member/:memberId.
func (h *reservationHandler) GetByMemberId(c *gin.Context) {
	memberId := strings.TrimSpace(c.Param("memberId"))
	if memberId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "member_id is required"})
		return
	}
	reservations, err := h.reservationService.GetByMemberId(memberId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservations filtered by member retrieved successfully", "data": reservations})
}

// GetById handles HTTP requests to retrieve a single reservation by its "id" path parameter.
// It returns 200 with the reservation details, or 404 if not found.
func (h *reservationHandler) GetById(c *gin.Context) {
	id := c.Param("id")
	reservation, err := h.reservationService.GetById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Detail of reservation ", "data": reservation})
}

// GetCurrentByRoomUnit handles HTTP requests to find the currently checked-in reservation
// for a room unit, resolving by "room_number" query parameter or "roomUnitId" path/query parameter.
// It returns 200 with the active reservation, or 404 if none is found.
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

// Store handles HTTP requests to create a new reservation from a JSON CreateReservationRequest body.
// It passes the authenticated "user_id" context value to the service and returns 200 with the created reservation or 400 on error.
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

// Update handles HTTP requests to update an existing reservation identified by the "id" path parameter
// using a JSON UpdateReservationRequest body. It returns 200 with the updated reservation or 400 on error.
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

// Delete handles HTTP requests to delete a reservation by its "id" path parameter.
// It returns 200 on success or 400 if deletion fails.
func (h *reservationHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.reservationService.Delete(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation deleted successfully!"})
}

// ApproveReservation handles HTTP requests to approve the reservation identified by the "id" path parameter.
// It returns 200 on success or 400 if approval fails.
func (h *reservationHandler) ApproveReservation(c *gin.Context) {
	id := c.Param("id")
	if err := h.reservationService.ApproveReservation(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation approved successfully!"})
}

// CancelReservation handles HTTP requests to cancel the reservation identified by the "id" path parameter.
// It returns 200 on success or 400 if cancellation fails.
func (h *reservationHandler) CancelReservation(c *gin.Context) {
	id := c.Param("id")
	if err := h.reservationService.CancelReservation(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation cancelled successfully!"})
}

// RejectReservation handles HTTP requests to reject the reservation identified by the "id" path parameter.
// It returns 200 on success or 400 if rejection fails.
func (h *reservationHandler) RejectReservation(c *gin.Context) {
	id := c.Param("id")
	if err := h.reservationService.RejectReservation(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Reservation rejected successfully!"})
}
