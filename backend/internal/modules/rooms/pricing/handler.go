package pricing

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type PricingHandler struct {
	service PricingService
}

// NewPricingHandler constructs a PricingHandler backed by the given PricingService.
func NewPricingHandler(service PricingService) *PricingHandler {
	return &PricingHandler{service: service}
}

// Seasons
// GetSeasons handles GET /pricing/seasons and returns all calendar seasons ordered by start date.
func (h *PricingHandler) GetSeasons(c *gin.Context) {
	data, err := h.service.GetSeasons()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// CreateSeason handles POST /pricing/seasons, binding CreateSeasonRequest and returning HTTP 201 on success.
func (h *PricingHandler) CreateSeason(c *gin.Context) {
	var req CreateSeasonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.CreateSeason(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Season created", "data": data})
}

// UpdateSeason handles PUT /pricing/seasons/:id, applying partial updates from UpdateSeasonRequest.
func (h *PricingHandler) UpdateSeason(c *gin.Context) {
	id := c.Param("id")
	var req UpdateSeasonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.UpdateSeason(id, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Season updated", "data": data})
}

// DeleteSeason handles DELETE /pricing/seasons/:id and removes the specified calendar season.
func (h *PricingHandler) DeleteSeason(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteSeason(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Season deleted"})
}

// Rates
// GetRates handles GET /pricing/daily-rates with optional room_type_id, start_date, and end_date
// query params (defaulting to today through one month ahead when dates are missing or invalid).
func (h *PricingHandler) GetRates(c *gin.Context) {
	roomTypeId := c.Query("room_type_id")
	startStr := c.Query("start_date")
	endStr := c.Query("end_date")

	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		start = time.Now()
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		end = start.AddDate(0, 1, 0)
	}

	data, err := h.service.GetRates(roomTypeId, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// SetRate handles POST /pricing/daily-rates, binding SetDailyRateRequest and persisting the daily
// rate attributed to the authenticated user_id when locked.
func (h *PricingHandler) SetRate(c *gin.Context) {
	userId := c.GetString("user_id")
	var req SetDailyRateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.SetDailyRate(userId, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Daily rate set", "data": data})
}

// Market Snapshots & Competitor Rates
// GetSnapshots handles GET /pricing/snapshots for start_date through end_date (defaulting to
// the past month through today when query dates are missing or invalid).
func (h *PricingHandler) GetSnapshots(c *gin.Context) {
	startStr := c.Query("start_date")
	endStr := c.Query("end_date")

	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		start = time.Now().AddDate(0, -1, 0)
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		end = time.Now()
	}

	data, err := h.service.GetSnapshots(start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// GetCompetitorRates handles GET /pricing/competitor-rates, optionally filtered by a YYYY-MM-DD date param.
func (h *PricingHandler) GetCompetitorRates(c *gin.Context) {
	dateStr := c.Query("date")
	var checkDate time.Time
	if dateStr != "" {
		checkDate, _ = time.Parse("2006-01-02", dateStr)
	}
	data, err := h.service.GetCompetitorRates(checkDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// Events
// GetMarketEvents handles GET /pricing/events, optionally filtered by start_date and end_date params.
func (h *PricingHandler) GetMarketEvents(c *gin.Context) {
	startStr := c.Query("start_date")
	endStr := c.Query("end_date")
	var start, end time.Time
	if startStr != "" {
		start, _ = time.Parse("2006-01-02", startStr)
	}
	if endStr != "" {
		end, _ = time.Parse("2006-01-02", endStr)
	}
	data, err := h.service.GetMarketEvents(start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// CreateMarketEvent handles POST /pricing/events, binding CreateMarketEventRequest and returning HTTP 201 on success.
func (h *PricingHandler) CreateMarketEvent(c *gin.Context) {
	var req CreateMarketEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	data, err := h.service.CreateMarketEvent(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Market event created", "data": data})
}

// DeleteMarketEvent handles DELETE /pricing/events/:id and removes the specified market event.
func (h *PricingHandler) DeleteMarketEvent(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteMarketEvent(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Market event deleted"})
}

// KPI
// GetKPI handles GET /pricing/kpi-summaries for the requested year query param (defaulting to current year).
func (h *PricingHandler) GetKPI(c *gin.Context) {
	year, _ := strconv.Atoi(c.DefaultQuery("year", strconv.Itoa(time.Now().Year())))
	data, err := h.service.GetKPISummaries(year)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}
