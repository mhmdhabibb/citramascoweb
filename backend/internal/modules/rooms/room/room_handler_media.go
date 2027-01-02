package rooms

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/system/upload"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// uploadFileHeader uploads a single multipart photo to Supabase Storage when
// configured, or falls back to saving it under ./uploads/rooms locally.
// Returns the public URL of the stored image or an error.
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

	src, err := header.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	data, err := io.ReadAll(src)
	if err != nil {
		return "", err
	}
	relPath := "rooms/" + uniqueFileName
	contentType := upload.DetectContentType(header.Header.Get("Content-Type"), uniqueFileName, data)
	if err := upload.Save(relPath, contentType, data); err != nil {
		return "", err
	}
	return uniqueFileName, nil
}

// uploadMultipartPhotos collects files from the "photos", "images", and "image"
// multipart form fields, skips any "image" entry duplicating a file already sent
// in "photos"/"images" (matching filename and size), enforces MaxRoomPhotos, and
// uploads each file. Returns nil, nil when no multipart form or files are present.
func (h *roomHandler) uploadMultipartPhotos(c *gin.Context) ([]string, error) {
	form, err := c.MultipartForm()
	if err != nil || form == nil || form.File == nil {
		return nil, nil
	}

	var headers []*multipart.FileHeader
	for _, key := range []string{"photos", "images"} {
		if files, ok := form.File[key]; ok {
			headers = append(headers, files...)
		}
	}
	if imgFiles, ok := form.File["image"]; ok {
		for _, imgHdr := range imgFiles {
			duplicate := false
			for _, existing := range headers {
				if existing.Filename == imgHdr.Filename && existing.Size == imgHdr.Size {
					duplicate = true
					break
				}
			}
			if !duplicate {
				headers = append(headers, imgHdr)
			}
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

// extractPhotoBedTypeIds resolves per-photo bed_type_id values from bound slices
// or bracketed multipart form fields while preserving positional alignment.
func extractPhotoBedTypeIds(c *gin.Context, imageBedTypeIds, photoBedTypeIds []string) []string {
	raw := imageBedTypeIds
	if len(raw) == 0 {
		raw = photoBedTypeIds
	}
	if len(raw) == 0 {
		if form, err := c.MultipartForm(); err == nil && form != nil && form.Value != nil {
			for _, key := range []string{"image_bed_type_ids", "image_bed_type_ids[]", "photo_bed_type_ids", "photo_bed_type_ids[]"} {
				if vals, ok := form.Value[key]; ok && len(vals) > 0 {
					raw = vals
					break
				}
			}
		}
	}
	if len(raw) == 0 {
		return nil
	}
	if len(raw) == 1 {
		trimmed := strings.TrimSpace(raw[0])
		if strings.HasPrefix(trimmed, "[") {
			var parsed []string
			if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
				for i := range parsed {
					parsed[i] = strings.TrimSpace(parsed[i])
				}
				return parsed
			}
		}
	}
	out := make([]string, len(raw))
	for i, v := range raw {
		out[i] = strings.TrimSpace(v)
	}
	return out
}

// normalizeFacilityIdsSlice flattens raw facility ID entries that may be
// individual strings, JSON-encoded string arrays, or comma-separated lists.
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

// formatRoomMediaURLs returns a shallow copy of r with bare filenames resolved
// to full public URLs without mutating stored database structs.
func formatRoomMediaURLs(c *gin.Context, r *Room) *Room {
	if r == nil {
		return nil
	}
	cp := *r
	cp.Image = upload.ResolvePublicURL(c, "rooms", cp.Image)
	if len(cp.Photos) > 0 {
		cp.Photos = formatPhotoMediaURLs(c, cp.Photos)
	}
	if len(cp.Facilities) > 0 {
		cp.Facilities = formatRoomFacilityURLs(c, cp.Facilities)
	}
	return &cp
}

func formatRoomsMediaURLs(c *gin.Context, list []Room) []Room {
	if list == nil {
		return nil
	}
	out := make([]Room, len(list))
	for i := range list {
		out[i] = *formatRoomMediaURLs(c, &list[i])
	}
	return out
}

func formatPhotoMediaURLs(c *gin.Context, list []RoomPhoto) []RoomPhoto {
	if list == nil {
		return nil
	}
	out := make([]RoomPhoto, len(list))
	for i, p := range list {
		p.ImageUrl = upload.ResolvePublicURL(c, "rooms", p.ImageUrl)
		out[i] = p
	}
	return out
}

func formatRoomFacilityURLs(c *gin.Context, list []RoomFacility) []RoomFacility {
	if list == nil {
		return nil
	}
	out := make([]RoomFacility, len(list))
	for i, rf := range list {
		if rf.Facility != nil {
			facCopy := *rf.Facility
			facCopy.Icon = upload.ResolveFacilityIconURL(c, facCopy.Icon)
			rf.Facility = &facCopy
		}
		out[i] = rf
	}
	return out
}

// GetFacilities handles GET requests to list facilities attached to the room
// identified by ":id". Returns HTTP 500 on service error.
func (h *roomHandler) GetFacilities(c *gin.Context) {
	data, err := h.roomService.GetFacilities(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": formatRoomFacilityURLs(c, data)})
}

// SyncFacilities handles PUT requests to replace the facilities assigned to
// the room identified by ":id" using dto.SyncRoomFacilitiesRequest.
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
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room facilities synced", "data": formatRoomFacilityURLs(c, data)})
}

// GetPhotos handles GET requests to list photos associated with the room
// identified by ":id". Returns HTTP 500 on service error.
func (h *roomHandler) GetPhotos(c *gin.Context) {
	data, err := h.roomService.GetPhotos(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": formatPhotoMediaURLs(c, data)})
}

// AddPhotos handles POST requests to attach photos to the room identified by ":id"
// from multipart uploads or a JSON dto.AddRoomPhotoRequest body. Requires bed_type_id
// to be selected before uploading images.
// Returns HTTP 201 on success or HTTP 400 if bed_type_id/photos are missing or upload fails.
func (h *roomHandler) AddPhotos(c *gin.Context) {
	bedTypeId := strings.TrimSpace(c.Query("bed_type_id"))
	var urls []string

	if strings.HasPrefix(c.ContentType(), "multipart/form-data") {
		if v := strings.TrimSpace(c.PostForm("bed_type_id")); v != "" {
			bedTypeId = v
		}
		if bedTypeId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "bed_type_id is required before uploading room images"})
			return
		}
		var err error
		urls, err = h.uploadMultipartPhotos(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	} else {
		var req dto.AddRoomPhotoRequest
		if err := c.ShouldBindJSON(&req); err == nil {
			if v := strings.TrimSpace(req.BedTypeId); v != "" {
				bedTypeId = v
			}
			if req.ImageUrl != "" {
				urls = append(urls, req.ImageUrl)
			}
		}
		if bedTypeId == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "bed_type_id is required before uploading room images"})
			return
		}
	}
	if len(urls) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "No photos provided"})
		return
	}
	data, err := h.roomService.AddPhotosWithBedType(c.Param("id"), urls, bedTypeId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Room photos added", "data": formatPhotoMediaURLs(c, data)})
}

// DeletePhoto handles DELETE requests to remove photo ":photoId" from room ":id".
func (h *roomHandler) DeletePhoto(c *gin.Context) {
	if err := h.roomService.DeletePhoto(c.Param("id"), c.Param("photoId")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room photo deleted"})
}

// SetPrimaryPhoto handles PATCH/PUT requests to mark photo ":photoId" as the
// primary image for room ":id".
func (h *roomHandler) SetPrimaryPhoto(c *gin.Context) {
	if err := h.roomService.SetPrimaryPhoto(c.Param("id"), c.Param("photoId")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Primary photo updated"})
}
