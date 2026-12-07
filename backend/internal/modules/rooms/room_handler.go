package rooms

import (
	"citramascoweb-backend/config"
	"citramascoweb-backend/internal/dto"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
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

func (h *roomHandler) uploadFileHeader(c *gin.Context, header *multipart.FileHeader) (string, error) {
	safeBase := filepath.Base(header.Filename)
	safeBase = strings.ReplaceAll(safeBase, " ", "_")
	uniqueFileName := fmt.Sprintf("room_%d_%s", time.Now().UnixNano(), safeBase)

	// Upload to Supabase Storage when configured
	if h.supabaseURL != "" && h.anonKey != "" {
		file, err := header.Open()
		if err != nil {
			return "", err
		}
		defer file.Close()

		uploadURL := fmt.Sprintf("%s/storage/v1/object/room-images/%s", h.supabaseURL, uniqueFileName)

		req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodPost, uploadURL, file)
		if err != nil {
			return "", err
		}

		req.Header.Set("Authorization", "Bearer "+h.anonKey)
		req.Header.Set("apiKey", h.anonKey)
		req.Header.Set("Content-Type", header.Header.Get("Content-Type"))

		client := &http.Client{Timeout: 30 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("supabase storage error dengan status: %d", resp.StatusCode)
		}

		return fmt.Sprintf("%s/storage/v1/object/public/room-images/%s", h.supabaseURL, uniqueFileName), nil
	}

	// Local disk fallback when SUPABASE_URL / SUPABASE_ANON_KEY are not configured
	uploadDir := filepath.Join("uploads", "rooms")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", err
	}
	dstPath := filepath.Join(uploadDir, uniqueFileName)

	src, err := header.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}

	scheme := "http"
	if c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	if c.Request.Host != "" {
		return fmt.Sprintf("%s://%s/uploads/rooms/%s", scheme, c.Request.Host, uniqueFileName), nil
	}
	return "/uploads/rooms/" + uniqueFileName, nil
}

func (h *roomHandler) uploadMultipartPhotos(c *gin.Context) ([]string, error) {
	form, err := c.MultipartForm()
	if err != nil || form == nil || form.File == nil {
		return nil, nil // Not multipart or no files attached (0/10 is valid)
	}

	var headers []*multipart.FileHeader
	for _, key := range []string{"photos", "images", "image"} {
		if files, ok := form.File[key]; ok {
			headers = append(headers, files...)
		}
	}
	if len(headers) == 0 {
		return nil, nil
	}
	if len(headers) > MaxRoomPhotos {
		return nil, fmt.Errorf("maximum %d room photos allowed", MaxRoomPhotos)
	}

	urls := make([]string, 0, len(headers))
	for _, hdr := range headers {
		u, err := h.uploadFileHeader(c, hdr)
		if err != nil {
			return nil, err
		}
		urls = append(urls, u)
	}
	return urls, nil
}

func normalizeFacilityIdsSlice(ids []string) []string {
	var out []string
	for _, item := range ids {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "[") {
			var parsed []string
			if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
				out = append(out, parsed...)
				continue
			}
		}
		if strings.Contains(trimmed, ",") {
			for _, part := range strings.Split(trimmed, ",") {
				if p := strings.TrimSpace(part); p != "" {
					out = append(out, p)
				}
			}
			continue
		}
		out = append(out, trimmed)
	}
	return out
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
	id := c.Param("id")
	room, err := h.roomService.GetById(id)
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
	id := c.Param("id")
	err := h.roomService.Delete(id)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room deleted successfully!"})
}

func (h *roomHandler) FilerByCategory(c *gin.Context) {
	id := c.Param("id")
	rooms, err := h.roomService.FilerByCategory(id)
	if err != nil {
		c.JSON(404, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room filtered by category successfully", "data": rooms})
}

func (h *roomHandler) FilterByType(c *gin.Context) {
	id := c.Param("id")
	rooms, err := h.roomService.FilterByType(id)
	if err != nil {
		c.JSON(404, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Room filtered by type successfully", "data": rooms})
}

func (h *roomHandler) Filter(c *gin.Context) {
	status := c.Query("status")
	availabilityStatus := c.Query("availability_status")
	checkinStr := c.Query("check_in_date")
	checkoutStr := c.Query("check_out_date")

	var checkinDate, checkoutDate time.Time
	var err error

	if checkinStr != "" {
		checkinDate, err = time.Parse("02-01-2006", checkinStr)
		if err != nil {
			checkinDate, err = time.Parse(time.RFC3339, checkinStr)
		}
	}
	if checkoutStr != "" {
		checkoutDate, err = time.Parse("02-01-2006", checkoutStr)
		if err != nil {
			checkoutDate, err = time.Parse(time.RFC3339, checkoutStr)
		}
	}

	rooms, err := h.roomService.Filter(status, availabilityStatus, checkinDate, checkoutDate)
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
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("Room operational status has been updated successfully to '%s'.", payload.Status),
	})
}

// ---------------------------------------------------------------------------
// Room Facilities & Photos Handlers
// ---------------------------------------------------------------------------

func (h *roomHandler) GetFacilities(c *gin.Context) {
	id := c.Param("id")
	data, err := h.roomService.GetFacilities(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func (h *roomHandler) SyncFacilities(c *gin.Context) {
	id := c.Param("id")
	var req dto.SyncRoomFacilitiesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.roomService.SyncFacilities(id, req.FacilityIds)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room facilities synced", "data": data})
}

func (h *roomHandler) GetPhotos(c *gin.Context) {
	id := c.Param("id")
	data, err := h.roomService.GetPhotos(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func (h *roomHandler) AddPhotos(c *gin.Context) {
	id := c.Param("id")
	urls, err := h.uploadMultipartPhotos(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if len(urls) == 0 {
		var req dto.AddRoomPhotoRequest
		if err := c.ShouldBindJSON(&req); err == nil && req.ImageUrl != "" {
			urls = append(urls, req.ImageUrl)
		}
	}
	if len(urls) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "No photos provided"})
		return
	}
	data, err := h.roomService.AddPhotos(id, urls)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Room photos added", "data": data})
}

func (h *roomHandler) DeletePhoto(c *gin.Context) {
	id := c.Param("id")
	photoId := c.Param("photoId")
	if err := h.roomService.DeletePhoto(id, photoId); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room photo deleted"})
}

func (h *roomHandler) SetPrimaryPhoto(c *gin.Context) {
	id := c.Param("id")
	photoId := c.Param("photoId")
	if err := h.roomService.SetPrimaryPhoto(id, photoId); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Primary photo updated"})
}
