package currency

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func statusForErr(err error) int {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "not found"):
		return http.StatusNotFound
	case strings.Contains(msg, "already in use"), strings.Contains(msg, "cannot delete base"):
		return http.StatusConflict
	case strings.Contains(msg, "failed to fetch"), strings.Contains(msg, "failed to auto-fetch"):
		return http.StatusBadGateway
	default:
		return http.StatusBadRequest
	}
}

// GetLiveRates handles GET /api/currencies/rates?base=IDR&refresh=true.
func (h *Handler) GetLiveRates(c *gin.Context) {
	forceRefresh := strings.EqualFold(c.Query("refresh"), "true")
	snap, err := h.service.GetLiveRates(c.Query("base"), forceRefresh)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": snap})
}

// GetLivePairRate handles GET /api/currencies/live-rate?from=USD&to=IDR&refresh=true.
func (h *Handler) GetLivePairRate(c *gin.Context) {
	forceRefresh := strings.EqualFold(c.Query("refresh"), "true")
	pair, err := h.service.GetLivePairRate(c.Query("from"), c.Query("to"), forceRefresh)
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": pair})
}

// List handles GET /api/currencies.
func (h *Handler) List(c *gin.Context) {
	activeOnly := strings.EqualFold(c.Query("active_only"), "true")
	list, err := h.service.List(CurrencyFilter{
		Search:     c.Query("search"),
		ActiveOnly: activeOnly,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

// GetById handles GET /api/currencies/:id (accepts UUID or ISO code).
func (h *Handler) GetById(c *gin.Context) {
	item, err := h.service.GetByIdOrCode(c.Param("id"))
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

// Create handles POST /api/currencies.
func (h *Handler) Create(c *gin.Context) {
	var req CreateCurrencyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	item, err := h.service.Create(&req)
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Currency created", "data": item})
}

// Update handles PUT/PATCH /api/currencies/:id.
func (h *Handler) Update(c *gin.Context) {
	var req UpdateCurrencyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	item, err := h.service.Update(c.Param("id"), &req)
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Currency updated", "data": item})
}

// Delete handles DELETE /api/currencies/:id.
func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Param("id")); err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Currency deleted"})
}

// SyncAllRates handles POST /api/currencies/sync-rates.
func (h *Handler) SyncAllRates(c *gin.Context) {
	forceRefresh := strings.EqualFold(c.Query("refresh"), "true")
	res, err := h.service.SyncAllRates(c.Query("base"), forceRefresh)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Currency rates synced", "data": res})
}

// SyncCurrencyRate handles POST /api/currencies/:id/sync-rate.
func (h *Handler) SyncCurrencyRate(c *gin.Context) {
	forceRefresh := strings.EqualFold(c.Query("refresh"), "true")
	item, err := h.service.SyncCurrencyRate(c.Param("id"), forceRefresh)
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Currency rate synced", "data": item})
}
