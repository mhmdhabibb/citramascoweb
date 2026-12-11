package rooms

import (
	"citramascoweb-backend/config"
	"citramascoweb-backend/internal/dto"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type roomHandler struct {
	roomService *roomService
	supabaseURL string
	anonKey     string
}

func NewRoomHandler(roomService *roomService) *roomHandler {
	return &roomHandler{
		roomService: roomService,
		supabaseURL: strings.TrimRight(strings.TrimSpace(config.Config("SUPABASE_URL")), "/"),
		anonKey:     strings.TrimSpace(config.Config("SUPABASE_ANON_KEY")),
	}
}

func (h *roomHandler) GetWindowTypes(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    []string{"Window Room", "Non-Window Room", "Balcony Room", "Corner Window"},
	})
}

func (h *roomHandler) GetAll(c *gin.Context) {
	rooms, err := h.roomService.GetAll()
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Rooms retrieved successfully", "data": rooms})
}

func (h *roomHandler) GetById(c *gin.Context) {
	room, err := h.roomService.GetById(c.Param("id"))
	if err != nil {
		c.JSON(404, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room retrieved successfully", "data": room})
}

func (h *roomHandler) Store(c *gin.Context) {
	var req dto.CreateRoomRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}

	req.FacilityIds = normalizeFacilityIdsSlice(req.FacilityIds)

	uploadedUrls, err := h.uploadMultipartPhotos(c)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Failed to upload image: " + err.Error()})
		return
	}
	if len(uploadedUrls) > 0 {
		req.Image = uploadedUrls[0]
		req.PhotoUrls = append(uploadedUrls, req.PhotoUrls...)
	}

	created, err := h.roomService.Store(&req)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room created successfully!", "data": created})
}

func (h *roomHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateRoomRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}

	if req.FacilityIds != nil {
		req.FacilityIds = normalizeFacilityIdsSlice(req.FacilityIds)
	}

	uploadedUrls, err := h.uploadMultipartPhotos(c)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Failed to upload image: " + err.Error()})
		return
	}
	if len(uploadedUrls) > 0 {
		req.Image = uploadedUrls[0]
		req.PhotoUrls = append(uploadedUrls, req.PhotoUrls...)
	}

	updated, err := h.roomService.Update(id, &req)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room updated successfully!", "data": updated})
}

func (h *roomHandler) Delete(c *gin.Context) {
	if err := h.roomService.Delete(c.Param("id")); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room deleted successfully!"})
}

func (h *roomHandler) FilerByCategory(c *gin.Context) {
	rooms, err := h.roomService.FilerByCategory(c.Param("id"))
	if err != nil {
		c.JSON(404, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room filtered by category successfully", "data": rooms})
}

func (h *roomHandler) FilterByType(c *gin.Context) {
	rooms, err := h.roomService.FilterByType(c.Param("id"))
	if err != nil {
		c.JSON(404, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room filtered by type successfully", "data": rooms})
}

func parseFilterDate(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	if t, err := time.Parse("02-01-2006", raw); err == nil {
		return t
	}
	t, _ := time.Parse(time.RFC3339, raw)
	return t
}

func (h *roomHandler) Filter(c *gin.Context) {
	checkinDate := parseFilterDate(c.Query("check_in_date"))
	checkoutDate := parseFilterDate(c.Query("check_out_date"))

	rooms, err := h.roomService.Filter(c.Query("status"), c.Query("availability_status"), checkinDate, checkoutDate)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Failed to Filter Rooms", "error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Rooms filtered successfully", "data": rooms})
}

type UpdateRoomStatusPayload struct {
	Status string `json:"status" binding:"required"`
}

func (h *roomHandler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	log.Printf("[DEBUG][ROOM-HANDLER] Incoming request HTTP PATCH /room/status/%s", id)

	var payload UpdateRoomStatusPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid request payload. The 'status' field is required.",
		})
		return
	}

	if err := h.roomService.UpdateStatus(id, payload.Status); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("Room operational status has been updated successfully to '%s'.", payload.Status),
	})
}
