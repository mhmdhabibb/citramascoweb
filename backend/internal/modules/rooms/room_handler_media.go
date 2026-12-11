package rooms

import (
	"citramascoweb-backend/internal/dto"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func (h *roomHandler) uploadFileHeader(c *gin.Context, header *multipart.FileHeader) (string, error) {
	safeBase := strings.ReplaceAll(filepath.Base(header.Filename), " ", "_")
	uniqueFileName := fmt.Sprintf("room_%d_%s", time.Now().UnixNano(), safeBase)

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

		resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
		if err != nil {
			return "", err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("supabase storage error dengan status: %d", resp.StatusCode)
		}
		return fmt.Sprintf("%s/storage/v1/object/public/room-images/%s", h.supabaseURL, uniqueFileName), nil
	}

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
		return nil, nil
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

func (h *roomHandler) GetFacilities(c *gin.Context) {
	data, err := h.roomService.GetFacilities(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func (h *roomHandler) SyncFacilities(c *gin.Context) {
	var req dto.SyncRoomFacilitiesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.roomService.SyncFacilities(c.Param("id"), req.FacilityIds)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room facilities synced", "data": data})
}

func (h *roomHandler) GetPhotos(c *gin.Context) {
	data, err := h.roomService.GetPhotos(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func (h *roomHandler) AddPhotos(c *gin.Context) {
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
	data, err := h.roomService.AddPhotos(c.Param("id"), urls)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Room photos added", "data": data})
}

func (h *roomHandler) DeletePhoto(c *gin.Context) {
	if err := h.roomService.DeletePhoto(c.Param("id"), c.Param("photoId")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room photo deleted"})
}

func (h *roomHandler) SetPrimaryPhoto(c *gin.Context) {
	if err := h.roomService.SetPrimaryPhoto(c.Param("id"), c.Param("photoId")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Primary photo updated"})
}
