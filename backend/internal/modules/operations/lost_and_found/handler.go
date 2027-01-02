package lost_and_found

import (
	"citramascoweb-backend/internal/modules/system/upload"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const uploadFolder = "lost-and-found"

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func callerIdentity(c *gin.Context) (userId, name string) {
	userId = c.GetString("user_id")
	name = strings.TrimSpace(c.GetString("name"))
	if name == "" {
		name = strings.TrimSpace(c.GetString("username"))
	}
	if name == "" {
		name = strings.TrimSpace(c.GetString("email"))
	}
	if name == "" {
		name = userId
	}
	return userId, name
}

func formatPhotoURL(c *gin.Context, report *LostAndFoundReport) {
	if report == nil || strings.TrimSpace(report.PhotoURL) == "" {
		return
	}
	report.PhotoURL = upload.ResolvePublicURL(c, uploadFolder, report.PhotoURL)
}

func saveUploadedPhoto(c *gin.Context) (string, error) {
	file, hdr, err := c.Request.FormFile("photo")
	if err != nil {
		if err == http.ErrMissingFile {
			return "", nil
		}
		return "", err
	}
	defer file.Close()

	if hdr.Size > MaxPhotoSizeBytes {
		return "", fmt.Errorf("photo size must be 2 MB or smaller")
	}
	data, err := io.ReadAll(io.LimitReader(file, MaxPhotoSizeBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > MaxPhotoSizeBytes {
		return "", fmt.Errorf("photo size must be 2 MB or smaller")
	}
	ct := upload.DetectContentType(hdr.Header.Get("Content-Type"), hdr.Filename, data)
	if !strings.HasPrefix(strings.ToLower(ct), "image/") {
		return "", fmt.Errorf("invalid file type '%s': only images are allowed", ct)
	}

	ext := strings.ToLower(filepath.Ext(hdr.Filename))
	if ext == "" {
		ext = ".jpg"
	}
	filename := fmt.Sprintf("lf_%d%s", time.Now().UnixNano(), ext)
	relPath := uploadFolder + "/" + filename
	if err := upload.Save(relPath, ct, data); err != nil {
		return "", err
	}
	return filename, nil
}

func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	limit, _ := strconv.Atoi(c.Query("limit"))
	resp, err := h.service.List(ReportFilter{
		Status:     c.Query("status"),
		Search:     c.Query("search"),
		RoomNumber: c.Query("room_number"),
		Date:       c.Query("date"),
		Page:       page,
		Limit:      limit,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	for i := range resp.Items {
		formatPhotoURL(c, &resp.Items[i])
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": resp})
}

func (h *Handler) GetSummary(c *gin.Context) {
	sum, err := h.service.GetSummary()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": sum})
}

func (h *Handler) SearchOwners(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	owners, err := h.service.SearchOwners(c.Query("search"), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": owners})
}

func (h *Handler) GetById(c *gin.Context) {
	report, err := h.service.GetById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	formatPhotoURL(c, report)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": report})
}

// Create accepts either application/json or multipart/form-data (with optional "photo" file <= 2 MB).
func (h *Handler) Create(c *gin.Context) {
	var req CreateReportRequest
	ct := strings.ToLower(c.ContentType())
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := c.ShouldBind(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		uploaded, err := saveUploadedPhoto(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		if uploaded != "" {
			req.PhotoURL = uploaded
		}
	} else {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	}

	userId, name := callerIdentity(c)
	report, err := h.service.Create(userId, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	formatPhotoURL(c, report)
	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Lost & found report saved successfully",
		"data":    report,
	})
}

// Update accepts either application/json or multipart/form-data (with optional "photo" file <= 2 MB).
func (h *Handler) Update(c *gin.Context) {
	var req UpdateReportRequest
	ct := strings.ToLower(c.ContentType())
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := c.ShouldBind(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		uploaded, err := saveUploadedPhoto(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		if uploaded != "" {
			req.PhotoURL = &uploaded
		}
	} else {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	}

	report, err := h.service.Update(c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	formatPhotoURL(c, report)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Lost & found report updated successfully",
		"data":    report,
	})
}

// ReturnItem handles "DISPOSISI BARANG DITERIMAKAN" (Image #2).
func (h *Handler) ReturnItem(c *gin.Context) {
	var req ReturnItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	userId, name := callerIdentity(c)
	report, err := h.service.ReturnItem(c.Param("id"), userId, name, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	formatPhotoURL(c, report)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Item marked as returned to owner",
		"data":    report,
	})
}

func (h *Handler) LogEmail(c *gin.Context) {
	var req LogEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	report, err := h.service.LogEmail(c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	formatPhotoURL(c, report)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Guest email notification logged",
		"data":    report,
	})
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Lost & found report deleted"})
}
