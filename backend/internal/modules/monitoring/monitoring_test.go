package monitoring

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"citramascoweb-backend/internal/testutil"

	"github.com/gin-gonic/gin"
)

func newTestCollector() *MetricsCollector {
	catMap := make(map[string]*CategoryStats)
	for _, def := range categoryDefinitions {
		catMap[def.Key] = &CategoryStats{
			Category: def.Key,
			Name:     def.DisplayName,
			Status:   "healthy",
		}
	}
	return &MetricsCollector{
		startTime:  time.Now().Add(-2 * time.Minute),
		categories: catMap,
	}
}

func TestGetCollectorSingleton(t *testing.T) {
	c1 := GetCollector()
	c2 := GetCollector()
	if c1 == nil || c1 != c2 {
		t.Fatal("expected GetCollector to return the same non-nil singleton")
	}
}

func TestCategorizePath(t *testing.T) {
	cases := map[string]string{
		"/api/auth/login":          "auth",
		"/api/users/123":           "auth",
		"/api/rooms":               "rooms",
		"/api/floors":              "rooms",
		"/api/categories":          "rooms",
		"/api/reservations/1":      "reservations",
		"/api/guests":              "guests",
		"/api/identities":          "guests",
		"/api/inventory/items":     "inventory",
		"/api/finance/coa":         "finance",
		"/api/journal":             "finance",
		"/api/channels":            "channels",
		"/api/service-requests":    "housekeeping",
		"/api/offers":              "offers",
		"/api/pricing/seasons":     "pricing",
		"/api/sla":                 "sla",
		"/api/smartlock":           "smartlock",
		"/api/notifications":       "notifications",
		"/health":                  "system",
		"/api/metrics":             "system",
		"/api/monitoring/services": "system",
		"/unknown/path":            "system",
	}

	for path, want := range cases {
		if got := CategorizePath(path); got != want {
			t.Errorf("CategorizePath(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestMetricsCollectorRecordAndReport(t *testing.T) {
	c := newTestCollector()
	c.Record("/api/rooms", http.MethodGet, 200, 10*time.Millisecond)
	c.Record("/api/rooms", http.MethodGet, 302, 20*time.Millisecond)
	c.Record("/api/rooms", http.MethodGet, 404, 30*time.Millisecond)
	c.Record("/api/rooms", http.MethodGet, 500, 40*time.Millisecond)

	db, _, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}

	report := c.GetReport(db)
	if report.Overall.TotalRequests != 4 {
		t.Fatalf("expected 4 total requests, got %d", report.Overall.TotalRequests)
	}
	if report.Overall.Total2xx != 1 || report.Overall.Total3xx != 1 || report.Overall.Total4xx != 1 || report.Overall.Total5xx != 1 {
		t.Fatalf("unexpected status family counts: %+v", report.Overall)
	}
	if report.Overall.Status != "down" {
		t.Fatalf("expected overall status down with 50%% error rate and 5xx, got %q", report.Overall.Status)
	}
	if report.Database.Status != "healthy" {
		t.Fatalf("expected healthy stub db, got %q", report.Database.Status)
	}

	var roomsCat *CategoryStats
	for i := range report.Categories {
		if report.Categories[i].Category == "rooms" {
			roomsCat = &report.Categories[i]
			break
		}
	}
	if roomsCat == nil || roomsCat.TotalRequests != 4 || roomsCat.Status != "down" {
		t.Fatalf("unexpected rooms category stats: %+v", roomsCat)
	}
}

func TestMetricsCollectorDegradedAndNilDB(t *testing.T) {
	c := newTestCollector()
	for i := 0; i < 8; i++ {
		c.Record("/api/guests", http.MethodGet, 200, 5*time.Millisecond)
	}
	c.Record("/api/guests", http.MethodGet, 400, 5*time.Millisecond)
	c.Record("/api/guests", http.MethodGet, 400, 5*time.Millisecond)

	// 20% 4xx => degraded overall and category status
	report := c.GetReport(nil)
	if report.Overall.Status != "degraded" {
		t.Fatalf("expected overall degraded, got %q", report.Overall.Status)
	}
	if report.Database.Status != "down" {
		t.Fatalf("expected db down when nil, got %q", report.Database.Status)
	}

	prom := c.ToPrometheusFormat(nil)
	for _, metric := range []string{
		"http_requests_total 10",
		"http_requests_by_status_total{code=\"4xx\"} 2",
		"http_category_status{category=\"guests\"} 0.5",
		"db_connection_status 0",
	} {
		if !strings.Contains(prom, metric) {
			t.Errorf("expected prometheus output to contain %q", metric)
		}
	}
}

func TestMonitoringHandlersAndModule(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db, _, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}

	mod := InitModule(db)
	mod.Handler = &MonitoringHandler{db: db, collector: newTestCollector()}
	mod.collector = mod.Handler.collector

	r := gin.New()
	r.Use(mod.Middleware())
	mod.RegisterRoutes(r, r.Group("/api"))

	t.Run("GET /metrics returns prometheus text by default", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if !strings.Contains(w.Header().Get("Content-Type"), "text/plain") {
			t.Fatalf("expected text/plain content type, got %q", w.Header().Get("Content-Type"))
		}
		if !strings.Contains(w.Body.String(), "http_requests_total") {
			t.Fatalf("unexpected metrics body: %s", w.Body.String())
		}
	})

	t.Run("GET /metrics?format=json returns JSON report", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/metrics?format=json", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body struct {
			Success bool             `json:"success"`
			Data    MonitoringReport `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if !body.Success {
			t.Fatalf("expected success=true")
		}
	})

	t.Run("GET /api/metrics respects Accept application/json", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/metrics", nil)
		req.Header.Set("Accept", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("expected JSON content type, got %q", w.Header().Get("Content-Type"))
		}
	})

	t.Run("GET /api/monitoring/services returns JSON", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/monitoring/services", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if !strings.Contains(w.Body.String(), "Service monitoring metrics retrieved successfully") {
			t.Fatalf("unexpected body: %s", w.Body.String())
		}
	})

	t.Run("GET /api/monitoring/health returns 200 for healthy db", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/monitoring/health", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("GET /api/monitoring/health returns 503 when db is nil", func(t *testing.T) {
		h := NewMonitoringHandler(nil)
		r2 := gin.New()
		r2.GET("/health", h.GetHealth)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		r2.ServeHTTP(w, req)

		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected 503, got %d: %s", w.Code, w.Body.String())
		}
	})
}
