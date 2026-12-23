package floor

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

type mockFloorRepo struct {
	floors    map[string]*Floor
	getAllErr error
	getErr    error
	createErr error
	updateErr error
	deleteErr error
}

func newMockFloorRepo() *mockFloorRepo {
	return &mockFloorRepo{floors: make(map[string]*Floor)}
}

func (m *mockFloorRepo) GetAll() ([]Floor, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}
	out := make([]Floor, 0, len(m.floors))
	for _, f := range m.floors {
		out = append(out, *f)
	}
	return out, nil
}

func (m *mockFloorRepo) GetById(id string) (*Floor, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	f, ok := m.floors[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *f
	return &cp, nil
}

func (m *mockFloorRepo) Create(fl *Floor) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.floors[fl.Id] = fl
	return nil
}

func (m *mockFloorRepo) Update(fl *Floor, id string) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	m.floors[id] = fl
	return nil
}

func (m *mockFloorRepo) Delete(id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.floors, id)
	return nil
}

func setupFloorRouter(h *floorHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/floors", h.GetAll)
	r.GET("/floors/:id", h.GetById)
	r.POST("/floors", h.Create)
	r.PUT("/floors/:id", h.Update)
	r.DELETE("/floors/:id", h.Delete)
	return r
}

func TestFloorService(t *testing.T) {
	repo := newMockFloorRepo()
	svc := NewFloorService(repo)

	// Create validation error
	if err := svc.Create(&dto.CreateFloorRequest{Name: "", FloorNumber: 1}); err == nil {
		t.Error("expected error when floor name is empty")
	}

	// Create happy path
	if err := svc.Create(&dto.CreateFloorRequest{Name: "Floor 1", FloorNumber: 1, Description: "Lobby"}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	all, err := svc.GetAll()
	if err != nil || len(all) != 1 {
		t.Fatalf("GetAll = (%v, %v), want 1", all, err)
	}
	id := all[0].Id

	// GetById
	fl, err := svc.GetById(id)
	if err != nil || fl.FloorNumber != 1 {
		t.Fatalf("GetById failed: (%v, %v)", fl, err)
	}

	// Update happy path & not found
	if err := svc.Update(id, &dto.UpdateFloorRequest{Name: "Floor 1A", FloorNumber: 2, Description: "Updated"}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	fl, _ = svc.GetById(id)
	if fl.Name != "Floor 1A" || fl.FloorNumber != 2 || fl.Description != "Updated" {
		t.Errorf("unexpected updated floor: %+v", fl)
	}
	if err := svc.Update("missing", &dto.UpdateFloorRequest{Name: "X"}); err == nil {
		t.Error("expected error when updating missing floor")
	}

	// Delete not found & happy path
	if err := svc.Delete("missing"); err == nil {
		t.Error("expected error when deleting missing floor")
	}
	if err := svc.Delete(id); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
}

func TestFloorHandler(t *testing.T) {
	repo := newMockFloorRepo()
	repo.floors["f1"] = &Floor{Id: "f1", Name: "Floor 1", FloorNumber: 1}
	svc := NewFloorService(repo)
	h := NewFloorHandler(svc)
	r := setupFloorRouter(h)

	// GetAll OK & err
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/floors", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetAll got %d, want 200", w.Code)
	}
	repo.getAllErr = errors.New("db err")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/floors", nil))
	if w.Code != http.StatusInternalServerError {
		t.Errorf("GetAll err got %d, want 500", w.Code)
	}
	repo.getAllErr = nil

	// GetById OK & 404
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/floors/f1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetById got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/floors/missing", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("GetById missing got %d, want 404", w.Code)
	}

	// Create OK, bad JSON, service error
	body, _ := json.Marshal(dto.CreateFloorRequest{Name: "Floor 2", FloorNumber: 2})
	req := httptest.NewRequest(http.MethodPost, "/floors", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("Create got %d, want 201", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/floors", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Create bad json got %d, want 400", w.Code)
	}
	repo.createErr = errors.New("create fail")
	req = httptest.NewRequest(http.MethodPost, "/floors", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Create svc err got %d, want 400", w.Code)
	}
	repo.createErr = nil

	// Update OK, bad JSON, service error
	ubody, _ := json.Marshal(dto.UpdateFloorRequest{Name: "Floor 1 Updated"})
	req = httptest.NewRequest(http.MethodPut, "/floors/f1", bytes.NewReader(ubody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("Update got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/floors/f1", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Update bad json got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/floors/missing", bytes.NewReader(ubody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Update missing got %d, want 400", w.Code)
	}

	// Delete OK & error
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/floors/missing", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("Delete missing got %d, want 400", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/floors/f1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("Delete got %d, want 200", w.Code)
	}
}

func TestFloorRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewFloorRepository(db)
	cols := []string{"id", "name", "floor_number", "description", "created_at", "updated_at"}
	now := time.Now()

	// GetAll OK & error
	state.QueueResult(cols, [][]driver.Value{{"f1", "Floor 1", int64(1), "Main", now, now}})
	list, err := repo.GetAll()
	if err != nil || len(list) != 1 {
		t.Fatalf("GetAll = (%v, %v), want 1", list, err)
	}
	state.SetError(errors.New("db fail"))
	if _, err := repo.GetAll(); err == nil {
		t.Error("expected GetAll error")
	}

	// GetById OK & error
	state.Reset()
	state.QueueResult(cols, [][]driver.Value{{"f1", "Floor 1", int64(1), "Main", now, now}})
	fl, err := repo.GetById("f1")
	if err != nil || fl.Id != "f1" {
		t.Fatalf("GetById = (%v, %v), want f1", fl, err)
	}
	state.SetError(gorm.ErrRecordNotFound)
	if _, err := repo.GetById("missing"); err == nil {
		t.Error("expected GetById error")
	}

	// Create, Update, Delete
	state.Reset()
	if err := repo.Create(&Floor{Id: "f2", Name: "Floor 2", FloorNumber: 2}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if err := repo.Update(&Floor{Name: "Floor 2B"}, "f2"); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if err := repo.Delete("f2"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	state.SetError(errors.New("exec fail"))
	if err := repo.Create(&Floor{Id: "f3"}); err == nil {
		t.Error("expected Create error")
	}
	if err := repo.Update(&Floor{Name: "x"}, "f3"); err == nil {
		t.Error("expected Update error")
	}
	if err := repo.Delete("f3"); err == nil {
		t.Error("expected Delete error")
	}
}
