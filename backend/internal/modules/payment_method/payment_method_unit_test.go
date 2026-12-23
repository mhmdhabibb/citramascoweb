package payment_method

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"citramascoweb-backend/internal/testutil"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TestPaymentMethodHandlersUnit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newMockPaymentMethodRepo()
	h := NewPaymentMethodHandler(NewPaymentMethodService(repo))

	r := gin.New()
	r.GET("/payment-methods", h.GetAll)
	r.GET("/payment-methods/:id", h.GetById)
	r.POST("/payment-methods", h.Create)
	r.PUT("/payment-methods/:id", h.Update)
	r.PATCH("/payment-methods/:id/status", h.UpdateStatus)
	r.DELETE("/payment-methods/:id", h.Delete)

	// Create
	body, _ := json.Marshal(CreatePaymentMethodRequest{
		Code:          "CASH",
		Name:          "Cash",
		Category:      "cash",
		SurchargeType: "none",
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/payment-methods", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("Create expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var cResp struct {
		Data PaymentMethod `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &cResp)
	id := cResp.Data.Id

	// GetAll
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/payment-methods?active_only=true&category=cash", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GetAll expected 200, got %d", w.Code)
	}

	// GetById found and not found
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/payment-methods/"+id, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GetById expected 200, got %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/payment-methods/missing", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("GetById missing expected 404, got %d", w.Code)
	}

	// Update
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/payment-methods/"+id, bytes.NewBufferString(`{"name":"Cash Drawer"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("Update expected 200, got %d", w.Code)
	}

	// UpdateStatus
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/payment-methods/"+id+"/status", bytes.NewBufferString(`{"is_active":false}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("UpdateStatus expected 200, got %d", w.Code)
	}

	// Delete
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/payment-methods/"+id, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("Delete expected 200, got %d", w.Code)
	}

	// Invalid JSON payloads
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/payment-methods", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("Create invalid expected 400, got %d", w.Code)
	}
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/payment-methods/"+id+"/status", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("UpdateStatus invalid expected 400, got %d", w.Code)
	}
}

func TestPaymentMethodServiceEdgeCases(t *testing.T) {
	repo := newMockPaymentMethodRepo()
	svc := NewPaymentMethodService(repo)

	if _, err := svc.Create(&CreatePaymentMethodRequest{Code: "   ", Name: "Blank"}); err == nil {
		t.Fatal("expected error for blank code")
	}
	if _, err := svc.Create(&CreatePaymentMethodRequest{Code: "ok", Name: "   "}); err == nil {
		t.Fatal("expected error for blank name")
	}

	isActive := false
	requiresRef := true
	sortOrder := 5
	pm, err := svc.Create(&CreatePaymentMethodRequest{
		Code:        "BANK",
		Name:        "Bank Transfer",
		IsActive:    &isActive,
		RequiresRef: &requiresRef,
		SortOrder:   &sortOrder,
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if pm.Category != "cash" || pm.AccountCode != "1-100" || pm.IsActive || !pm.RequiresRef || pm.SortOrder != 5 {
		t.Fatalf("unexpected defaults: %+v", pm)
	}

	desc := "Transfer via BCA"
	icon := "bank"
	if _, err := svc.Update(pm.Id, &UpdatePaymentMethodRequest{
		Code:        "BCA",
		Category:    "bank_transfer",
		AccountCode: "1-105",
		Description: &desc,
		Icon:        &icon,
	}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if _, err := svc.Update("missing", &UpdatePaymentMethodRequest{Name: "X"}); err == nil {
		t.Fatal("expected error updating missing payment method")
	}
	if _, err := svc.UpdateStatus("missing", true); err == nil {
		t.Fatal("expected error updating status of missing payment method")
	}
	if err := svc.Delete("missing"); err == nil {
		t.Fatal("expected error deleting missing payment method")
	}
}

func TestPaymentMethodRepositoryUnit(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewPaymentMethodRepository(db)

	state.SetResult(
		[]string{"id", "code", "name", "category", "is_active"},
		[][]driver.Value{{"pm1", "cash", "Cash", "cash", true}},
	)
	list, err := repo.FindAll(true, "cash", "cas")
	if err != nil || len(list) != 1 || list[0].Code != "cash" {
		t.Fatalf("FindAll unexpected: %+v, err=%v", list, err)
	}

	item, err := repo.FindById("pm1")
	if err != nil || item.Id != "pm1" {
		t.Fatalf("FindById unexpected: %+v, err=%v", item, err)
	}

	byCode, err := repo.FindByCode("cash")
	if err != nil || byCode.Code != "cash" {
		t.Fatalf("FindByCode unexpected: %+v, err=%v", byCode, err)
	}

	if err := repo.Create(&PaymentMethod{Id: "pm2", Code: "qris", Name: "QRIS"}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if err := repo.Update(&PaymentMethod{Id: "pm2", Code: "qris", Name: "QRIS Updated"}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if err := repo.UpdateStatus("pm2", false); err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}
	if err := repo.Delete("pm2"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Not found translation
	state.SetError(gorm.ErrRecordNotFound)
	if _, err := repo.FindById("missing"); err == nil || err.Error() != "payment method not found" {
		t.Fatalf("expected translated not found error, got: %v", err)
	}
	if _, err := repo.FindByCode("missing"); err == nil || err.Error() != "payment method not found" {
		t.Fatalf("expected translated not found error, got: %v", err)
	}

	// Generic DB error
	state.SetError(errors.New("connection lost"))
	if _, err := repo.FindById("pm1"); err == nil || err.Error() != "connection lost" {
		t.Fatalf("expected raw db error, got: %v", err)
	}
}
