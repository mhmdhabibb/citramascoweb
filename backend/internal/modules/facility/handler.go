package facility

import (
	"fmt"
	"io"
	"net/http"
	"os"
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

		uploadDir := filepath.Join("uploads", "facilities")
		if err := os.MkdirAll(uploadDir, 0755); err != nil {
			return "", err
		}
		dstPath := filepath.Join(uploadDir, uniqueName)

		src, err := hdr.Open()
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
			return fmt.Sprintf("%s://%s/uploads/facilities/%s", scheme, c.Request.Host, uniqueName), nil
		}
		return "/uploads/facilities/" + uniqueName, nil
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

// GetAllFacilities handles GET requests to list all facilities, returning 200 or 500.
func (h *FacilityHandler) GetAllFacilities(c *gin.Context) {
	data, err := h.service.GetAllFacilities()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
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
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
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
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Facility created", "data": data})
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
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Facility updated", "data": data})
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
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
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
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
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
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Image added to room type", "data": data})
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
