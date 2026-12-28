package category

import (
	"bytes"
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type mockCategoryRepo struct {
	categories        map[string]*Category
	reservationCounts map[string]int64
	getAllErr         error
	getByIdErr        error
	getSlugErr        error
	storeErr          error
	updateErr         error
	deleteErr         error
	countErr          error
}

func newMockCategoryRepo() *mockCategoryRepo {
	return &mockCategoryRepo{
		categories:        make(map[string]*Category),
		reservationCounts: make(map[string]int64),
	}
}

func (m *mockCategoryRepo) GetReservationCountsByCategory() (map[string]int64, error) {
	if m.countErr != nil {
		return nil, m.countErr
	}
	return m.reservationCounts, nil
}

func (m *mockCategoryRepo) GetAll() ([]Category, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}
	out := make([]Category, 0, len(m.categories))
	for _, c := range m.categories {
		out = append(out, *c)
	}
	return out, nil
}

func (m *mockCategoryRepo) Store(cat *Category) error {
	if m.storeErr != nil {
		return m.storeErr
	}
	m.categories[cat.Id] = cat
	return nil
}

func (m *mockCategoryRepo) Update(id string, cat *Category) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	m.categories[id] = cat
	return nil
}

func (m *mockCategoryRepo) Delete(id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.categories, id)
	return nil
}

func (m *mockCategoryRepo) GetById(id string) (*Category, error) {
	if m.getByIdErr != nil {
		return nil, m.getByIdErr
	}
	c, ok := m.categories[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *c
	return &cp, nil
}

func (m *mockCategoryRepo) GetBySlug(slug string) (*Category, error) {
	if m.getSlugErr != nil {
		return nil, m.getSlugErr
	}
	for _, c := range m.categories {
		if c.Slug == slug {
			cp := *c
			return &cp, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func setupCategoryRouter(h *categoryHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/categories", h.GetAll)
	r.GET("/categories/popular", h.GetPopular)
	r.GET("/categories/:id", h.GetById)
	r.GET("/categories/slug/:slug", h.GetBySlug)
	r.POST("/categories", h.Create)
	r.PUT("/categories/:id", h.Update)
	r.DELETE("/categories/:id", h.Delete)
	return r
}

func TestCategoryService(t *testing.T) {
	repo := newMockCategoryRepo()
	svc := NewCategoryService(repo)

	// Create
	if err := svc.Create(&dto.CreateCategoryRequest{Name: "Deluxe Suite"}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	all, err := svc.FindAll()
	if err != nil || len(all) != 1 {
		t.Fatalf("FindAll = (%v, %v), want 1 item", all, err)
	}
	catID := all[0].Id
	if all[0].Slug != "deluxe-suite" {
		t.Errorf("expected slug 'deluxe-suite', got %q", all[0].Slug)
	}

	// FindById & FindBySlug
	got, err := svc.FindById(catID)
	if err != nil || got.Name != "Deluxe Suite" {
		t.Fatalf("FindById failed: (%v, %v)", got, err)
	}
	gotSlug, err := svc.FindBySlug("deluxe-suite")
	if err != nil || gotSlug.Id != catID {
		t.Fatalf("FindBySlug failed: (%v, %v)", gotSlug, err)
	}

	// Update
	if err := svc.Update(catID, &dto.UpdateCategoryRequest{Name: "Grand Deluxe"}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	updated, _ := svc.FindById(catID)
	if updated.Name != "Grand Deluxe" || updated.Slug != "grand-deluxe" {
		t.Errorf("unexpected updated category: %+v", updated)
	}

	// Delete
	if err := svc.Delete(catID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Error cases
	repoErr := newMockCategoryRepo()
	repoErr.getAllErr = errors.New("db error")
	repoErr.getByIdErr = errors.New("not found")
	repoErr.getSlugErr = errors.New("not found")
	repoErr.storeErr = errors.New("insert error")
	repoErr.updateErr = errors.New("update error")
	repoErr.deleteErr = errors.New("delete error")
	svcErr := NewCategoryService(repoErr)

	if _, err := svcErr.FindAll(); err == nil {
		t.Error("expected FindAll error")
	}
	if _, err := svcErr.FindById("x"); err == nil {
		t.Error("expected FindById error")
	}
	if _, err := svcErr.FindBySlug("x"); err == nil {
		t.Error("expected FindBySlug error")
	}
	if err := svcErr.Create(&dto.CreateCategoryRequest{Name: "A"}); err == nil {
		t.Error("expected Create error")
	}
	if err := svcErr.Update("x", &dto.UpdateCategoryRequest{Name: "A"}); err == nil {
		t.Error("expected Update error when GetById fails")
	}
	repoErr.getByIdErr = nil
	repoErr.categories["x"] = &Category{Id: "x", Name: "Old"}
	if err := svcErr.Update("x", &dto.UpdateCategoryRequest{Name: "New"}); err == nil {
		t.Error("expected Update error when repo Update fails")
	}
	if err := svcErr.Delete("x"); err == nil {
		t.Error("expected Delete error")
	}
}

func TestCategoryHandler(t *testing.T) {
	repo := newMockCategoryRepo()
	repo.categories["cat-1"] = &Category{Id: "cat-1", Name: "Deluxe", Slug: "deluxe", CreatedAt: time.Now()}
	svc := NewCategoryService(repo)
	h := NewCategoryHandler(svc)
	r := setupCategoryRouter(h)

	// GetAll OK
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/categories", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetAll got %d, want 200", w.Code)
	}

	// GetById OK & 404
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/categories/cat-1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetById got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/categories/missing", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("GetById missing got %d, want 404", w.Code)
	}

	// Direct call with empty id / slug param
	w = httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	h.GetById(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("GetById empty id got %d, want 400", w.Code)
	}
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	h.GetBySlug(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("GetBySlug empty slug got %d, want 400", w.Code)
	}
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	h.Update(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Update empty id got %d, want 400", w.Code)
	}
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	h.Delete(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Delete empty id got %d, want 400", w.Code)
	}

	// GetBySlug OK & 404
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/categories/slug/deluxe", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetBySlug got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/categories/slug/unknown", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("GetBySlug unknown got %d, want 404", w.Code)
	}

	// Create OK & invalid JSON
	body, _ := json.Marshal(dto.CreateCategoryRequest{Name: "Suite"})
	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("Create got %d, want 201", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Create invalid json got %d, want 400", w.Code)
	}

	// Update OK, invalid JSON, service error
	ubody, _ := json.Marshal(dto.UpdateCategoryRequest{Name: "Updated"})
	req = httptest.NewRequest(http.MethodPut, "/categories/cat-1", bytes.NewReader(ubody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("Update got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/categories/cat-1", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Update invalid json got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/categories/missing", bytes.NewReader(ubody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Update missing got %d, want 400", w.Code)
	}

	// Delete OK
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/categories/cat-1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("Delete got %d, want 200", w.Code)
	}

	// Handler errors from repo
	repo.getAllErr = errors.New("boom")
	repo.storeErr = errors.New("boom")
	repo.deleteErr = errors.New("boom")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/categories", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("GetAll err got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Create err got %d, want 400", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/categories/cat-1", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("Delete err got %d, want 400", w.Code)
	}
}

func TestCategoryRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewCategoryRepository(db)
	cols := []string{"id", "name", "slug", "created_at", "is_deleted"}
	now := time.Now()

	// GetAll OK & error
	state.QueueResult(cols, [][]driver.Value{{"c1", "Deluxe", "deluxe", now, false}})
	state.QueueResult([]string{"id", "category_id"}, nil)
	list, err := repo.GetAll()
	if err != nil || len(list) != 1 {
		t.Fatalf("GetAll = (%v, %v), want 1", list, err)
	}
	state.Reset()
	state.SetError(errors.New("db fail"))
	if _, err := repo.GetAll(); err == nil {
		t.Error("expected GetAll error")
	}

	// GetById OK & error
	state.Reset()
	state.QueueResult(cols, [][]driver.Value{{"c1", "Deluxe", "deluxe", now, false}})
	state.QueueResult([]string{"id", "category_id"}, nil)
	cat, err := repo.GetById("c1")
	if err != nil || cat.Id != "c1" {
		t.Fatalf("GetById = (%v, %v), want c1", cat, err)
	}
	state.Reset()
	state.SetError(gorm.ErrRecordNotFound)
	if _, err := repo.GetById("missing"); err == nil {
		t.Error("expected GetById error")
	}

	// GetBySlug OK & error
	state.Reset()
	state.QueueResult(cols, [][]driver.Value{{"c1", "Deluxe", "deluxe", now, false}})
	state.QueueResult([]string{"id", "category_id"}, nil)
	cat, err = repo.GetBySlug("deluxe")
	if err != nil || cat.Slug != "deluxe" {
		t.Fatalf("GetBySlug = (%v, %v), want deluxe", cat, err)
	}
	state.Reset()
	state.SetError(gorm.ErrRecordNotFound)
	if _, err := repo.GetBySlug("missing"); err == nil {
		t.Error("expected GetBySlug error")
	}

	// Store, Update, Delete
	state.Reset()
	if err := repo.Store(&Category{Id: "c2", Name: "Suite", Slug: "suite"}); err != nil {
		t.Fatalf("Store failed: %v", err)
	}
	if err := repo.Update("c2", &Category{Name: "Suite 2"}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if err := repo.Delete("c2"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	state.SetError(errors.New("exec fail"))
	if err := repo.Store(&Category{Id: "c3"}); err == nil {
		t.Error("expected Store error")
	}
	if err := repo.Update("c3", &Category{Name: "x"}); err == nil {
		t.Error("expected Update error")
	}
	if err := repo.Delete("c3"); err == nil {
		t.Error("expected Delete error")
	}
}

func TestCategorySizeField(t *testing.T) {
	repo := newMockCategoryRepo()
	svc := NewCategoryService(repo)
	h := NewCategoryHandler(svc)
	r := setupCategoryRouter(h)

	// Reject negative size on Create
	if err := svc.Create(&dto.CreateCategoryRequest{Name: "Bad", Size: -1}); err == nil {
		t.Fatal("expected error for negative size on Create")
	}

	// Create via handler with integer size
	body, _ := json.Marshal(dto.CreateCategoryRequest{Name: "Window Room", Size: 24})
	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	list, err := svc.FindAll()
	if err != nil || len(list) != 1 {
		t.Fatalf("expected 1 category, got %d (err=%v)", len(list), err)
	}
	if list[0].Size != 24 {
		t.Fatalf("expected Size=24, got %d", list[0].Size)
	}

	// Reject negative size on Update
	if err := svc.Update(list[0].Id, &dto.UpdateCategoryRequest{Name: "Window Room", Size: -5}); err == nil {
		t.Fatal("expected error for negative size on Update")
	}

	// Update size to new integer value and back to 0
	if err := svc.Update(list[0].Id, &dto.UpdateCategoryRequest{Name: "Window Room", Size: 32}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	got, _ := svc.FindById(list[0].Id)
	if got.Size != 32 {
		t.Fatalf("expected Size=32, got %d", got.Size)
	}
	if err := svc.Update(list[0].Id, &dto.UpdateCategoryRequest{Name: "Window Room", Size: 0}); err != nil {
		t.Fatalf("Update to 0 failed: %v", err)
	}
	got, _ = svc.FindById(list[0].Id)
	if got.Size != 0 {
		t.Fatalf("expected Size=0, got %d", got.Size)
	}
}

func TestCategoryReservationCounts(t *testing.T) {
	repo := newMockCategoryRepo()
	repo.categories["cat-std"] = &Category{Id: "cat-std", Name: "Standard", Slug: "standard"}
	repo.categories["cat-sup"] = &Category{Id: "cat-sup", Name: "Superior", Slug: "superior"}
	repo.categories["cat-con"] = &Category{Id: "cat-con", Name: "Connecting", Slug: "connecting"}
	repo.reservationCounts = map[string]int64{
		"cat-std": 7,
		"cat-sup": 12,
		"cat-con": 3,
	}

	svc := NewCategoryService(repo)
	h := NewCategoryHandler(svc)
	r := setupCategoryRouter(h)

	// /categories/popular returns categories sorted by reservation_count descending
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/categories/popular", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GetPopular got %d, want 200: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool       `json:"success"`
		Data    []Category `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal popular response: %v", err)
	}
	if len(resp.Data) != 3 {
		t.Fatalf("expected 3 categories, got %d", len(resp.Data))
	}
	if resp.Data[0].Id != "cat-sup" || resp.Data[0].ReservationCount != 12 {
		t.Errorf("expected Superior first with count=12, got %+v", resp.Data[0])
	}
	if resp.Data[1].Id != "cat-std" || resp.Data[1].ReservationCount != 7 {
		t.Errorf("expected Standard second with count=7, got %+v", resp.Data[1])
	}
	if resp.Data[2].Id != "cat-con" || resp.Data[2].ReservationCount != 3 {
		t.Errorf("expected Connecting third with count=3, got %+v", resp.Data[2])
	}

	// Single category lookup also includes reservation_count
	sup, err := svc.FindBySlug("superior")
	if err != nil || sup.ReservationCount != 12 {
		t.Errorf("FindBySlug superior unexpected: %+v err=%v", sup, err)
	}
	std, err := svc.FindById("cat-std")
	if err != nil || std.ReservationCount != 7 {
		t.Errorf("FindById standard unexpected: %+v err=%v", std, err)
	}

	// Repository SQL query test
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	realRepo := NewCategoryRepository(db)
	state.QueueResult([]string{"category_id", "reservation_count"}, [][]driver.Value{
		{"cat-sup", int64(12)},
		{"cat-std", int64(7)},
	})
	counts, err := realRepo.GetReservationCountsByCategory()
	if err != nil {
		t.Fatalf("GetReservationCountsByCategory failed: %v", err)
	}
	if counts["cat-sup"] != 12 || counts["cat-std"] != 7 {
		t.Errorf("unexpected counts map: %+v", counts)
	}
}
