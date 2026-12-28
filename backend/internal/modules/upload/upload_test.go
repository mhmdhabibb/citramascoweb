package upload

import (
	"bytes"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

	resolveCases := []struct {
		name, folder, raw, want string
	}{
		{"empty", "rooms", "", ""},
		{"bare room filename", "rooms", "room_123.webp", "https://api-cm.lnginternasional.com/uploads/rooms/room_123.webp"},
		{"legacy uploads prefix", "rooms", "/uploads/rooms/room_123.webp", "https://api-cm.lnginternasional.com/uploads/rooms/room_123.webp"},
		{"relative subpath", "rooms", "rooms/room_123.webp", "https://api-cm.lnginternasional.com/uploads/rooms/room_123.webp"},
		{"full https url", "rooms", "https://cdn.example.com/a.webp", "https://cdn.example.com/a.webp"},
		{"data uri", "rooms", "data:image/png;base64,abc", "data:image/png;base64,abc"},
	}
	for _, tc := range resolveCases {
		if got := ResolvePublicURL(c, tc.folder, tc.raw); got != tc.want {
			t.Errorf("ResolvePublicURL(%s) got %q, want %q", tc.name, got, tc.want)
		}
	}

	if got := ResolveFacilityIconURL(c, "Wifi"); got != "Wifi" {
		t.Errorf("ResolveFacilityIconURL(Wifi) got %q, want Wifi", got)
	}
	if got := ResolveFacilityIconURL(c, "facility_123_pool.svg"); got != "https://api-cm.lnginternasional.com/uploads/facilities/facility_123_pool.svg" {
		t.Errorf("ResolveFacilityIconURL(facility_) got %q", got)
	}
	if got := ResolveFacilityIconURL(c, "/uploads/facilities/facility_123_pool.svg"); got != "https://api-cm.lnginternasional.com/uploads/facilities/facility_123_pool.svg" {
		t.Errorf("ResolveFacilityIconURL(/uploads/) got %q", got)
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

	// ImportExistingFromDisk reads local files into uploaded_files without writing back to disk
	origWd, _ := os.Getwd()
	tmpDir := t.TempDir()
	_ = os.Chdir(tmpDir)
	defer func() { _ = os.Chdir(origWd) }()
	roomsDir := filepath.Join("uploads", "rooms")
	if err := os.MkdirAll(roomsDir, 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(roomsDir, "legacy.webp"), []byte("legacy-bytes"), 0644); err != nil {
		t.Fatalf("write legacy file failed: %v", err)
	}
	state.Reset()
	if err := ImportExistingFromDisk(db); err != nil {
		t.Fatalf("ImportExistingFromDisk failed: %v", err)
	}
	if len(state.Queries()) == 0 {
		t.Error("expected ImportExistingFromDisk to insert legacy.webp into uploaded_files")
	}
}

func TestBulkUploadHandler(t *testing.T) {
	defer SetDB(nil)
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	SetDB(db)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/api/uploads", BulkUploadHandler())

	// Missing multipart payload
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/uploads", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 without multipart, got %d", w.Code)
	}

	// Upload two files: one using exact filename, one overridden via paths field
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("folder", "rooms")
	fw1, _ := mw.CreateFormFile("files", "room_123_superior_NCV_W.webp")
	_, _ = fw1.Write([]byte("webp-one"))
	_ = mw.WriteField("paths", "")
	fw2, _ := mw.CreateFormFile("files", "local-renamed.webp")
	_, _ = fw2.Write([]byte("webp-two"))
	_ = mw.WriteField("paths", "/uploads/rooms/room_456_standard_CV_W.webp")
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/uploads", &buf)
	req.Host = "api-cm.lnginternasional.com"
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w = httptest.NewRecorder()
	state.Reset()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool `json:"success"`
		Data    struct {
			UploadedCount int              `json:"uploaded_count"`
			Files         []BulkUploadItem `json:"files"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if !resp.Success || resp.Data.UploadedCount != 2 || len(resp.Data.Files) != 2 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.Data.Files[0].Path != "rooms/room_123_superior_NCV_W.webp" ||
		resp.Data.Files[0].URL != "https://api-cm.lnginternasional.com/uploads/rooms/room_123_superior_NCV_W.webp" {
		t.Errorf("unexpected file[0]: %+v", resp.Data.Files[0])
	}
	if resp.Data.Files[1].Path != "rooms/room_456_standard_CV_W.webp" ||
		resp.Data.Files[1].Filename != "room_456_standard_CV_W.webp" {
		t.Errorf("unexpected file[1]: %+v", resp.Data.Files[1])
	}
	if len(state.Queries()) < 2 {
		t.Errorf("expected at least 2 DB upsert queries, got %d", len(state.Queries()))
	}
}
