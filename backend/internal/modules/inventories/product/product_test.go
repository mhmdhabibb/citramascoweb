package product

import (
	"bytes"
	"citramascoweb-backend/internal/modules/system/upload"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type mockRepo struct {
	categories map[string]*ProductCategory
	units      map[string]*ProductUnit
	products   map[string]*Product
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		categories: make(map[string]*ProductCategory),
		units:      make(map[string]*ProductUnit),
		products:   make(map[string]*Product),
	}
}

func (m *mockRepo) ListUnits(filter UnitFilter) ([]ProductUnit, error) {
	var out []ProductUnit
	for _, u := range m.units {
		if filter.ActiveOnly && !u.IsActive {
			continue
		}
		if filter.Search != "" && !strings.Contains(strings.ToLower(u.Name+" "+u.Code), strings.ToLower(filter.Search)) {
			continue
		}
		out = append(out, *u)
	}
	return out, nil
}

func (m *mockRepo) GetUnitById(id string) (*ProductUnit, error) {
	u, ok := m.units[id]
	if !ok {
		return nil, errors.New("product unit not found")
	}
	cp := *u
	return &cp, nil
}

func (m *mockRepo) GetUnitByCode(code string) (*ProductUnit, error) {
	for _, u := range m.units {
		if strings.EqualFold(u.Code, code) {
			cp := *u
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *mockRepo) CreateUnit(u *ProductUnit) error {
	cp := *u
	m.units[u.Id] = &cp
	return nil
}

func (m *mockRepo) UpdateUnit(u *ProductUnit) error {
	cp := *u
	m.units[u.Id] = &cp
	return nil
}

func (m *mockRepo) DeleteUnit(id string) error {
	delete(m.units, id)
	return nil
}

func (m *mockRepo) CountProductsByUnit(unitId string) (int64, error) {
	var n int64
	for _, p := range m.products {
		if p.UnitId != nil && *p.UnitId == unitId {
			n++
		}
	}
	return n, nil
}

func (m *mockRepo) GetProductCountsByUnit() (map[string]int64, error) {
	counts := make(map[string]int64)
	for _, p := range m.products {
		if p.UnitId != nil {
			counts[*p.UnitId]++
		}
	}
	return counts, nil
}

func (m *mockRepo) ListCategories(filter CategoryFilter) ([]ProductCategory, error) {
	var out []ProductCategory
	for _, c := range m.categories {
		if filter.ActiveOnly && !c.IsActive {
			continue
		}
		if filter.Search != "" && !strings.Contains(strings.ToLower(c.Name+" "+c.Initial), strings.ToLower(filter.Search)) {
			continue
		}
		out = append(out, *c)
	}
	return out, nil
}

func (m *mockRepo) GetCategoryById(id string) (*ProductCategory, error) {
	c, ok := m.categories[id]
	if !ok {
		return nil, errors.New("product category not found")
	}
	cp := *c
	return &cp, nil
}

func (m *mockRepo) GetCategoryByInitial(initial string) (*ProductCategory, error) {
	for _, c := range m.categories {
		if strings.EqualFold(c.Initial, initial) {
			cp := *c
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *mockRepo) GetCategoryBySlug(slug string) (*ProductCategory, error) {
	for _, c := range m.categories {
		if strings.EqualFold(c.Slug, slug) {
			cp := *c
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *mockRepo) CreateCategory(cat *ProductCategory) error {
	cp := *cat
	m.categories[cat.Id] = &cp
	return nil
}

func (m *mockRepo) UpdateCategory(cat *ProductCategory) error {
	cp := *cat
	m.categories[cat.Id] = &cp
	return nil
}

func (m *mockRepo) DeleteCategory(id string) error {
	delete(m.categories, id)
	return nil
}

func (m *mockRepo) CountProductsByCategory(categoryId string) (int64, error) {
	var n int64
	for _, p := range m.products {
		if p.CategoryId == categoryId {
			n++
		}
	}
	return n, nil
}

func (m *mockRepo) GetProductCountsByCategory() (map[string]int64, error) {
	counts := make(map[string]int64)
	for _, p := range m.products {
		counts[p.CategoryId]++
	}
	return counts, nil
}

func (m *mockRepo) ListProducts(filter ProductFilter) ([]Product, int64, error) {
	var out []Product
	for _, p := range m.products {
		if filter.ActiveOnly && !p.IsActive {
			continue
		}
		if filter.CategoryId != "" && p.CategoryId != filter.CategoryId {
			continue
		}
		if filter.CategoryInitial != "" {
			cat := m.categories[p.CategoryId]
			if cat == nil || !strings.EqualFold(cat.Initial, filter.CategoryInitial) {
				continue
			}
		}
		if filter.Search != "" && !strings.Contains(strings.ToLower(p.Name+" "+p.Code), strings.ToLower(filter.Search)) {
			continue
		}
		cp := *p
		if cat, ok := m.categories[p.CategoryId]; ok {
			ccp := *cat
			cp.Category = &ccp
		}
		out = append(out, cp)
	}
	return out, int64(len(out)), nil
}

func (m *mockRepo) GetProductById(id string) (*Product, error) {
	p, ok := m.products[id]
	if !ok {
		return nil, errors.New("product not found")
	}
	cp := *p
	if cat, ok := m.categories[p.CategoryId]; ok {
		ccp := *cat
		cp.Category = &ccp
	}
	if p.UnitId != nil {
		if u, ok := m.units[*p.UnitId]; ok {
			ucp := *u
			cp.UnitRef = &ucp
		}
	}
	return &cp, nil
}

func (m *mockRepo) GetProductByCode(code string) (*Product, error) {
	for _, p := range m.products {
		if strings.EqualFold(p.Code, code) {
			cp := *p
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *mockRepo) CountProductsByCodePrefix(prefix string) (int64, error) {
	var n int64
	up := strings.ToUpper(prefix) + "-"
	for _, p := range m.products {
		if strings.HasPrefix(strings.ToUpper(p.Code), up) {
			n++
		}
	}
	return n, nil
}

func (m *mockRepo) CreateProduct(prod *Product) error {
	cp := *prod
	m.products[prod.Id] = &cp
	return nil
}

func (m *mockRepo) UpdateProduct(prod *Product) error {
	cp := *prod
	m.products[prod.Id] = &cp
	return nil
}

func (m *mockRepo) DeleteProduct(id string) error {
	delete(m.products, id)
	return nil
}

func TestProductAndCategoryLifecycle(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newMockRepo()
	h := NewHandler(NewService(repo))

	r := gin.New()
	r.GET("/product-categories", h.ListCategories)
	r.GET("/product-categories/:id", h.GetCategoryById)
	r.POST("/product-categories", h.CreateCategory)
	r.PUT("/product-categories/:id", h.UpdateCategory)
	r.DELETE("/product-categories/:id", h.DeleteCategory)
	r.GET("/product-units", h.ListUnits)
	r.POST("/product-units", h.CreateUnit)
	r.DELETE("/product-units/:id", h.DeleteUnit)
	r.GET("/products", h.ListProducts)
	r.GET("/products/:id", h.GetProductById)
	r.POST("/products", h.CreateProduct)
	r.PUT("/products/:id", h.UpdateProduct)
	r.DELETE("/products/:id", h.DeleteProduct)

	// 1. Create category with explicit initial (lowercased -> normalized uppercase)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/product-categories", bytes.NewBufferString(`{"name":"Guest Supplies & Amenities","initial":" gs ","description":"Room amenities"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateCategory expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var catResp struct {
		Data ProductCategory `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &catResp)
	catGS := catResp.Data
	if catGS.Initial != "GS" {
		t.Fatalf("expected normalized initial 'GS', got %q", catGS.Initial)
	}

	// 2. Duplicate initial rejected with 409 Conflict
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/product-categories", bytes.NewBufferString(`{"name":"General Store","initial":"GS"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("duplicate initial expected 409, got %d: %s", w.Code, w.Body.String())
	}

	// 3. Create category with omitted initial -> auto-generated from name ("Mini Bar" -> "MB")
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/product-categories", bytes.NewBufferString(`{"name":"Mini Bar"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateCategory auto-initial expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var catMBResp struct {
		Data ProductCategory `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &catMBResp)
	if catMBResp.Data.Initial != "MB" {
		t.Fatalf("expected auto initial 'MB', got %q", catMBResp.Data.Initial)
	}

	// 4. Create product without code -> auto-generated "GS-001"
	pBody := `{"name":"Dental Kit","category_id":"` + catGS.Id + `","unit":"set"}`
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(pBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateProduct expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var prodResp struct {
		Data Product `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &prodResp)
	if prodResp.Data.Code != "GS-001" || prodResp.Data.Category == nil || prodResp.Data.Category.Initial != "GS" {
		t.Fatalf("unexpected product: %+v", prodResp.Data)
	}

	// 5. Create second product via multipart/form-data with PNG image -> "GS-002"
	db, _, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB: %v", err)
	}
	upload.SetDB(db)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("name", "Shampoo 30ml")
	_ = mw.WriteField("category_id", catGS.Id)
	_ = mw.WriteField("unit", "btl")
	part, _ := mw.CreateFormFile("image", "shampoo.png")
	_, _ = part.Write([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A})
	_ = mw.Close()
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/products", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("multipart CreateProduct expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var prod2Resp struct {
		Data Product `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &prod2Resp)
	if prod2Resp.Data.Code != "GS-002" || !strings.Contains(prod2Resp.Data.Image, "/uploads/products/") {
		t.Fatalf("unexpected multipart product: %+v", prod2Resp.Data)
	}

	// 6. Filter products by category_initial=GS returns 2 items
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/products?category_initial=gs", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("ListProducts expected 200, got %d", w.Code)
	}
	var listResp struct {
		Data ProductListResponse `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &listResp)
	if listResp.Data.Total != 2 {
		t.Fatalf("expected 2 GS products, got %d", listResp.Data.Total)
	}

	// 7. Category list includes computed product_count
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/product-categories", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"product_count":2`) {
		t.Fatalf("expected product_count=2 in categories list, got %d: %s", w.Code, w.Body.String())
	}

	// 8. Cannot delete category still used by products (409)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/product-categories/"+catGS.Id, nil))
	if w.Code != http.StatusConflict {
		t.Fatalf("delete used category expected 409, got %d: %s", w.Code, w.Body.String())
	}

	// 9. Delete unused category succeeds (200)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/product-categories/"+catMBResp.Data.Id, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("delete unused category expected 200, got %d", w.Code)
	}

	// 10. Product Units (Satuan) CRUD, duplicate code 409, linking & delete guard
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/product-units", bytes.NewBufferString(`{"name":"Botol","code":"btl"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateUnit expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var unitResp struct {
		Data ProductUnit `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &unitResp)
	if unitResp.Data.Code != "BTL" {
		t.Fatalf("expected uppercase unit code BTL, got %q", unitResp.Data.Code)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/product-units", bytes.NewBufferString(`{"name":"Bottle","code":"BTL"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("duplicate unit code expected 409, got %d", w.Code)
	}

	// Link product to unit_id -> auto-populates unit & unit_ref
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/products", bytes.NewBufferString(`{"name":"Conditioner","category_id":"`+catGS.Id+`","unit_id":"`+unitResp.Data.Id+`"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateProduct with unit_id expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var linkedResp struct {
		Data Product `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &linkedResp)
	if linkedResp.Data.Unit != "btl" || linkedResp.Data.UnitRef == nil || linkedResp.Data.UnitRef.Code != "BTL" {
		t.Fatalf("expected unit='btl' and unit_ref.code='BTL', got %+v", linkedResp.Data)
	}

	// Cannot delete unit still used by a product (409)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/product-units/"+unitResp.Data.Id, nil))
	if w.Code != http.StatusConflict {
		t.Fatalf("delete used unit expected 409, got %d", w.Code)
	}
}

func TestProductRepositoryQueries(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB: %v", err)
	}
	repo := NewRepository(db)

	state.QueueResult([]string{"id", "name", "initial", "slug"}, [][]driver.Value{{"c1", "Linen", "LN", "linen"}})
	if cats, err := repo.ListCategories(CategoryFilter{Search: "lin", ActiveOnly: true}); err != nil || len(cats) != 1 {
		t.Fatalf("ListCategories failed: %v %v", cats, err)
	}
	state.QueueResult([]string{"count"}, [][]driver.Value{{int64(1)}})
	state.QueueResult([]string{"id", "code", "name", "category_id"}, [][]driver.Value{{"p1", "LN-001", "Towel", "c1"}})
	if items, total, err := repo.ListProducts(ProductFilter{CategoryInitial: "LN", Search: "towel"}); err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("ListProducts failed: total=%d len=%d err=%v", total, len(items), err)
	}
}
