package rate

import (
	"citramascoweb-backend/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

type rateHandler struct {
	rateService RateServiceInterface
}

func NewRommRateHandler(rateService RateServiceInterface) *rateHandler {
	return &rateHandler{rateService: rateService}
}

func NewRoomRateHandler(rateService RateServiceInterface) *rateHandler {
	return &rateHandler{rateService: rateService}
}

func (h *rateHandler) GetAll(c *gin.Context) {
	rates, err := h.rateService.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": rates})
}

func (h *rateHandler) GetById(c *gin.Context) {
	rate, err := h.rateService.GetById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": rate})
}

func (h *rateHandler) GetByStatus(c *gin.Context) {
	status := c.Query("is_active") == "true"
	rates, err := h.rateService.GetByStatus(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": rates})
}

func (h *rateHandler) Create(c *gin.Context) {
	var req dto.CreateRoomRateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.rateService.Create(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Room rate created successfully"})
}

func (h *rateHandler) Store(c *gin.Context) {
	h.Create(c)
}

func (h *rateHandler) Update(c *gin.Context) {
	var req dto.UpdateRoomRateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.rateService.Update(c.Param("id"), &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room rate updated successfully"})
}

func (h *rateHandler) UpdateStatus(c *gin.Context) {
	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	if err := h.rateService.UpdateStatus(c.Param("id"), req.IsActive); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room rate status updated successfully"})
}

func (h *rateHandler) Delete(c *gin.Context) {
	if err := h.rateService.Delete(c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Room rate deleted successfully"})
}
