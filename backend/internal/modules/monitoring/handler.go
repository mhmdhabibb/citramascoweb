package monitoring

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MonitoringHandler struct {
	db        *gorm.DB
	collector *MetricsCollector
}

// NewMonitoringHandler constructs a MonitoringHandler using db for health checks
// and the shared singleton MetricsCollector for request metrics.
func NewMonitoringHandler(db *gorm.DB) *MonitoringHandler {
	return &MonitoringHandler{
		db:        db,
		collector: GetCollector(),
	}
}

// GetMetrics handles GET /metrics and returns Prometheus plain text by default.
// When query param format=json is set or Accept prefers application/json, it responds
// with the structured MonitoringReport JSON payload.
func (h *MonitoringHandler) GetMetrics(c *gin.Context) {
	format := strings.ToLower(c.Query("format"))
	accept := strings.ToLower(c.GetHeader("Accept"))

	wantsJSON := format == "json" || (strings.Contains(accept, "application/json") && !strings.Contains(accept, "text/plain"))

	if wantsJSON {
		report := h.collector.GetReport(h.db)
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    report,
		})
		return
	}

	promText := h.collector.ToPrometheusFormat(h.db)
	c.Data(http.StatusOK, "text/plain; version=0.0.4; charset=utf-8", []byte(promText))
}

// GetServicesStatus handles GET /api/monitoring/services and returns the full
// MonitoringReport with categorized service breakdowns, latency, and health status as JSON.
func (h *MonitoringHandler) GetServicesStatus(c *gin.Context) {
	report := h.collector.GetReport(h.db)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Service monitoring metrics retrieved successfully",
		"data":    report,
	})
}

// GetHealth handles GET /api/monitoring/health as a lightweight uptime probe.
// It responds with HTTP 200 when the database is healthy, or 503 otherwise.
func (h *MonitoringHandler) GetHealth(c *gin.Context) {
	report := h.collector.GetReport(h.db)
	statusCode := http.StatusOK
	if report.Database.Status != "healthy" {
		statusCode = http.StatusServiceUnavailable
	}

	c.JSON(statusCode, gin.H{
		"status":         report.Overall.Status,
		"database":       report.Database.Status,
		"uptime_seconds": report.Overall.UptimeSeconds,
		"uptime":         report.Overall.UptimeFormatted,
		"total_requests": report.Overall.TotalRequests,
		"avg_latency_ms": report.Overall.AvgLatencyMs,
		"error_rate":     report.Overall.GlobalErrorRate,
		"timestamp":      report.Timestamp,
	})
}
