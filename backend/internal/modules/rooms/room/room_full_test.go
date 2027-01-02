package rooms

import (
	"bytes"
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/rooms/category"
	"citramascoweb-backend/internal/modules/rooms/rate"
	"citramascoweb-backend/internal/modules/rooms/types"
	"citramascoweb-backend/internal/modules/system/upload"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func setupRoomRouter(h *roomHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/rooms/window-types", h.GetWindowTypes)
	r.GET("/rooms", h.GetAll)
	r.PATCH("/rooms/sync-names", h.SyncNamesFromCategory)
	r.GET("/rooms/filter", h.Filter)
	r.GET("/rooms/category/:id", h.FilerByCategory)
	r.GET("/rooms/type/:id", h.FilterByType)
	r.GET("/rooms/:id", h.GetById)
	r.POST("/rooms", h.Store)
	r.PUT("/rooms/:id", h.Update)
	r.DELETE("/rooms/:id", h.Delete)
	r.PATCH("/rooms/status/:id", h.UpdateStatus)

	r.GET("/rooms/:id/facilities", h.GetFacilities)
	r.PUT("/rooms/:id/facilities", h.SyncFacilities)
	r.GET("/rooms/:id/photos", h.GetPhotos)
	r.POST("/rooms/:id/photos", h.AddPhotos)
	r.DELETE("/rooms/:id/photos/:photoId", h.DeletePhoto)
	r.PATCH("/rooms/:id/photos/:photoId/primary", h.SetPrimaryPhoto)
	return r
}

func TestRoomHelpers(t *testing.T) {
	// normalizeRoomStatus
	if st, err := normalizeRoomStatus("available"); err != nil || st != RoomStatusActive {
		t.Errorf("got (%q, %v), want active", st, err)
	}
	if st, err := normalizeRoomStatus("disabled"); err != nil || st != RoomStatusInactive {
		t.Errorf("got (%q, %v), want inactive", st, err)
	}
	if st, err := normalizeRoomStatus("maintenance"); err != nil || st != RoomStatusMaintenance {
		t.Errorf("got (%q, %v), want maintenance", st, err)
	}
	if st, err := normalizeRoomStatus("dirty"); err != nil || st != RoomStatusDirty {
		t.Errorf("got (%q, %v), want dirty", st, err)
	}
	if _, err := normalizeRoomStatus("bogus"); err == nil {
		t.Error("expected error for bogus room status")
	}

	// collectPhotoUrls & buildRoomPhotos
	urls := collectPhotoUrls("p1.jpg", []string{"p1.jpg", " ", "p2.jpg"})
	if len(urls) != 2 || urls[0] != "p1.jpg" || urls[1] != "p2.jpg" {
		t.Errorf("unexpected urls: %v", urls)
	}
	photos := buildRoomPhotos("r1", urls, 0, time.Now())
	if len(photos) != 2 || !photos[0].IsPrimary || photos[1].IsPrimary || photos[1].SortOrder != 1 {
		t.Errorf("unexpected built photos: %+v", photos)
	}

	// parseFilterDate
	if !parseFilterDate("").IsZero() {
		t.Error("expected zero time for empty string")
	}
	if parseFilterDate("20-12-2026").IsZero() {
		t.Error("expected valid DD-MM-YYYY date")
	}
	if parseFilterDate("2026-12-20T00:00:00Z").IsZero() {
		t.Error("expected valid RFC3339 date")
	}
	if !parseFilterDate("not-a-date").IsZero() {
		t.Error("expected zero time for invalid date")
	}

	// normalizeFacilityIdsSlice
	norm := normalizeFacilityIdsSlice([]string{"", `["f1","f2"]`, "f3, f4", "f5"})
	if len(norm) != 5 {
		t.Errorf("expected 5 facility IDs, got %v", norm)
	}
}

func TestRoomServiceFullCoverage(t *testing.T) {
	repo := newMockRoomRepo()
	repo.categories["c1"] = &category.Category{Id: "c1", Name: "Deluxe"}
	repo.types["t1"] = &types.Types{Id: "t1", Name: "King"}
	rateId := "rate-1"
	repo.rates[rateId] = &rate.RoomRate{Id: rateId, Name: "Rate 1", BaseRate: 500000, WeekendRate: 600000}
	svc := NewRoomService(repo, nil)

	// Store validation errors
	if _, err := svc.Store(&dto.CreateRoomRequest{CategoryId: "c1", TypeId: "t1"}); err == nil {
		t.Error("expected error when price/rate missing")
	}
	if _, err := svc.Store(&dto.CreateRoomRequest{CategoryId: "c1", TypeId: "t1", Price: 100000}); err == nil {
		t.Error("expected error when capacity <= 0")
	}
	badRate := "missing"
	if _, err := svc.Store(&dto.CreateRoomRequest{CategoryId: "c1", TypeId: "t1", RoomRateId: &badRate, Capacity: 2}); err == nil {
		t.Error("expected error when room rate not found")
	}
	if _, err := svc.Store(&dto.CreateRoomRequest{CategoryId: "c1", TypeId: "t1", Price: 100000, Capacity: 2, Status: "bogus"}); err == nil {
		t.Error("expected error when status invalid")
	}

	// Store happy path with photos and facilities
	child := 1
	created, err := svc.Store(&dto.CreateRoomRequest{
		CategoryId:    "c1",
		TypeId:        "t1",
		RoomRateId:    &rateId,
		Capacity:      2,
		ChildCapacity: &child,
		PhotoUrls:     []string{"https://example.com/1.jpg"},
		FacilityIds:   []string{"fac-1"},
	})
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}
	id := created.Id

	// GetAll, GetById, filters
	if _, err := svc.GetAll(); err != nil {
		t.Fatalf("GetAll failed: %v", err)
	}
	if _, err := svc.GetById(id); err != nil {
		t.Fatalf("GetById failed: %v", err)
	}
	if _, err := svc.FilerByCategory("c1"); err != nil {
		t.Fatalf("FilerByCategory failed: %v", err)
	}
	if _, err := svc.FilterByType("t1"); err != nil {
		t.Fatalf("FilterByType failed: %v", err)
	}
	if _, err := svc.Filter("active", "available", time.Time{}, time.Time{}); err != nil {
		t.Fatalf("Filter failed: %v", err)
	}

	// Update happy path & error cases
	if _, err := svc.Update("missing", &dto.UpdateRoomRequest{Name: "X"}); err == nil {
		t.Error("expected update missing error")
	}
	if _, err := svc.Update(id, &dto.UpdateRoomRequest{RoomRateId: &badRate}); err == nil {
		t.Error("expected update missing rate error")
	}
	if _, err := svc.Update(id, &dto.UpdateRoomRequest{Status: "bogus"}); err == nil {
		t.Error("expected update invalid status error")
	}
	updated, err := svc.Update(id, &dto.UpdateRoomRequest{
		Name:            "Updated Room",
		CategoryId:      "c1",
		TypeId:          "t1",
		WindowType:      "Balcony Room",
		RoomRateId:      &rateId,
		Price:           550000,
		WeekendPrice:    650000,
		ExtraPersonRate: 100000,
		AdultCapacity:   3,
		ChildCapacity:   &child,
		Size:            32,
		Description:     "Nice view",
		Status:          "active",
		FacilityIds:     []string{"fac-2"},
		PhotoUrls:       []string{"https://example.com/2.jpg"},
	})
	if err != nil || updated.Name != "Updated Room" {
		t.Fatalf("Update failed: (%v, %v)", updated, err)
	}

	// Facilities & Photos methods
	if facs, err := svc.SyncFacilities(id, []string{"fac-3"}); err != nil || len(facs) != 1 {
		t.Fatalf("SyncFacilities failed: (%v, %v)", facs, err)
	}
	if _, err := svc.SyncFacilities("missing", []string{"fac-3"}); err == nil {
		t.Error("expected SyncFacilities missing error")
	}
	if facs, err := svc.GetFacilities(id); err != nil || len(facs) != 1 {
		t.Fatalf("GetFacilities failed: (%v, %v)", facs, err)
	}
	if _, err := svc.GetPhotos(id); err != nil {
		t.Fatalf("GetPhotos failed: %v", err)
	}
	if photos, err := svc.AddPhotos(id, []string{"https://example.com/3.jpg"}); err != nil || len(photos) == 0 {
		t.Fatalf("AddPhotos failed: (%v, %v)", photos, err)
	}
	if _, err := svc.AddPhotos("missing", []string{"https://example.com/3.jpg"}); err == nil {
		t.Error("expected AddPhotos missing error")
	}
	if err := svc.DeletePhoto(id, "p1"); err != nil {
		t.Fatalf("DeletePhoto failed: %v", err)
	}
	if err := svc.SetPrimaryPhoto(id, "p1"); err != nil {
		t.Fatalf("SetPrimaryPhoto failed: %v", err)
	}

	// UpdateStatus
	if err := svc.UpdateStatus(id, "bogus"); err == nil {
		t.Error("expected invalid status error")
	}
	if err := svc.UpdateStatus("missing", "dirty"); err == nil {
		t.Error("expected missing room error")
	}
	if err := svc.UpdateStatus(id, "dirty"); err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}

	// Delete
	if err := svc.Delete(id); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
}

func TestSyncNamesFromCategory(t *testing.T) {
	repo := newMockRoomRepo()
	repo.categories["cat-sup"] = &category.Category{Id: "cat-sup", Name: "Superior Room"}
	repo.categories["cat-std"] = &category.Category{Id: "cat-std", Name: "Standard Room"}
	repo.categories["cat-con"] = &category.Category{Id: "cat-con", Name: "Connecting Room"}
	repo.rooms["r1"] = &Room{Id: "r1", Code: "141787", Name: "Non-Window Room", Slug: "non-window-room-141787", CategoryId: "cat-sup"}
	repo.rooms["r2"] = &Room{Id: "r2", Code: "200443", Name: "Window Room", Slug: "window-room-200443", CategoryId: "cat-std"}
	repo.rooms["r3"] = &Room{Id: "r3", Code: "300001", Name: "Connecting", Slug: "connecting-300001", CategoryId: "cat-con"}
	svc := NewRoomService(repo, nil)
	r := setupRoomRouter(NewRoomHandler(svc))

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/rooms/sync-names", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("PATCH /rooms/sync-names got %d, want 200: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Data struct {
			UpdatedCount int64 `json:"updated_count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Data.UpdatedCount != 2 {
		t.Errorf("expected 2 rooms updated, got %d", resp.Data.UpdatedCount)
	}
	if repo.rooms["r1"].Name != "Superior" || repo.rooms["r1"].Slug != "superior-141787" {
		t.Errorf("unexpected r1 after sync: (%q, %q)", repo.rooms["r1"].Name, repo.rooms["r1"].Slug)
	}
	if repo.rooms["r2"].Name != "Standard" || repo.rooms["r2"].Slug != "standard-200443" {
		t.Errorf("unexpected r2 after sync: (%q, %q)", repo.rooms["r2"].Name, repo.rooms["r2"].Slug)
	}

	// SyncRoomNamesFromCategories startup helper with stub DB
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	state.QueueResult([]string{"id", "code", "name", "slug", "category_id"}, [][]driver.Value{
		{"r1", "141787", "Non-Window Room", "non-window-room-141787", "cat-sup"},
	})
	state.QueueResult([]string{"id", "name"}, [][]driver.Value{
		{"cat-sup", "Superior Room"},
	})
	if err := SyncRoomNamesFromCategories(db); err != nil {
		t.Fatalf("SyncRoomNamesFromCategories failed: %v", err)
	}
}

func TestRoomHandlersFullCoverage(t *testing.T) {
	origWd, _ := os.Getwd()
	tmpDir := t.TempDir()
	_ = os.Chdir(tmpDir)
	defer func() { _ = os.Chdir(origWd) }()

	stubDB, _, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	upload.SetDB(stubDB)
	defer upload.SetDB(nil)

	repo := newMockRoomRepo()
	repo.categories["c1"] = &category.Category{Id: "c1", Name: "Deluxe"}
	repo.types["t1"] = &types.Types{Id: "t1", Name: "King"}
	repo.rooms["r1"] = &Room{Id: "r1", Name: "Room 1", CategoryId: "c1", TypeId: "t1", Status: RoomStatusActive}
	svc := NewRoomService(repo, nil)
	h := NewRoomHandler(svc)
	h.supabaseURL = ""
	h.anonKey = ""
	r := setupRoomRouter(h)

	// GetWindowTypes, GetAll, GetById, Filters
	for _, path := range []string{"/rooms/window-types", "/rooms", "/rooms/r1", "/rooms/category/c1", "/rooms/type/t1", "/rooms/filter?status=active&availability_status=available&check_in_date=20-12-2026&check_out_date=22-12-2026"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK {
			t.Errorf("GET %s got %d, want 200", path, w.Code)
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/rooms/missing", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("GET /rooms/missing got %d, want 404", w.Code)
	}

	// Store JSON OK & bad JSON
	sb, _ := json.Marshal(dto.CreateRoomRequest{CategoryId: "c1", TypeId: "t1", Price: 300000, Capacity: 2})
	req := httptest.NewRequest(http.MethodPost, "/rooms", bytes.NewReader(sb))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("POST /rooms got %d, want 200: %s", w.Code, w.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/rooms", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("POST /rooms bad json got %d, want 400", w.Code)
	}

	// Store multipart with per-photo image_bed_type_ids and duplicated cover image
	var smb bytes.Buffer
	smw := multipart.NewWriter(&smb)
	_ = smw.WriteField("category_id", "c1")
	_ = smw.WriteField("type_id", "t1")
	_ = smw.WriteField("price", "820000")
	_ = smw.WriteField("capacity", "2")
	_ = smw.WriteField("bed_type_id", "bed-king")
	sfCover, _ := smw.CreateFormFile("image", "king.webp")
	_, _ = sfCover.Write([]byte("king-bytes"))
	sf1, _ := smw.CreateFormFile("images", "king.webp")
	_, _ = sf1.Write([]byte("king-bytes"))
	_ = smw.WriteField("image_bed_type_ids", "bed-king")
	sf2, _ := smw.CreateFormFile("images", "twin.webp")
	_, _ = sf2.Write([]byte("twin-bytes"))
	_ = smw.WriteField("image_bed_type_ids", "bed-twin")
	_ = smw.Close()
	req = httptest.NewRequest(http.MethodPost, "/rooms", &smb)
	req.Header.Set("Content-Type", smw.FormDataContentType())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("POST /rooms multipart got %d, want 200: %s", w.Code, w.Body.String())
	}
	var storeResp struct {
		Data Room `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &storeResp); err != nil {
		t.Fatalf("unmarshal store multipart response: %v", err)
	}
	if storeResp.Data.BedTypeId == nil || *storeResp.Data.BedTypeId != "bed-king" {
		t.Errorf("expected created room bed_type_id 'bed-king', got %v", storeResp.Data.BedTypeId)
	}
	if len(storeResp.Data.Photos) != 2 {
		t.Fatalf("expected 2 deduplicated created photos, got %d", len(storeResp.Data.Photos))
	}
	if storeResp.Data.Photos[0].BedTypeId != "bed-king" || storeResp.Data.Photos[1].BedTypeId != "bed-twin" {
		t.Errorf("expected created photo bed_type_ids [bed-king, bed-twin], got [%q, %q]", storeResp.Data.Photos[0].BedTypeId, storeResp.Data.Photos[1].BedTypeId)
	}

	// Update JSON OK & bad JSON & missing
	ub, _ := json.Marshal(dto.UpdateRoomRequest{Name: "Room 1 Updated", FacilityIds: []string{"f1"}})
	req = httptest.NewRequest(http.MethodPut, "/rooms/r1", bytes.NewReader(ub))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("PUT /rooms/r1 got %d, want 200: %s", w.Code, w.Body.String())
	}
	req = httptest.NewRequest(http.MethodPut, "/rooms/r1", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("PUT /rooms/r1 bad json got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/rooms/missing", bytes.NewReader(ub))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("PUT /rooms/missing got %d, want 400", w.Code)
	}

	// Update multipart with per-photo image_bed_type_ids and duplicated cover image
	var umb bytes.Buffer
	umw := multipart.NewWriter(&umb)
	_ = umw.WriteField("name", "Window Room")
	_ = umw.WriteField("bed_type_id", "bed-double")
	ufCover, _ := umw.CreateFormFile("image", "double.webp")
	_, _ = ufCover.Write([]byte("double-bytes"))
	uf1, _ := umw.CreateFormFile("images", "double.webp")
	_, _ = uf1.Write([]byte("double-bytes"))
	_ = umw.WriteField("image_bed_type_ids", "bed-double")
	uf2, _ := umw.CreateFormFile("images", "twin.webp")
	_, _ = uf2.Write([]byte("twin-bytes"))
	_ = umw.WriteField("image_bed_type_ids", "bed-twin")
	_ = umw.Close()
	req = httptest.NewRequest(http.MethodPut, "/rooms/r1", &umb)
	req.Header.Set("Content-Type", umw.FormDataContentType())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("PUT /rooms/r1 multipart got %d, want 200: %s", w.Code, w.Body.String())
	}
	var updateResp struct {
		Data Room `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &updateResp); err != nil {
		t.Fatalf("unmarshal update multipart response: %v", err)
	}
	if updateResp.Data.BedTypeId == nil || *updateResp.Data.BedTypeId != "bed-double" {
		t.Errorf("expected room bed_type_id 'bed-double', got %v", updateResp.Data.BedTypeId)
	}
	if len(updateResp.Data.Photos) != 2 {
		t.Fatalf("expected 2 deduplicated photos, got %d", len(updateResp.Data.Photos))
	}
	if updateResp.Data.Photos[0].BedTypeId != "bed-double" || updateResp.Data.Photos[1].BedTypeId != "bed-twin" {
		t.Errorf("expected photo bed_type_ids [bed-double, bed-twin], got [%q, %q]", updateResp.Data.Photos[0].BedTypeId, updateResp.Data.Photos[1].BedTypeId)
	}
	var rawUpdateResp struct {
		Data struct {
			Images []struct {
				BedTypeId string `json:"bed_type_id"`
				ImageUrl  string `json:"image_url"`
				Url       string `json:"url"`
			} `json:"images"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &rawUpdateResp); err != nil {
		t.Fatalf("unmarshal raw update response: %v", err)
	}
	if len(rawUpdateResp.Data.Images) != 2 {
		t.Fatalf("expected 2 images in serialized response, got %d", len(rawUpdateResp.Data.Images))
	}
	if rawUpdateResp.Data.Images[0].Url == "" || rawUpdateResp.Data.Images[0].Url != rawUpdateResp.Data.Images[0].ImageUrl || rawUpdateResp.Data.Images[0].BedTypeId != "bed-double" {
		t.Errorf("unexpected serialized images[0]: %+v", rawUpdateResp.Data.Images[0])
	}
	if rawUpdateResp.Data.Images[1].Url == "" || rawUpdateResp.Data.Images[1].Url != rawUpdateResp.Data.Images[1].ImageUrl || rawUpdateResp.Data.Images[1].BedTypeId != "bed-twin" {
		t.Errorf("unexpected serialized images[1]: %+v", rawUpdateResp.Data.Images[1])
	}

	// UpdateStatus OK, bad JSON, invalid status
	req = httptest.NewRequest(http.MethodPatch, "/rooms/status/r1", bytes.NewBufferString(`{"status":"dirty"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("PATCH /rooms/status/r1 got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPatch, "/rooms/status/r1", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("PATCH /rooms/status/r1 empty got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPatch, "/rooms/status/r1", bytes.NewBufferString(`{"status":"bogus"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("PATCH /rooms/status/r1 bogus got %d, want 400", w.Code)
	}

	// Facilities handlers
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/rooms/r1/facilities", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GET facilities got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/rooms/r1/facilities", bytes.NewBufferString(`{"facility_ids":["f1","f2"]}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("PUT facilities got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/rooms/r1/facilities", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("PUT facilities bad json got %d, want 400", w.Code)
	}

	// Photos handlers (JSON + missing bed_type_id + multipart + empty)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/rooms/r1/photos", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GET photos got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/rooms/r1/photos", bytes.NewBufferString(`{"image_url":"https://example.com/a.jpg"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("POST photos json without bed_type_id got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/rooms/r1/photos", bytes.NewBufferString(`{"bed_type_id":"bed-king","image_url":"https://example.com/a.jpg"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("POST photos json got %d, want 201: %s", w.Code, w.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/rooms/r1/photos", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("POST photos empty got %d, want 400", w.Code)
	}

	// Multipart upload via AddPhotos (missing bed_type_id -> 400)
	var mbNoBed bytes.Buffer
	mwNoBed := multipart.NewWriter(&mbNoBed)
	fwNoBed, _ := mwNoBed.CreateFormFile("photos", "photo_nobed.png")
	_, _ = fwNoBed.Write([]byte("png-data"))
	_ = mwNoBed.Close()
	req = httptest.NewRequest(http.MethodPost, "/rooms/r1/photos", &mbNoBed)
	req.Header.Set("Content-Type", mwNoBed.FormDataContentType())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("POST photos multipart without bed_type_id got %d, want 400", w.Code)
	}

	// Multipart upload via AddPhotos with bed_type_id -> 201
	var mb bytes.Buffer
	mw := multipart.NewWriter(&mb)
	_ = mw.WriteField("bed_type_id", "bed-king")
	fw, _ := mw.CreateFormFile("photos", "photo1.png")
	_, _ = fw.Write([]byte("png-data"))
	_ = mw.Close()
	req = httptest.NewRequest(http.MethodPost, "/rooms/r1/photos", &mb)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("POST photos multipart got %d, want 201: %s", w.Code, w.Body.String())
	}

	// SetPrimaryPhoto & DeletePhoto & Delete room
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/rooms/r1/photos/p1/primary", nil))
	if w.Code != http.StatusOK {
		t.Errorf("PATCH primary photo got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/rooms/r1/photos/p1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("DELETE photo got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/rooms/r1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("DELETE /rooms/r1 got %d, want 200", w.Code)
	}
}

func TestRoomRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewRoomRepository(db)
	rCols := []string{"id", "code", "name", "category_id", "type_id", "status", "is_active", "created_at", "updated_at"}
	now := time.Now()

	// GetAll, GetById, GetLastRoom, FilerByCategory, FilterByType
	state.QueueResult(rCols, [][]driver.Value{{"r1", "001", "Room 1", "c1", "t1", "active", true, now, now}})
	if list, err := repo.GetAll(); err != nil || len(list) != 1 {
		t.Fatalf("GetAll = (%v, %v), want 1", list, err)
	}
	state.Reset()
	state.QueueResult(rCols, [][]driver.Value{{"r1", "001", "Room 1", "c1", "t1", "active", true, now, now}})
	if rm, err := repo.GetById("r1"); err != nil || rm.Id != "r1" {
		t.Fatalf("GetById = (%v, %v), want r1", rm, err)
	}
	state.Reset()
	state.QueueResult(rCols, [][]driver.Value{{"r1", "001", "Room 1", "c1", "t1", "active", true, now, now}})
	if rm, err := repo.GetLastRoom(); err != nil || rm == nil {
		t.Fatalf("GetLastRoom = (%v, %v), want non-nil", rm, err)
	}
	state.Reset()
	state.SetError(gorm.ErrRecordNotFound)
	if rm, err := repo.GetLastRoom(); err != nil || rm != nil {
		t.Fatalf("GetLastRoom empty = (%v, %v), want nil, nil", rm, err)
	}
	state.Reset()
	state.QueueResult(rCols, [][]driver.Value{{"r1", "001", "Room 1", "c1", "t1", "active", true, now, now}})
	if list, err := repo.FilerByCategory("c1"); err != nil || len(list) != 1 {
		t.Fatalf("FilerByCategory = (%v, %v), want 1", list, err)
	}
	state.Reset()
	state.QueueResult(rCols, [][]driver.Value{{"r1", "001", "Room 1", "c1", "t1", "active", true, now, now}})
	if list, err := repo.FilterByType("t1"); err != nil || len(list) != 1 {
		t.Fatalf("FilterByType = (%v, %v), want 1", list, err)
	}

	// Filter with occupied room and Indonesian alias "tersedia"
	state.Reset()
	state.QueueResult(rCols, [][]driver.Value{
		{"r1", "001", "Room 1", "c1", "t1", "active", true, now, now},
		{"r2", "002", "Room 2", "c1", "t1", "", true, now, now},
	})
	state.QueueResult([]string{"id", "name"}, nil) // categories preload
	state.QueueResult([]string{"id", "name"}, nil) // types preload
	state.QueueResult([]string{"room_id", "facility_id"}, nil)
	state.QueueResult([]string{"id", "room_id"}, nil)
	state.QueueResult([]string{"room_id"}, [][]driver.Value{{"r1"}})
	filtered, err := repo.Filter("active", "tersedia", time.Time{}, time.Time{})
	if err != nil || len(filtered) != 1 || filtered[0].Id != "r2" {
		t.Fatalf("Filter = (%+v, %v), want [r2]", filtered, err)
	}

	// Create, Update, Delete, UpdateStatus
	state.Reset()
	if err := repo.Create(&Room{Id: "r3", Name: "Room 3"}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if err := repo.Update(&Room{Name: "Room 3B"}, "r3"); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if err := repo.UpdateStatus("r3", RoomStatusDirty); err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}
	if err := repo.Delete("r3"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Offer helpers
	state.Reset()
	state.QueueResult([]string{"id", "code"}, [][]driver.Value{{"o1", "PROMO"}})
	if o, err := repo.GetOfferByCode("PROMO"); err != nil || o.Code != "PROMO" {
		t.Fatalf("GetOfferByCode = (%v, %v), want PROMO", o, err)
	}
	state.Reset()
	state.QueueResult([]string{"count"}, [][]driver.Value{{int64(2)}})
	if cnt, err := repo.CountRoomsWithOfferCode("PROMO", "r1"); err != nil || cnt != 2 {
		t.Fatalf("CountRoomsWithOfferCode = (%d, %v), want 2", cnt, err)
	}
	state.Reset()
	if err := repo.DecrementOfferQuota("PROMO"); err != nil {
		t.Fatalf("DecrementOfferQuota failed: %v", err)
	}
	if err := repo.IncrementOfferQuota("PROMO"); err != nil {
		t.Fatalf("IncrementOfferQuota failed: %v", err)
	}

	// Master data helpers
	state.Reset()
	state.QueueResult([]string{"id", "name", "base_rate", "weekend_rate"}, [][]driver.Value{{"rr1", "Rate", int64(100), int64(120)}})
	if rr, err := repo.GetRoomRateById("rr1"); err != nil || rr.Id != "rr1" {
		t.Fatalf("GetRoomRateById = (%v, %v), want rr1", rr, err)
	}
	state.Reset()
	state.QueueResult([]string{"id", "name"}, [][]driver.Value{{"c1", "Cat"}})
	if cat, err := repo.GetCategoryById("c1"); err != nil || cat.Id != "c1" {
		t.Fatalf("GetCategoryById = (%v, %v), want c1", cat, err)
	}
	state.Reset()
	state.QueueResult([]string{"id", "name"}, [][]driver.Value{{"t1", "Type"}})
	if tp, err := repo.GetTypeById("t1"); err != nil || tp.Id != "t1" {
		t.Fatalf("GetTypeById = (%v, %v), want t1", tp, err)
	}

	// Facilities & Photos
	state.Reset()
	state.QueueResult([]string{"room_id", "facility_id"}, [][]driver.Value{{"r1", "f1"}})
	if facs, err := repo.GetFacilities("r1"); err != nil || len(facs) != 1 {
		t.Fatalf("GetFacilities = (%v, %v), want 1", facs, err)
	}
	state.Reset()
	if err := repo.SyncFacilities("r1", []string{"f1", "f1", " ", "f2"}); err != nil {
		t.Fatalf("SyncFacilities failed: %v", err)
	}
	state.Reset()
	state.QueueResult([]string{"id", "room_id", "bed_type_id", "image_url", "is_primary", "sort_order"}, [][]driver.Value{{"p1", "r1", "bt1", "img.jpg", true, int64(0)}})
	state.QueueResult([]string{"id", "name", "slug", "is_active"}, [][]driver.Value{{"bt1", "Double Bed", "double-bed", true}})
	if photos, err := repo.GetPhotos("r1"); err != nil || len(photos) != 1 || photos[0].BedType == nil || photos[0].BedType.Name != "Double Bed" {
		t.Fatalf("GetPhotos = (%+v, %v), want 1 photo with preloaded BedType 'Double Bed'", photos, err)
	}
	state.Reset()
	if err := repo.AddPhotos("r1", nil); err != nil {
		t.Fatalf("AddPhotos empty failed: %v", err)
	}
	if err := repo.AddPhotos("r1", []RoomPhoto{{Id: "p1", RoomId: "r1", ImageUrl: "img.jpg", IsPrimary: true}}); err != nil {
		t.Fatalf("AddPhotos failed: %v", err)
	}
	state.Reset()
	state.QueueResult([]string{"id", "room_id", "image_url", "is_primary", "sort_order"}, [][]driver.Value{{"p1", "r1", "img.jpg", true, int64(0)}})
	state.QueueResult([]string{"id", "room_id", "image_url", "is_primary", "sort_order"}, [][]driver.Value{{"p2", "r1", "img2.jpg", false, int64(1)}})
	if err := repo.DeletePhoto("r1", "p1"); err != nil {
		t.Fatalf("DeletePhoto failed: %v", err)
	}
	state.Reset()
	state.QueueResult([]string{"id", "room_id", "image_url", "is_primary", "sort_order"}, [][]driver.Value{{"p2", "r1", "img2.jpg", false, int64(1)}})
	if err := repo.SetPrimaryPhoto("r1", "p2"); err != nil {
		t.Fatalf("SetPrimaryPhoto failed: %v", err)
	}

	// Error path check
	state.SetError(errors.New("db fail"))
	if _, err := repo.GetAll(); err == nil {
		t.Error("expected GetAll error")
	}
	if _, err := repo.GetById("x"); err == nil {
		t.Error("expected GetById error")
	}
}
