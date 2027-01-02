package product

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

const (
	uploadFolder      = "products"
	maxImageSizeBytes = 2 * 1024 * 1024 // 2 MB
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func formatProductImage(c *gin.Context, p *Product) {
	if p == nil || strings.TrimSpace(p.Image) == "" {
		return
	}
	p.Image = upload.ResolvePublicURL(c, uploadFolder, p.Image)
}

func saveUploadedImage(c *gin.Context) (string, error) {
	file, hdr, err := c.Request.FormFile("image")
	if err != nil {
		if err == http.ErrMissingFile {
			return "", nil
		}
		return "", err
	}
	defer file.Close()

	if hdr.Size > maxImageSizeBytes {
		return "", fmt.Errorf("image size must be 2 MB or smaller")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxImageSizeBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxImageSizeBytes {
		return "", fmt.Errorf("image size must be 2 MB or smaller")
	}
	ct := upload.DetectContentType(hdr.Header.Get("Content-Type"), hdr.Filename, data)
	if !strings.HasPrefix(strings.ToLower(ct), "image/") {
		return "", fmt.Errorf("invalid file type '%s': only images are allowed", ct)
	}
	ext := strings.ToLower(filepath.Ext(hdr.Filename))
	if ext == "" {
		ext = ".jpg"
	}
	filename := fmt.Sprintf("prd_%d%s", time.Now().UnixNano(), ext)
	if err := upload.Save(uploadFolder+"/"+filename, ct, data); err != nil {
		return "", err
	}
	return filename, nil
}

// --- Product Categories ---

func (h *Handler) ListCategories(c *gin.Context) {
	activeOnly := strings.EqualFold(c.Query("active_only"), "true")
	list, err := h.service.ListCategories(CategoryFilter{
		Search:     c.Query("search"),
		ActiveOnly: activeOnly,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *Handler) GetCategoryById(c *gin.Context) {
	cat, err := h.service.GetCategoryById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": cat})
}

func (h *Handler) CreateCategory(c *gin.Context) {
	var req CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	cat, err := h.service.CreateCategory(&req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "already used") {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Product category created", "data": cat})
}

func (h *Handler) UpdateCategory(c *gin.Context) {
	var req UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	cat, err := h.service.UpdateCategory(c.Param("id"), &req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "already used") {
			status = http.StatusConflict
		} else if strings.Contains(strings.ToLower(err.Error()), "not found") {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Product category updated", "data": cat})
}

func (h *Handler) DeleteCategory(c *gin.Context) {
	if err := h.service.DeleteCategory(c.Param("id")); err != nil {
		status := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			status = http.StatusNotFound
		} else if strings.Contains(strings.ToLower(err.Error()), "still used") {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Product category deleted"})
}

// --- Product Units (Satuan) ---

func (h *Handler) ListUnits(c *gin.Context) {
	activeOnly := strings.EqualFold(c.Query("active_only"), "true")
	list, err := h.service.ListUnits(UnitFilter{
		Search:     c.Query("search"),
		ActiveOnly: activeOnly,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *Handler) GetUnitById(c *gin.Context) {
	u, err := h.service.GetUnitById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": u})
}

func (h *Handler) CreateUnit(c *gin.Context) {
	var req CreateUnitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	u, err := h.service.CreateUnit(&req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "already used") {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Product unit created", "data": u})
}

func (h *Handler) UpdateUnit(c *gin.Context) {
	var req UpdateUnitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	u, err := h.service.UpdateUnit(c.Param("id"), &req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "already used") {
			status = http.StatusConflict
		} else if strings.Contains(strings.ToLower(err.Error()), "not found") {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Product unit updated", "data": u})
}

func (h *Handler) DeleteUnit(c *gin.Context) {
	if err := h.service.DeleteUnit(c.Param("id")); err != nil {
		status := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			status = http.StatusNotFound
		} else if strings.Contains(strings.ToLower(err.Error()), "still used") {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Product unit deleted"})
}

// --- Products ---

func (h *Handler) ListProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	limit, _ := strconv.Atoi(c.Query("limit"))
	activeOnly := strings.EqualFold(c.Query("active_only"), "true")
	resp, err := h.service.ListProducts(ProductFilter{
		CategoryId:      c.Query("category_id"),
		CategoryInitial: c.Query("category_initial"),
		Search:          c.Query("search"),
		ActiveOnly:      activeOnly,
		Page:            page,
		Limit:           limit,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	for i := range resp.Items {
		formatProductImage(c, &resp.Items[i])
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": resp})
}

func (h *Handler) GetProductById(c *gin.Context) {
	prod, err := h.service.GetProductById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	formatProductImage(c, prod)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": prod})
}

func (h *Handler) CreateProduct(c *gin.Context) {
	var req CreateProductRequest
	if strings.HasPrefix(strings.ToLower(c.ContentType()), "multipart/form-data") {
		if err := c.ShouldBind(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		uploaded, err := saveUploadedImage(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		if uploaded != "" {
			req.Image = uploaded
		} else if imgURL := strings.TrimSpace(c.PostForm("image")); imgURL != "" {
			req.Image = imgURL
		}
	} else {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	}
	prod, err := h.service.CreateProduct(&req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "already in use") {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"success": false, "message": err.Error()})
		return
	}
	formatProductImage(c, prod)
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Product created", "data": prod})
}

func (h *Handler) UpdateProduct(c *gin.Context) {
	var req UpdateProductRequest
	if strings.HasPrefix(strings.ToLower(c.ContentType()), "multipart/form-data") {
		if err := c.ShouldBind(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		uploaded, err := saveUploadedImage(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		if uploaded != "" {
			req.Image = &uploaded
		} else if imgURL := strings.TrimSpace(c.PostForm("image")); imgURL != "" {
			req.Image = &imgURL
		}
	} else {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
	}
	prod, err := h.service.UpdateProduct(c.Param("id"), &req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(strings.ToLower(err.Error()), "already in use") {
			status = http.StatusConflict
		} else if strings.Contains(strings.ToLower(err.Error()), "not found") {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"success": false, "message": err.Error()})
		return
	}
	formatProductImage(c, prod)
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Product updated", "data": prod})
}

func (h *Handler) DeleteProduct(c *gin.Context) {
	if err := h.service.DeleteProduct(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Product deleted"})
}
