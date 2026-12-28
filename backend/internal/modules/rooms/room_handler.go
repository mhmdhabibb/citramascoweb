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

// NewRoomHandler creates a roomHandler configured with roomService and optional
// Supabase storage credentials loaded from application configuration.
func NewRoomHandler(roomService *roomService) *roomHandler {
	return &roomHandler{
		roomService: roomService,
		supabaseURL: strings.TrimRight(strings.TrimSpace(config.Config("SUPABASE_URL")), "/"),
		anonKey:     strings.TrimSpace(config.Config("SUPABASE_ANON_KEY")),
	}
}

// GetWindowTypes returns the static list of supported room window type labels.
func (h *roomHandler) GetWindowTypes(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    []string{"Window Room", "Non-Window Room", "Balcony Room", "Corner Window"},
	})
}

// GetAll handles GET requests to retrieve all rooms.
// Returns HTTP 200 with the room list, or HTTP 400 on service error.
func (h *roomHandler) GetAll(c *gin.Context) {
	rooms, err := h.roomService.GetAll()
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Rooms retrieved successfully", "data": formatRoomsMediaURLs(c, rooms)})
}

// GetById handles GET requests to fetch a single room by its ":id" path parameter.
// Returns HTTP 200 with the room, or HTTP 404 if not found.
func (h *roomHandler) GetById(c *gin.Context) {
	room, err := h.roomService.GetById(c.Param("id"))
	if err != nil {
		c.JSON(404, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room retrieved successfully", "data": formatRoomMediaURLs(c, room)})
}

// Store handles POST requests to create a new room, accepting form/JSON fields
// and optional multipart photo uploads. Normalizes facility IDs and prepends
// uploaded photo URLs before delegating to roomService.Store.
func (h *roomHandler) Store(c *gin.Context) {
	var req dto.CreateRoomRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}

	req.FacilityIds = normalizeFacilityIdsSlice(req.FacilityIds)
	req.ImageBedTypeIds = extractPhotoBedTypeIds(c, req.ImageBedTypeIds, req.PhotoBedTypeIds)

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
	c.JSON(200, gin.H{"success": true, "message": "Room created successfully!", "data": formatRoomMediaURLs(c, created)})
}

// Update handles PUT/PATCH requests to update an existing room identified by ":id".
// Accepts form/JSON fields and optional multipart photo uploads, returning HTTP 200
// with the updated room or HTTP 400 on validation/service error.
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
	req.ImageBedTypeIds = extractPhotoBedTypeIds(c, req.ImageBedTypeIds, req.PhotoBedTypeIds)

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
	c.JSON(200, gin.H{"success": true, "message": "Room updated successfully!", "data": formatRoomMediaURLs(c, updated)})
}

// Delete handles DELETE requests to remove a room by its ":id" path parameter.
// Returns HTTP 200 on success or HTTP 400 if deletion fails.
func (h *roomHandler) Delete(c *gin.Context) {
	if err := h.roomService.Delete(c.Param("id")); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room deleted successfully!"})
}

// FilerByCategory handles GET requests to list rooms belonging to the category
// specified by the ":id" path parameter. Returns HTTP 404 on error.
func (h *roomHandler) FilerByCategory(c *gin.Context) {
	rooms, err := h.roomService.FilerByCategory(c.Param("id"))
	if err != nil {
		c.JSON(404, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room filtered by category successfully", "data": formatRoomsMediaURLs(c, rooms)})
}

// FilterByType handles GET requests to list rooms belonging to the type
// specified by the ":id" path parameter. Returns HTTP 404 on error.
func (h *roomHandler) FilterByType(c *gin.Context) {
	rooms, err := h.roomService.FilterByType(c.Param("id"))
	if err != nil {
		c.JSON(404, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room filtered by type successfully", "data": formatRoomsMediaURLs(c, rooms)})
}

// parseFilterDate parses a date query string formatted as DD-MM-YYYY or RFC3339.
// Returns the zero time.Time if raw is empty or cannot be parsed.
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

// Filter handles GET requests to filter rooms by status, availability_status,
// check_in_date, and check_out_date query parameters.
func (h *roomHandler) Filter(c *gin.Context) {
	checkinDate := parseFilterDate(c.Query("check_in_date"))
	checkoutDate := parseFilterDate(c.Query("check_out_date"))

	rooms, err := h.roomService.Filter(c.Query("status"), c.Query("availability_status"), checkinDate, checkoutDate)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Failed to Filter Rooms", "error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Rooms filtered successfully", "data": formatRoomsMediaURLs(c, rooms)})
}

type UpdateRoomStatusPayload struct {
	Status string `json:"status" binding:"required"`
}

// UpdateStatus handles PATCH requests to update the operational status of the
// room identified by ":id" using the JSON UpdateRoomStatusPayload body.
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

// SyncNamesFromCategory handles PATCH requests to bulk-update all room names
// and slugs to match their selected category's name.
func (h *roomHandler) SyncNamesFromCategory(c *gin.Context) {
	updatedCount, updatedRooms, err := h.roomService.SyncNamesFromCategory()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("%d room(s) renamed to match their category name", updatedCount),
		"data": gin.H{
			"updated_count": updatedCount,
			"rooms":         formatRoomsMediaURLs(c, updatedRooms),
		},
	})
}
