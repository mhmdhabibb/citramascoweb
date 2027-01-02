package facility

import (
	"citramascoweb-backend/internal/modules/system/upload"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// saveFacilityIcon saves an uploaded icon file from the "icon", "file", or "image"
// multipart form field into ./uploads/facilities and returns its public URL.
// Returns "", nil when no file is uploaded.
func (h *FacilityHandler) saveFacilityIcon(c *gin.Context) (string, error) {
	form, err := c.MultipartForm()
	if err != nil || form == nil || form.File == nil {
		return "", nil
	}
	for _, key := range []string{"icon", "file", "image"} {
		files, ok := form.File[key]
		if !ok || len(files) == 0 {
			continue
		}
		hdr := files[0]
		safeBase := strings.ReplaceAll(filepath.Base(hdr.Filename), " ", "_")
		uniqueName := fmt.Sprintf("facility_%d_%s", time.Now().UnixNano(), safeBase)

		src, err := hdr.Open()
		if err != nil {
			return "", err
		}
		defer src.Close()

		data, err := io.ReadAll(src)
		if err != nil {
			return "", err
		}
		relPath := "facilities/" + uniqueName
		contentType := upload.DetectContentType(hdr.Header.Get("Content-Type"), uniqueName, data)
		if err := upload.Save(relPath, contentType, data); err != nil {
			return "", err
		}
		return uniqueName, nil
	}
	return "", nil
}

type FacilityHandler struct {
	service FacilityService
}

// NewFacilityHandler creates a new FacilityHandler backed by the provided FacilityService.
func NewFacilityHandler(service FacilityService) *FacilityHandler {
	return &FacilityHandler{service: service}
}

func formatFacilityURLs(c *gin.Context, f *Facility) *Facility {
	if f == nil {
		return nil
	}
	cp := *f
	cp.Icon = upload.ResolveFacilityIconURL(c, cp.Icon)
	return &cp
}

func formatFacilitiesURLs(c *gin.Context, list []Facility) []Facility {
	if list == nil {
		return nil
	}
	out := make([]Facility, len(list))
	for i, f := range list {
		f.Icon = upload.ResolveFacilityIconURL(c, f.Icon)
		out[i] = f
	}
	return out
}

func formatRoomTypeImageURLs(c *gin.Context, img *RoomTypeImage) *RoomTypeImage {
	if img == nil {
		return nil
	}
	cp := *img
	cp.ImageUrl = upload.ResolvePublicURL(c, "rooms", cp.ImageUrl)
	return &cp
}

func formatRoomTypeImagesURLs(c *gin.Context, list []RoomTypeImage) []RoomTypeImage {
	if list == nil {
		return nil
	}
	out := make([]RoomTypeImage, len(list))
	for i, img := range list {
		img.ImageUrl = upload.ResolvePublicURL(c, "rooms", img.ImageUrl)
		out[i] = img
	}
	return out
}

// GetAllFacilities handles GET requests to list all facilities, returning 200 or 500.
func (h *FacilityHandler) GetAllFacilities(c *gin.Context) {
	data, err := h.service.GetAllFacilities()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": formatFacilitiesURLs(c, data)})
}

// GetFacilityById handles GET requests for a single facility by path parameter "id",
// returning 200 with the facility or 404 if not found.
func (h *FacilityHandler) GetFacilityById(c *gin.Context) {
	id := c.Param("id")
	data, err := h.service.GetFacilityById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": formatFacilityURLs(c, data)})
}

// CreateFacility handles POST requests to create a facility from either a JSON
// CreateFacilityRequest or multipart/form-data (with optional icon file upload
// under "icon", "file", or "image"), returning 201 on success or 400 on error.
func (h *FacilityHandler) CreateFacility(c *gin.Context) {
	var req CreateFacilityRequest
	if strings.HasPrefix(c.ContentType(), "multipart/form-data") {
		req.Name = strings.TrimSpace(c.PostForm("name"))
		req.Icon = strings.TrimSpace(c.PostForm("icon"))
		iconURL, err := h.saveFacilityIcon(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		if iconURL != "" {
			req.Icon = iconURL
		}
	} else {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	}
	data, err := h.service.CreateFacility(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Facility created", "data": formatFacilityURLs(c, data)})
}

// UpdateFacility handles PUT/PATCH requests to update the facility identified by
// path parameter "id" using either JSON UpdateFacilityRequest or multipart/form-data
// (with optional icon file upload under "icon", "file", or "image"), returning 200 or 400.
func (h *FacilityHandler) UpdateFacility(c *gin.Context) {
	id := c.Param("id")
	var req UpdateFacilityRequest
	if strings.HasPrefix(c.ContentType(), "multipart/form-data") {
		req.Name = strings.TrimSpace(c.PostForm("name"))
		req.Icon = strings.TrimSpace(c.PostForm("icon"))
		iconURL, err := h.saveFacilityIcon(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		if iconURL != "" {
			req.Icon = iconURL
		}
	} else {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	}
	data, err := h.service.UpdateFacility(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Facility updated", "data": formatFacilityURLs(c, data)})
}

// DeleteFacility handles DELETE requests to remove the facility identified by
// path parameter "id", returning 200 on success or 400 on error.
func (h *FacilityHandler) DeleteFacility(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteFacility(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Facility deleted"})
}

// Room Type Facilities
// GetRoomFacilities handles GET requests to list facilities assigned to path parameter
// "roomTypeId", returning 200 on success or 500 on error.
func (h *FacilityHandler) GetRoomFacilities(c *gin.Context) {
	roomTypeId := c.Param("roomTypeId")
	data, err := h.service.GetFacilitiesByRoomType(roomTypeId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": formatFacilitiesURLs(c, data)})
}

// SyncRoomFacilities handles requests to replace facilities assigned to path parameter
// "roomTypeId" using a JSON AssignFacilitiesRequest, returning 200 or 400.
func (h *FacilityHandler) SyncRoomFacilities(c *gin.Context) {
	roomTypeId := c.Param("roomTypeId")
	var req AssignFacilitiesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := h.service.SyncRoomTypeFacilities(roomTypeId, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Facilities synced for room type"})
}

// Room Type Images
// GetRoomImages handles GET requests to list images for path parameter "roomTypeId",
// returning 200 on success or 500 on error.
func (h *FacilityHandler) GetRoomImages(c *gin.Context) {
	roomTypeId := c.Param("roomTypeId")
	data, err := h.service.GetImagesByRoomType(roomTypeId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": formatRoomTypeImagesURLs(c, data)})
}

// AddRoomImage handles POST requests to add an image to path parameter "roomTypeId"
// using a JSON CreateRoomTypeImageRequest, returning 201 on success or 400 on error.
func (h *FacilityHandler) AddRoomImage(c *gin.Context) {
	roomTypeId := c.Param("roomTypeId")
	var req CreateRoomTypeImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.CreateRoomTypeImage(roomTypeId, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Image added to room type", "data": formatRoomTypeImageURLs(c, data)})
}

// DeleteRoomImage handles DELETE requests to remove the room image identified by
// path parameter "imageId", returning 200 on success or 400 on error.
func (h *FacilityHandler) DeleteRoomImage(c *gin.Context) {
	imageId := c.Param("imageId")
	if err := h.service.DeleteRoomTypeImage(imageId); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room image deleted"})
}

// SetPrimaryRoomImage handles requests to mark path parameter "imageId" as the primary
// image for "roomTypeId", returning 200 on success or 400 on error.
func (h *FacilityHandler) SetPrimaryRoomImage(c *gin.Context) {
	roomTypeId := c.Param("roomTypeId")
	imageId := c.Param("imageId")
	if err := h.service.SetPrimaryImage(roomTypeId, imageId); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Primary image updated"})
}
