package rate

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

type mockRateRepo struct {
	rates     map[string]*RoomRate
	getAllErr error
	getErr    error
	statusErr error
	createErr error
	updateErr error
	deleteErr error
}

func newMockRateRepo() *mockRateRepo {
	return &mockRateRepo{rates: make(map[string]*RoomRate)}
}

func (m *mockRateRepo) GetAll() ([]RoomRate, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}
	out := make([]RoomRate, 0, len(m.rates))
	for _, r := range m.rates {
		out = append(out, *r)
	}
	return out, nil
}

func (m *mockRateRepo) GetById(id string) (*RoomRate, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	r, ok := m.rates[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *r
	return &cp, nil
}

func (m *mockRateRepo) Create(rr *RoomRate) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.rates[rr.Id] = rr
	return nil
}

func (m *mockRateRepo) Update(rr *RoomRate, id string) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	m.rates[id] = rr
	return nil
}

func (m *mockRateRepo) Delete(id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.rates, id)
	return nil
}

func (m *mockRateRepo) GetByStatus(status bool) ([]RoomRate, error) {
	if m.statusErr != nil {
		return nil, m.statusErr
	}
	var out []RoomRate
	for _, r := range m.rates {
		if r.IsActive == status {
			out = append(out, *r)
		}
	}
	return out, nil
}

func setupRateRouter(h *rateHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/rates", h.GetAll)
	r.GET("/rates/status", h.GetByStatus)
	r.GET("/rates/:id", h.GetById)
	r.POST("/rates", h.Create)
	r.POST("/rates/store", h.Store)
	r.PUT("/rates/:id", h.Update)
	r.PATCH("/rates/:id/status", h.UpdateStatus)
	r.DELETE("/rates/:id", h.Delete)
	return r
}

func TestRateService(t *testing.T) {
	repo := newMockRateRepo()
	svc := NewRateService(repo)

	neg := -10
	low := 100
	high := 200
	active := true

	// Create validation errors
	if err := svc.Create(&dto.CreateRoomRateRequest{Name: "Bad", TypeId: "t1", WindowType: "window", BaseRate: 100, WeekendRate: 120}); err == nil {
		t.Error("expected missing category_id error")
	}
	if err := svc.Create(&dto.CreateRoomRateRequest{Name: "Bad", CategoryId: "c1", WindowType: "window", BaseRate: 100, WeekendRate: 120}); err == nil {
		t.Error("expected missing type_id error")
	}
	if err := svc.Create(&dto.CreateRoomRateRequest{Name: "Bad", CategoryId: "c1", TypeId: "t1", WindowType: "", BaseRate: 100, WeekendRate: 120}); err == nil {
		t.Error("expected missing window_type error")
	}
	if err := svc.Create(&dto.CreateRoomRateRequest{Name: "Bad", CategoryId: "c1", TypeId: "t1", WindowType: "balcony", BaseRate: 100, WeekendRate: 120}); err == nil {
		t.Error("expected invalid window_type error")
	}
	if err := svc.Create(&dto.CreateRoomRateRequest{Name: "Bad", CategoryId: "c1", TypeId: "t1", WindowType: "window", BaseRate: -1, WeekendRate: 100}); err == nil {
		t.Error("expected negative base rate error")
	}
	if err := svc.Create(&dto.CreateRoomRateRequest{Name: "Bad", CategoryId: "c1", TypeId: "t1", WindowType: "window", BaseRate: 100, WeekendRate: 120, MinPredictionRate: &neg}); err == nil {
		t.Error("expected negative min prediction error")
	}
	if err := svc.Create(&dto.CreateRoomRateRequest{Name: "Bad", CategoryId: "c1", TypeId: "t1", WindowType: "window", BaseRate: 100, WeekendRate: 120, MaxPredictionRate: &neg}); err == nil {
		t.Error("expected negative max prediction error")
	}
	if err := svc.Create(&dto.CreateRoomRateRequest{Name: "Bad", CategoryId: "c1", TypeId: "t1", WindowType: "window", BaseRate: 100, WeekendRate: 120, MinPredictionRate: &high, MaxPredictionRate: &low}); err == nil {
		t.Error("expected min > max error")
	}

	// Create happy path (also tests friendly window_type normalization)
	if err := svc.Create(&dto.CreateRoomRateRequest{
		Name:              "Standard",
		CategoryId:        "c1",
		TypeId:            "t1",
		WindowType:        "Window Room",
		BaseRate:          500000,
		WeekendRate:       600000,
		MinPredictionRate: &low,
		MaxPredictionRate: &high,
		IsActive:          &active,
	}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	all, err := svc.FindAll()
	if err != nil || len(all) != 1 {
		t.Fatalf("FindAll = (%v, %v), want 1", all, err)
	}
	if all[0].CategoryId != "c1" || all[0].TypeId != "t1" || all[0].WindowType != "window" {
		t.Fatalf("unexpected room options on created rate: %+v", all[0])
	}
	id := all[0].Id

	// GetById & GetByStatus
	got, err := svc.GetById(id)
	if err != nil || got.Name != "Standard" {
		t.Fatalf("GetById failed: (%v, %v)", got, err)
	}
	byStatus, err := svc.GetByStatus(true)
	if err != nil || len(byStatus) != 1 {
		t.Fatalf("GetByStatus(true) = (%v, %v), want 1", byStatus, err)
	}

	// Update happy path & validation errors
	inactive := false
	if err := svc.Update(id, &dto.UpdateRoomRateRequest{
		Name:              "Premium",
		CategoryId:        "c2",
		TypeId:            "t2",
		WindowType:        "Non-Window Room",
		BaseRate:          700000,
		WeekendRate:       800000,
		MinPredictionRate: &low,
		MaxPredictionRate: &high,
		IsActive:          &inactive,
	}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated, _ := svc.GetById(id); updated.CategoryId != "c2" || updated.TypeId != "t2" || updated.WindowType != "no_window" {
		t.Fatalf("unexpected updated room options: %+v", updated)
	}
	if err := svc.Update(id, &dto.UpdateRoomRateRequest{WindowType: "invalid"}); err == nil {
		t.Error("expected update invalid window_type error")
	}
	if err := svc.Update(id, &dto.UpdateRoomRateRequest{MinPredictionRate: &neg}); err == nil {
		t.Error("expected update negative min error")
	}
	if err := svc.Update(id, &dto.UpdateRoomRateRequest{MaxPredictionRate: &neg}); err == nil {
		t.Error("expected update negative max error")
	}
	if err := svc.Update(id, &dto.UpdateRoomRateRequest{MinPredictionRate: &high, MaxPredictionRate: &low}); err == nil {
		t.Error("expected update min > max error")
	}
	if err := svc.Update("missing", &dto.UpdateRoomRateRequest{Name: "X"}); err == nil {
		t.Error("expected update missing error")
	}

	// UpdateStatus
	if err := svc.UpdateStatus(id, true); err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}
	if err := svc.UpdateStatus("missing", true); err == nil {
		t.Error("expected UpdateStatus missing error")
	}

	// Delete
	if err := svc.Delete("missing"); err == nil {
		t.Error("expected Delete missing error")
	}
	if err := svc.Delete(id); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Repo error propagation
	repo.getAllErr = errors.New("db fail")
	repo.getErr = errors.New("db fail")
	repo.createErr = errors.New("db fail")
	if _, err := svc.FindAll(); err == nil {
		t.Error("expected FindAll error")
	}
	if _, err := svc.GetById("x"); err == nil {
		t.Error("expected GetById error")
	}
	if err := svc.Create(&dto.CreateRoomRateRequest{Name: "A", CategoryId: "c1", TypeId: "t1", WindowType: "window", BaseRate: 10, WeekendRate: 20}); err == nil {
		t.Error("expected Create error")
	}
}

func TestRateHandler(t *testing.T) {
	repo := newMockRateRepo()
	repo.rates["r1"] = &RoomRate{Id: "r1", Name: "Rate 1", BaseRate: 500000, WeekendRate: 600000, IsActive: true}
	svc := NewRateService(repo)
	if NewRommRateHandler(svc) == nil {
		t.Fatal("expected NewRommRateHandler non-nil")
	}
	h := NewRoomRateHandler(svc)
	r := setupRateRouter(h)

	// GetAll OK & err
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/rates", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetAll got %d, want 200", w.Code)
	}
	repo.getAllErr = errors.New("boom")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/rates", nil))
	if w.Code != http.StatusInternalServerError {
		t.Errorf("GetAll err got %d, want 500", w.Code)
	}
	repo.getAllErr = nil

	// GetById OK & 404
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/rates/r1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetById got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/rates/missing", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("GetById missing got %d, want 404", w.Code)
	}

	// GetByStatus OK & err
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/rates/status?is_active=true", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetByStatus got %d, want 200", w.Code)
	}
	repo.statusErr = errors.New("boom")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/rates/status?is_active=true", nil))
	if w.Code != http.StatusInternalServerError {
		t.Errorf("GetByStatus err got %d, want 500", w.Code)
	}
	repo.statusErr = nil

	// Create & Store OK, bad JSON, service error
	body, _ := json.Marshal(dto.CreateRoomRateRequest{Name: "Rate 2", CategoryId: "c1", TypeId: "t1", WindowType: "window", BaseRate: 400000, WeekendRate: 450000})
	req := httptest.NewRequest(http.MethodPost, "/rates", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("Create got %d, want 201", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/rates/store", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("Store got %d, want 201", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/rates", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Create bad json got %d, want 400", w.Code)
	}
	badBody, _ := json.Marshal(dto.CreateRoomRateRequest{Name: "Neg", CategoryId: "c1", TypeId: "t1", WindowType: "window", BaseRate: -5, WeekendRate: 10})
	req = httptest.NewRequest(http.MethodPost, "/rates", bytes.NewReader(badBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Create negative got %d, want 400", w.Code)
	}

	// Update OK, bad JSON, service error
	ubody, _ := json.Marshal(dto.UpdateRoomRateRequest{Name: "Updated", BaseRate: 550000})
	req = httptest.NewRequest(http.MethodPut, "/rates/r1", bytes.NewReader(ubody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("Update got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/rates/r1", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Update bad json got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/rates/missing", bytes.NewReader(ubody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Update missing got %d, want 400", w.Code)
	}

	// UpdateStatus OK, bad JSON, service error
	req = httptest.NewRequest(http.MethodPatch, "/rates/r1/status", bytes.NewBufferString(`{"is_active":false}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("UpdateStatus got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPatch, "/rates/r1/status", bytes.NewBufferString(`{bad`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("UpdateStatus bad json got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPatch, "/rates/missing/status", bytes.NewBufferString(`{"is_active":true}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("UpdateStatus missing got %d, want 400", w.Code)
	}

	// Delete OK & error
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/rates/missing", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("Delete missing got %d, want 400", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/rates/r1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("Delete got %d, want 200", w.Code)
	}
}

func TestRateRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewRateRepository(db)
	cols := []string{"id", "name", "base_rate", "weekend_rate", "is_active", "created_at", "updated_at"}
	now := time.Now()

	// GetAll OK & err
	state.QueueResult(cols, [][]driver.Value{{"r1", "Standard", int64(500000), int64(600000), true, now, now}})
	list, err := repo.GetAll()
	if err != nil || len(list) != 1 {
		t.Fatalf("GetAll = (%v, %v), want 1", list, err)
	}
	state.SetError(errors.New("db fail"))
	if _, err := repo.GetAll(); err == nil {
		t.Error("expected GetAll error")
	}

	// GetById OK & err
	state.Reset()
	state.QueueResult(cols, [][]driver.Value{{"r1", "Standard", int64(500000), int64(600000), true, now, now}})
	rr, err := repo.GetById("r1")
	if err != nil || rr.Id != "r1" {
		t.Fatalf("GetById = (%v, %v), want r1", rr, err)
	}
	state.SetError(gorm.ErrRecordNotFound)
	if _, err := repo.GetById("missing"); err == nil {
		t.Error("expected GetById error")
	}

	// GetByStatus OK & err
	state.Reset()
	state.QueueResult(cols, [][]driver.Value{{"r1", "Standard", int64(500000), int64(600000), true, now, now}})
	byStatus, err := repo.GetByStatus(true)
	if err != nil || len(byStatus) != 1 {
		t.Fatalf("GetByStatus = (%v, %v), want 1", byStatus, err)
	}
	state.SetError(errors.New("db fail"))
	if _, err := repo.GetByStatus(true); err == nil {
		t.Error("expected GetByStatus error")
	}

	// Create, Update, Delete
	state.Reset()
	if err := repo.Create(&RoomRate{Id: "r2", Name: "Promo", BaseRate: 300000, WeekendRate: 350000}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if err := repo.Update(&RoomRate{Name: "Promo 2", BaseRate: 310000, WeekendRate: 360000}, "r2"); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if err := repo.Delete("r2"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	state.SetError(errors.New("exec fail"))
	if err := repo.Create(&RoomRate{Id: "r3"}); err == nil {
		t.Error("expected Create error")
	}
	if err := repo.Update(&RoomRate{Name: "x"}, "r3"); err == nil {
		t.Error("expected Update error")
	}
	if err := repo.Delete("r3"); err == nil {
		t.Error("expected Delete error")
	}
}
