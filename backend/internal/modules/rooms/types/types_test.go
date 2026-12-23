package types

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

type mockTypeRepo struct {
	types     map[string]*Types
	bedTypes  map[string]*BedType
	getAllErr error
	getErr    error
	createErr error
	updateErr error
	deleteErr error
	searchErr error
	btAllErr  error
	btGetErr  error
	btSlugErr error
	btCrErr   error
	btUpErr   error
	btDelErr  error
}

func newMockTypeRepo() *mockTypeRepo {
	return &mockTypeRepo{
		types:    make(map[string]*Types),
		bedTypes: make(map[string]*BedType),
	}
}

func (m *mockTypeRepo) GetAll() ([]Types, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}
	out := make([]Types, 0, len(m.types))
	for _, tp := range m.types {
		out = append(out, *tp)
	}
	return out, nil
}

func (m *mockTypeRepo) GetById(id string) (*Types, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	tp, ok := m.types[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *tp
	return &cp, nil
}

func (m *mockTypeRepo) Create(tp *Types) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.types[tp.Id] = tp
	return nil
}

func (m *mockTypeRepo) Update(id string, tp *Types) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	m.types[id] = tp
	return nil
}

func (m *mockTypeRepo) Delete(id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.types, id)
	return nil
}

func (m *mockTypeRepo) Search(query string) ([]Types, error) {
	if m.searchErr != nil {
		return nil, m.searchErr
	}
	return m.GetAll()
}

func (m *mockTypeRepo) GetAllBedTypes() ([]BedType, error) {
	if m.btAllErr != nil {
		return nil, m.btAllErr
	}
	out := make([]BedType, 0, len(m.bedTypes))
	for _, bt := range m.bedTypes {
		out = append(out, *bt)
	}
	return out, nil
}

func (m *mockTypeRepo) GetBedTypeById(id string) (*BedType, error) {
	if m.btGetErr != nil {
		return nil, m.btGetErr
	}
	bt, ok := m.bedTypes[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *bt
	return &cp, nil
}

func (m *mockTypeRepo) GetBedTypeBySlug(slug string) (*BedType, error) {
	if m.btSlugErr != nil {
		return nil, m.btSlugErr
	}
	for _, bt := range m.bedTypes {
		if bt.Slug == slug {
			cp := *bt
			return &cp, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockTypeRepo) CreateBedType(bt *BedType) error {
	if m.btCrErr != nil {
		return m.btCrErr
	}
	m.bedTypes[bt.Id] = bt
	return nil
}

func (m *mockTypeRepo) UpdateBedType(id string, bt *BedType) error {
	if m.btUpErr != nil {
		return m.btUpErr
	}
	m.bedTypes[id] = bt
	return nil
}

func (m *mockTypeRepo) DeleteBedType(id string) error {
	if m.btDelErr != nil {
		return m.btDelErr
	}
	delete(m.bedTypes, id)
	return nil
}

func setupTypeRouter(h *typeHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/types", h.GetAll)
	r.GET("/types/search", h.Search)
	r.GET("/types/:id", h.GetById)
	r.POST("/types", h.Store)
	r.PUT("/types/:id", h.Update)
	r.DELETE("/types/:id", h.Delete)

	r.GET("/bed-types", h.GetAllBedTypes)
	r.GET("/bed-types/:id", h.GetBedTypeById)
	r.POST("/bed-types", h.CreateBedType)
	r.PUT("/bed-types/:id", h.UpdateBedType)
	r.DELETE("/bed-types/:id", h.DeleteBedType)
	return r
}

func TestTypeServiceAndBedTypes(t *testing.T) {
	if got := Slugify("City View"); got != "city-view" {
		t.Fatalf("Slugify = %q, want city-view", got)
	}

	repo := newMockTypeRepo()
	svc := NewTypeService(repo)

	// Types validation & CRUD
	if err := svc.Create(&dto.CreateTypesRequest{Name: ""}); err == nil {
		t.Error("expected empty name error")
	}
	if err := svc.Create(&dto.CreateTypesRequest{Name: "City View"}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	all, err := svc.GetAll()
	if err != nil || len(all) != 1 {
		t.Fatalf("GetAll = (%v, %v), want 1", all, err)
	}
	tid := all[0].Id
	if _, err := svc.GetById(tid); err != nil {
		t.Fatalf("GetById failed: %v", err)
	}
	if _, err := svc.Search("City"); err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if err := svc.Update(tid, &dto.UpdateTypesRequest{Name: "Pool View"}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if err := svc.Update("missing", &dto.UpdateTypesRequest{Name: "X"}); err == nil {
		t.Error("expected Update missing error")
	}
	if err := svc.Delete(tid); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// BedTypes validation & CRUD
	if err := svc.CreateBedType(&dto.CreateBedTypeRequest{Name: "   "}); err == nil {
		t.Error("expected empty bed type name error")
	}
	inactive := false
	if err := svc.CreateBedType(&dto.CreateBedTypeRequest{Name: "King Bed", IsActive: &inactive}); err != nil {
		t.Fatalf("CreateBedType failed: %v", err)
	}
	if err := svc.CreateBedType(&dto.CreateBedTypeRequest{Name: "King Bed"}); err == nil {
		t.Error("expected duplicate slug error")
	}
	bts, err := svc.GetAllBedTypes()
	if err != nil || len(bts) != 1 {
		t.Fatalf("GetAllBedTypes = (%v, %v), want 1", bts, err)
	}
	btID := bts[0].Id
	if _, err := svc.GetBedTypeById(btID); err != nil {
		t.Fatalf("GetBedTypeById failed: %v", err)
	}
	active := true
	if err := svc.UpdateBedType(btID, &dto.UpdateBedTypeRequest{Name: "Super King", Slug: "super-king-custom", IsActive: &active}); err != nil {
		t.Fatalf("UpdateBedType failed: %v", err)
	}
	if err := svc.UpdateBedType(btID, &dto.UpdateBedTypeRequest{Name: "Super King 2"}); err != nil {
		t.Fatalf("UpdateBedType auto-slug failed: %v", err)
	}
	if err := svc.UpdateBedType("missing", &dto.UpdateBedTypeRequest{Name: "X"}); err == nil {
		t.Error("expected UpdateBedType missing error")
	}
	if err := svc.DeleteBedType("missing"); err == nil {
		t.Error("expected DeleteBedType missing error")
	}
	if err := svc.DeleteBedType(btID); err != nil {
		t.Fatalf("DeleteBedType failed: %v", err)
	}

	// SeedDefaultBedTypes with stub DB
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	state.SetResult([]string{"count"}, [][]driver.Value{{int64(0)}})
	SeedDefaultBedTypes(db)
	if len(state.Queries()) == 0 {
		t.Error("expected SeedDefaultBedTypes to execute queries")
	}
}

func TestTypeHandler(t *testing.T) {
	repo := newMockTypeRepo()
	repo.types["t1"] = &Types{Id: "t1", Name: "City View", Slug: "city-view"}
	repo.bedTypes["bt1"] = &BedType{Id: "bt1", Name: "King", Slug: "king", IsActive: true}
	svc := NewTypeService(repo)
	h := NewTypeHandler(svc)
	r := setupTypeRouter(h)

	// Types endpoints
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/types", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetAll got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/types/t1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetById got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/types/missing", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("GetById missing got %d, want 404", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/types/search?query=City", nil))
	if w.Code != http.StatusOK {
		t.Errorf("Search got %d, want 200", w.Code)
	}

	tb, _ := json.Marshal(dto.CreateTypesRequest{Name: "Garden View"})
	req := httptest.NewRequest(http.MethodPost, "/types", bytes.NewReader(tb))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("Store got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/types", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Store bad json got %d, want 400", w.Code)
	}

	ub, _ := json.Marshal(dto.UpdateTypesRequest{Name: "Ocean View"})
	req = httptest.NewRequest(http.MethodPut, "/types/t1", bytes.NewReader(ub))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("Update got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/types/t1", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Update bad json got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/types/missing", bytes.NewReader(ub))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Update missing got %d, want 400", w.Code)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/types/t1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("Delete got %d, want 200", w.Code)
	}

	// Types error cases
	repo.getAllErr = errors.New("err")
	repo.searchErr = errors.New("err")
	repo.createErr = errors.New("err")
	repo.deleteErr = errors.New("err")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/types", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("GetAll err got %d, want 400", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/types/search?query=x", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("Search err got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/types", bytes.NewReader(tb))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Store err got %d, want 400", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/types/t1", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("Delete err got %d, want 400", w.Code)
	}

	// BedTypes endpoints
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/bed-types", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetAllBedTypes got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/bed-types/bt1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetBedTypeById got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/bed-types/missing", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("GetBedTypeById missing got %d, want 404", w.Code)
	}

	btb, _ := json.Marshal(dto.CreateBedTypeRequest{Name: "Queen Bed"})
	req = httptest.NewRequest(http.MethodPost, "/bed-types", bytes.NewReader(btb))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("CreateBedType got %d, want 201", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/bed-types", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("CreateBedType bad json got %d, want 400", w.Code)
	}
	// Duplicate slug error
	req = httptest.NewRequest(http.MethodPost, "/bed-types", bytes.NewReader(btb))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("CreateBedType dup got %d, want 400", w.Code)
	}

	btu, _ := json.Marshal(dto.UpdateBedTypeRequest{Name: "King Updated"})
	req = httptest.NewRequest(http.MethodPut, "/bed-types/bt1", bytes.NewReader(btu))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("UpdateBedType got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/bed-types/bt1", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("UpdateBedType bad json got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/bed-types/missing", bytes.NewReader(btu))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("UpdateBedType missing got %d, want 400", w.Code)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/bed-types/missing", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("DeleteBedType missing got %d, want 400", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/bed-types/bt1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("DeleteBedType got %d, want 200", w.Code)
	}

	repo.btAllErr = errors.New("err")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/bed-types", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("GetAllBedTypes err got %d, want 400", w.Code)
	}
}

func TestTypeRepositoryCRUD(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewTypeRepository(db)
	tCols := []string{"id", "name", "slug", "created_at"}
	btCols := []string{"id", "name", "slug", "is_active", "created_at", "updated_at"}
	now := time.Now()

	// Types GetAll, GetById, Search
	state.QueueResult(tCols, [][]driver.Value{{"t1", "City", "city", now}})
	state.QueueResult([]string{"id", "type_id"}, nil)
	if list, err := repo.GetAll(); err != nil || len(list) != 1 {
		t.Fatalf("GetAll = (%v, %v), want 1", list, err)
	}
	state.Reset()
	state.QueueResult(tCols, [][]driver.Value{{"t1", "City", "city", now}})
	state.QueueResult([]string{"id", "type_id"}, nil)
	if tp, err := repo.GetById("t1"); err != nil || tp.Id != "t1" {
		t.Fatalf("GetById = (%v, %v), want t1", tp, err)
	}
	state.Reset()
	state.QueueResult(tCols, [][]driver.Value{{"t1", "City", "city", now}})
	state.QueueResult([]string{"id", "type_id"}, nil)
	if list, err := repo.Search("City"); err != nil || len(list) != 1 {
		t.Fatalf("Search = (%v, %v), want 1", list, err)
	}
	state.Reset()
	if err := repo.Create(&Types{Id: "t2", Name: "Pool", Slug: "pool"}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if err := repo.Update("t2", &Types{Name: "Pool 2"}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if err := repo.Delete("t2"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// BedTypes GetAll, GetById, GetBySlug, Create, Update, Delete
	state.Reset()
	state.QueueResult(btCols, [][]driver.Value{{"bt1", "King", "king", true, now, now}})
	if list, err := repo.GetAllBedTypes(); err != nil || len(list) != 1 {
		t.Fatalf("GetAllBedTypes = (%v, %v), want 1", list, err)
	}
	state.Reset()
	state.QueueResult(btCols, [][]driver.Value{{"bt1", "King", "king", true, now, now}})
	if bt, err := repo.GetBedTypeById("bt1"); err != nil || bt.Id != "bt1" {
		t.Fatalf("GetBedTypeById = (%v, %v), want bt1", bt, err)
	}
	state.Reset()
	state.QueueResult(btCols, [][]driver.Value{{"bt1", "King", "king", true, now, now}})
	if bt, err := repo.GetBedTypeBySlug("king"); err != nil || bt.Slug != "king" {
		t.Fatalf("GetBedTypeBySlug = (%v, %v), want king", bt, err)
	}
	state.Reset()
	if err := repo.CreateBedType(&BedType{Id: "bt2", Name: "Twin", Slug: "twin"}); err != nil {
		t.Fatalf("CreateBedType failed: %v", err)
	}
	if err := repo.UpdateBedType("bt2", &BedType{Name: "Twin 2"}); err != nil {
		t.Fatalf("UpdateBedType failed: %v", err)
	}
	if err := repo.DeleteBedType("bt2"); err != nil {
		t.Fatalf("DeleteBedType failed: %v", err)
	}

	// Error paths
	state.SetError(errors.New("db fail"))
	if _, err := repo.GetAll(); err == nil {
		t.Error("expected GetAll error")
	}
	if _, err := repo.GetById("x"); err == nil {
		t.Error("expected GetById error")
	}
	if _, err := repo.Search("x"); err == nil {
		t.Error("expected Search error")
	}
	if _, err := repo.GetAllBedTypes(); err == nil {
		t.Error("expected GetAllBedTypes error")
	}
	if _, err := repo.GetBedTypeById("x"); err == nil {
		t.Error("expected GetBedTypeById error")
	}
	if _, err := repo.GetBedTypeBySlug("x"); err == nil {
		t.Error("expected GetBedTypeBySlug error")
	}
}
