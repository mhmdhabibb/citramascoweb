package offer

import (
	"citramascoweb-backend/internal/dto"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

type offerHandler struct {
	offerService *offerService
	supabaseURL  string
	anonKey      string
}

// NewOfferHandler creates a new offerHandler backed by offerService and configured with
// SUPABASE_URL and SUPABASE_ANON_KEY from the environment.
func NewOfferHandler(offerService *offerService) *offerHandler {
	return &offerHandler{
		offerService: offerService,
		supabaseURL:  os.Getenv("SUPABASE_URL"),
		anonKey:      os.Getenv("SUPABASE_ANON_KEY"),
	}
}

// uploadToSupabase reads the multipart file identified by fileKey, uploads it to the
// Supabase offer-image storage bucket with a unique filename, and returns its public URL.
func (h *offerHandler) uploadToSupabase(c *gin.Context, fileKey string) (string, error) {
	file, header, err := c.Request.FormFile(fileKey)
	if err != nil {
		return "", err // Mengembalikan error jika file tidak ditemukan/tidak di-upload
	}
	defer file.Close()

	// Membuat nama unik file di storage agar tidak bentrok
	uniqueFileName := fmt.Sprintf("room_%d_%s", time.Now().UnixNano(), header.Filename)
	uploadURL := fmt.Sprintf("%s/storage/v1/object/offer-image/%s", h.supabaseURL, uniqueFileName)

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

	// Mengembalikan URL publik gambar
	return fmt.Sprintf("%s/storage/v1/object/public/offer-image/%s", h.supabaseURL, uniqueFileName), nil
}

// GetAll handles GET requests for active offers, returning 200 or 500 on error.
func (h *offerHandler) GetAll(c *gin.Context) {
	offers, err := h.offerService.GetAll()
	if err != nil {
		c.JSON(500, gin.H{"message": "Error getting offers data", "error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "List of Offers data!", "data": offers})
}
// GetAlls handles GET requests for all offers regardless of status, returning 200 or 500.
func (h *offerHandler) GetAlls(c *gin.Context) {
	offers, err := h.offerService.GetAlls()
	if err != nil {
		c.JSON(500, gin.H{"message": "Error getting offers data", "error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "List of Offers data!", "data": offers})
}

// GetById handles GET requests for a single offer by path parameter "id",
// returning 200 with the offer or 500 on error.
func (h *offerHandler) GetById(c *gin.Context) {
	id := c.Param("id")

	offer, err := h.offerService.GetById(id)
	if err != nil {
		c.JSON(500, gin.H{"message": "Error getting offer data", "error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Detail of offer data", "data": offer})
}

// Create handles POST requests to create an offer, optionally uploading an "image" file
// to Supabase storage, and returns 201 on success, 400 on binding/upload error, or 500 on failure.
func (h *offerHandler) Create(c *gin.Context) {
	var req dto.CreateOfferRequest
	if err := c.ShouldBind(&req); err != nil {
		fmt.Println("=== BINDING ERROR IN CREATE OFFER ===")
		fmt.Println(err.Error())
		fmt.Println("=====================================")
		c.JSON(400, gin.H{"message": "Bad Request", "error": err.Error()})
		return
	}

	imageURL, err := h.uploadToSupabase(c, "image")
	if err == nil {
		req.Image = &imageURL
	} else if err != http.ErrMissingFile && err != http.ErrNotMultipart {
		c.JSON(400, gin.H{"success": false, "message": "Failed to upload image: " + err.Error()})
		return
	}

	err = h.offerService.Create(&req)
	if err != nil {
		c.JSON(500, gin.H{"message": "Error creating offer data", "error": err.Error()})
		return
	}

	c.JSON(201, gin.H{"message": "Offer data created successfully!"})
}

// Update handles PUT/PATCH requests to update the offer identified by path parameter "id",
// optionally uploading a replacement "image" file to Supabase, returning 200, 400, or 500.
func (h *offerHandler) Update(c *gin.Context) {

	id := c.Param("id")
	var req dto.UpdateOfferRequest
	if err := c.ShouldBind(&req); err != nil {
		fmt.Println("=== BINDING ERROR IN UPDATE OFFER ===")
		fmt.Println(err.Error())
		fmt.Println("=====================================")
		c.JSON(400, gin.H{"message": "Error binding JSON", "error": err.Error()})
		return
	}

	imageURL, err := h.uploadToSupabase(c, "image")
	if err == nil {
		req.Image = &imageURL
	} else if err != http.ErrMissingFile && err != http.ErrNotMultipart {
		c.JSON(400, gin.H{"success": false, "message": "Failed to upload image: " + err.Error()})
		return
	}

	err = h.offerService.Update(id, &req)
	if err != nil {
		c.JSON(500, gin.H{"message": "Error updating offer data", "error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Offer data updated successfully!"})
}

// Delete handles DELETE requests to delete the offer identified by path parameter "id",
// returning 200 on success or 500 on error.
func (h *offerHandler) Delete(c *gin.Context) {
	err := h.offerService.Delete(c.Param("id"))
	if err != nil {
		c.JSON(500, gin.H{"message": "Error deleting offer data", "error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Offer data deleted successfully!"})
}

// ---------------------------------------------------------------------------
// OfferUsage Handlers
// ---------------------------------------------------------------------------

// GetOfferUsages handles GET requests to list offer usage records filtered by optional
// "offer_id", "reservation_id", and "guest_id" query parameters, returning 200 or 500.
func (h *offerHandler) GetOfferUsages(c *gin.Context) {
	offerId := c.Query("offer_id")
	reservationId := c.Query("reservation_id")
	guestId := c.Query("guest_id")

	usages, err := h.offerService.GetOfferUsages(offerId, reservationId, guestId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": usages})
}

// GetOfferUsageById handles GET requests for a single offer usage record by path parameter
// "id", returning 200 with the record or 404 if not found.
func (h *offerHandler) GetOfferUsageById(c *gin.Context) {
	id := c.Param("id")
	usage, err := h.offerService.GetOfferUsageById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": usage})
}

// CreateOfferUsage handles POST requests to record an offer usage from a JSON
// CreateOfferUsageRequest, returning 201 on success, 400 on bad JSON, or 500 on failure.
func (h *offerHandler) CreateOfferUsage(c *gin.Context) {
	var req dto.CreateOfferUsageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	usage, err := h.offerService.CreateOfferUsage(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Offer usage recorded successfully",
		"data":    usage,
	})
}

