package upload

import (
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestBuildURLAndContentType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/api/room", nil)
	req.Host = "api-cm.lnginternasional.com"
	req.Header.Set("X-Forwarded-Proto", "https")
	c.Request = req

	if got := BuildURL(c, "rooms/a.webp"); got != "https://api-cm.lnginternasional.com/uploads/rooms/a.webp" {
		t.Errorf("BuildURL got %q", got)
	}
	if got := BuildURL(nil, "rooms/a.webp"); got != "/uploads/rooms/a.webp" {
		t.Errorf("BuildURL nil ctx got %q", got)
	}
	if got := DetectContentType("image/png; charset=utf-8", "x", nil); got != "image/png" {
		t.Errorf("got %q, want image/png", got)
	}
}

func TestSaveAndServeFromDBOnly(t *testing.T) {
	defer SetDB(nil)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/uploads/*filepath", ServeHandler())
	r.HEAD("/uploads/*filepath", ServeHandler())

	SetDB(nil)
	if err := Save("rooms/a.webp", "image/webp", []byte("webp-bytes")); err == nil {
		t.Fatal("expected error when upload DB is nil")
	}

	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	SetDB(db)
	if err := Save("rooms/db.webp", "image/webp", []byte("db-webp-bytes")); err != nil {
		t.Fatalf("Save db failed: %v", err)
	}
	state.QueueResult([]string{"path", "content_type", "data"}, [][]driver.Value{
		{"rooms/db.webp", "image/webp", []byte("db-webp-bytes")},
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/uploads/rooms/db.webp", nil))
	if w.Code != http.StatusOK || w.Body.String() != "db-webp-bytes" {
		t.Fatalf("GET db got (%d, %q), want (200, db-webp-bytes)", w.Code, w.Body.String())
	}

	state.QueueResult([]string{"path", "content_type", "data"}, [][]driver.Value{
		{"rooms/db.webp", "image/webp", []byte("db-webp-bytes")},
	})
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodHead, "/uploads/rooms/db.webp", nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/webp" {
		t.Fatalf("HEAD db got (%d, %q), want (200, image/webp)", w.Code, w.Header().Get("Content-Type"))
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/uploads/rooms/missing.webp", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("GET missing got %d, want 404", w.Code)
	}
}
