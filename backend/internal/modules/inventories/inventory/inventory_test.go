package inventory

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/testutil"

	"github.com/gin-gonic/gin"
)

type mockInventoryRepo struct {
	items        map[string]*InventoryItem
	txs          []InventoryTransaction
	stockTakes   []InventoryStockTake
	err          error
	txErr        error
	stockTakeErr error
}

func newMockInventoryRepo() *mockInventoryRepo {
	return &mockInventoryRepo{items: make(map[string]*InventoryItem)}
}

func (m *mockInventoryRepo) GetItems() ([]InventoryItem, error) {
	if m.err != nil {
		return nil, m.err
	}
	out := make([]InventoryItem, 0, len(m.items))
	for _, it := range m.items {
		out = append(out, *it)
	}
	return out, nil
}
func (m *mockInventoryRepo) GetItemById(id string) (*InventoryItem, error) {
	if m.err != nil {
		return nil, m.err
	}
	it, ok := m.items[id]
	if !ok {
		return nil, errors.New("item not found")
	}
	cp := *it
	return &cp, nil
}
func (m *mockInventoryRepo) CreateItem(item *InventoryItem) error {
	if m.err != nil {
		return m.err
	}
	m.items[item.Id] = item
	return nil
}
func (m *mockInventoryRepo) UpdateItem(item *InventoryItem, id string) error {
	if m.err != nil {
		return m.err
	}
	m.items[id] = item
	return nil
}
func (m *mockInventoryRepo) DeleteItem(id string) error {
	if m.err != nil {
		return m.err
	}
	delete(m.items, id)
	return nil
}
func (m *mockInventoryRepo) UpdateItemStock(id string, newStock int) error {
	if m.err != nil {
		return m.err
	}
	if it, ok := m.items[id]; ok {
		it.CurrentStock = newStock
	}
	return nil
}
func (m *mockInventoryRepo) CreateTransaction(tx *InventoryTransaction) error {
	if m.txErr != nil {
		return m.txErr
	}
	m.txs = append(m.txs, *tx)
	return nil
}
func (m *mockInventoryRepo) GetTransactions(from time.Time, to time.Time) ([]InventoryTransaction, error) {
	if m.txErr != nil {
		return nil, m.txErr
	}
	return m.txs, nil
}
func (m *mockInventoryRepo) CreateStockTake(st *InventoryStockTake) error {
	if m.stockTakeErr != nil {
		return m.stockTakeErr
	}
	m.stockTakes = append(m.stockTakes, *st)
	return nil
}

func TestInventoryService(t *testing.T) {
	t.Run("CRUD with opening stock transaction", func(t *testing.T) {
		repo := newMockInventoryRepo()
		svc := NewInventoryService(repo)

		item, err := svc.CreateItem(&dto.CreateItemRequest{
			Name:         "Soap",
			Category:     "Amenities",
			Unit:         "pcs",
			CurrentStock: 10,
			ReorderLevel: 5,
		})
		if err != nil {
			t.Fatalf("CreateItem failed: %v", err)
		}
		if len(repo.txs) != 1 || repo.txs[0].Reference != "OPENING" {
			t.Fatalf("expected opening transaction, got %+v", repo.txs)
		}

		items, err := svc.ListItems()
		if err != nil || len(items) != 1 {
			t.Fatalf("ListItems unexpected: %+v, err=%v", items, err)
		}

		err = svc.UpdateItem(&dto.UpdateItemRequest{
			Name:         "Liquid Soap",
			Category:     "Bath",
			Unit:         "btl",
			ReorderLevel: 8,
			Status:       "inactive",
		}, item.Id)
		if err != nil {
			t.Fatalf("UpdateItem failed: %v", err)
		}
		if repo.items[item.Id].Name != "Liquid Soap" || repo.items[item.Id].ReorderLevel != 8 {
			t.Fatalf("unexpected updated item: %+v", repo.items[item.Id])
		}

		if err := svc.UpdateItem(&dto.UpdateItemRequest{Name: "X"}, "missing"); err == nil {
			t.Fatal("expected error updating missing item")
		}

		if err := svc.DeleteItem(item.Id); err != nil {
			t.Fatalf("DeleteItem failed: %v", err)
		}
		if len(repo.items) != 0 {
			t.Fatal("expected item deleted")
		}
	})

	t.Run("StockIn, Usage, StockTake, Transactions, and Report", func(t *testing.T) {
		repo := newMockInventoryRepo()
		svc := NewInventoryService(repo)

		item, _ := svc.CreateItem(&dto.CreateItemRequest{
			Name:         "Towel",
			Category:     "Linen",
			Unit:         "pcs",
			CurrentStock: 5,
			ReorderLevel: 6,
		})

		// StockIn validation & happy path
		if err := svc.StockIn(item.Id, &dto.StockInRequest{Quantity: 0}, "actor"); err == nil {
			t.Fatal("expected error for zero stock-in")
		}
		if err := svc.StockIn("missing", &dto.StockInRequest{Quantity: 2}, "actor"); err == nil {
			t.Fatal("expected error for missing item")
		}
		if err := svc.StockIn(item.Id, &dto.StockInRequest{Quantity: 5, Reference: "PO-1"}, "actor"); err != nil {
			t.Fatalf("StockIn failed: %v", err)
		}
		if repo.items[item.Id].CurrentStock != 10 {
			t.Fatalf("expected stock 10, got %d", repo.items[item.Id].CurrentStock)
		}

		// Usage validation & happy path
		if err := svc.Usage(item.Id, &dto.UsageRequest{Quantity: 0}, "actor"); err == nil {
			t.Fatal("expected error for zero usage")
		}
		if err := svc.Usage(item.Id, &dto.UsageRequest{Quantity: 99}, "actor"); err == nil {
			t.Fatal("expected error for insufficient stock")
		}
		if err := svc.Usage(item.Id, &dto.UsageRequest{Quantity: 4, Reference: "USE-1"}, "actor"); err != nil {
			t.Fatalf("Usage failed: %v", err)
		}
		if repo.items[item.Id].CurrentStock != 6 {
			t.Fatalf("expected stock 6, got %d", repo.items[item.Id].CurrentStock)
		}

		// StockTake validation & happy path with variance
		if err := svc.StockTake(&dto.StockTakeRequest{ItemId: item.Id, ActualStock: -1}, "actor"); err == nil {
			t.Fatal("expected error for negative actual stock")
		}
		if err := svc.StockTake(&dto.StockTakeRequest{ItemId: item.Id, ActualStock: 4, Note: "damaged"}, "actor"); err != nil {
			t.Fatalf("StockTake failed: %v", err)
		}
		if repo.items[item.Id].CurrentStock != 4 || len(repo.stockTakes) != 1 {
			t.Fatalf("unexpected stock take state: stock=%d count=%d", repo.items[item.Id].CurrentStock, len(repo.stockTakes))
		}

		// ListTransactions
		txs, err := svc.ListTransactions(time.Time{}, time.Time{})
		if err != nil || len(txs) == 0 {
			t.Fatalf("unexpected ListTransactions: %d, err=%v", len(txs), err)
		}

		// Report flags low stock (4 <= 6)
		report, err := svc.Report(time.Time{}, time.Time{})
		if err != nil {
			t.Fatalf("Report failed: %v", err)
		}
		if len(report.Summary) != 1 || len(report.LowStock) != 1 || !report.Summary[0].IsLowStock {
			t.Fatalf("unexpected report: %+v", report)
		}

		// Report error propagation
		repo.err = errors.New("db fail")
		if _, err := svc.Report(time.Time{}, time.Time{}); err == nil {
			t.Fatal("expected Report error")
		}
		repo.err = nil
		repo.txErr = errors.New("tx fail")
		if _, err := svc.Report(time.Time{}, time.Time{}); err == nil {
			t.Fatal("expected Report tx error")
		}
	})
}

func TestInventoryHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newMockInventoryRepo()
	h := NewInventoryHandler(NewInventoryService(repo))

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", "staff-1")
		c.Next()
	})
	r.GET("/items", h.ListItems)
	r.POST("/items", h.CreateItem)
	r.PATCH("/items/:id", h.UpdateItem)
	r.DELETE("/items/:id", h.DeleteItem)
	r.POST("/items/:id/stock-in", h.StockIn)
	r.POST("/items/:id/usage", h.Usage)
	r.POST("/stock-take", h.StockTake)
	r.GET("/transactions", h.Transactions)
	r.GET("/report", h.Report)

	// CreateItem
	createBody, _ := json.Marshal(dto.CreateItemRequest{Name: "Water", Category: "Minibar", Unit: "btl", CurrentStock: 10, ReorderLevel: 3})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/items", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("CreateItem expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var createResp struct {
		Data InventoryItem `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &createResp)
	itemID := createResp.Data.Id

	// ListItems
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("ListItems expected 200, got %d", w.Code)
	}

	// UpdateItem
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/items/"+itemID, bytes.NewBufferString(`{"name":"Mineral Water"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("UpdateItem expected 200, got %d", w.Code)
	}

	// StockIn
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/items/"+itemID+"/stock-in", bytes.NewBufferString(`{"quantity":5}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("StockIn expected 200, got %d", w.Code)
	}

	// Usage
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/items/"+itemID+"/usage", bytes.NewBufferString(`{"quantity":2}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("Usage expected 200, got %d", w.Code)
	}

	// StockTake
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/stock-take", bytes.NewBufferString(`{"item_id":"`+itemID+`","actual_stock":12}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("StockTake expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Transactions & Report
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/transactions?from=2026-01-01&to=2026-12-31", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("Transactions expected 200, got %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/report?from=invalid&to=invalid", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("Report expected 200, got %d", w.Code)
	}

	// DeleteItem
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/items/"+itemID, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("DeleteItem expected 200, got %d", w.Code)
	}

	// Invalid JSON edge cases
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/items", bytes.NewBufferString(`{`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid JSON, got %d", w.Code)
	}
}

func TestInventoryHelpers(t *testing.T) {
	if !parseDate("").IsZero() || !parseDate("not-a-date").IsZero() {
		t.Fatal("expected zero time for empty/invalid parseDate")
	}
	if d := parseDate("2026-06-15"); d.Year() != 2026 || d.Month() != 6 || d.Day() != 15 {
		t.Fatalf("unexpected parseDate: %v", d)
	}
	if !parseDateEndOfDay("").IsZero() || !parseDateEndOfDay("bad").IsZero() {
		t.Fatal("expected zero time for empty/invalid parseDateEndOfDay")
	}
	if d := parseDateEndOfDay("2026-06-15"); d.Hour() != 23 || d.Minute() != 59 || d.Second() != 59 {
		t.Fatalf("unexpected parseDateEndOfDay: %v", d)
	}
}

func TestInventoryRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewInventoryRepository(db)
	now := time.Now()

	state.SetResult(
		[]string{"id", "name", "category", "unit", "current_stock", "reorder_level", "status", "created_at", "updated_at"},
		[][]driver.Value{{"i1", "Soap", "Bath", "pcs", int64(10), int64(3), "active", now, now}},
	)
	items, err := repo.GetItems()
	if err != nil || len(items) != 1 || items[0].Id != "i1" {
		t.Fatalf("unexpected GetItems: %+v, err=%v", items, err)
	}

	item, err := repo.GetItemById("i1")
	if err != nil || item.Name != "Soap" {
		t.Fatalf("unexpected GetItemById: %+v, err=%v", item, err)
	}

	if err := repo.CreateItem(&InventoryItem{Id: "i2", Name: "Shampoo"}); err != nil {
		t.Fatalf("CreateItem failed: %v", err)
	}
	if err := repo.UpdateItem(&InventoryItem{Name: "Body Wash"}, "i2"); err != nil {
		t.Fatalf("UpdateItem failed: %v", err)
	}
	if err := repo.UpdateItemStock("i2", 15); err != nil {
		t.Fatalf("UpdateItemStock failed: %v", err)
	}
	if err := repo.DeleteItem("i2"); err != nil {
		t.Fatalf("DeleteItem failed: %v", err)
	}
	if err := repo.CreateTransaction(&InventoryTransaction{Id: "tx1", ItemId: "i1", Quantity: 5}); err != nil {
		t.Fatalf("CreateTransaction failed: %v", err)
	}
	if err := repo.CreateStockTake(&InventoryStockTake{Id: "st1", ItemId: "i1", ActualStock: 9}); err != nil {
		t.Fatalf("CreateStockTake failed: %v", err)
	}

	state.Reset()
	state.QueueResult(
		[]string{"id", "item_id", "type", "quantity", "balance_after", "reference", "note", "created_by", "created_at"},
		[][]driver.Value{{"tx1", "i1", "stock-in", int64(5), int64(15), "PO", "", "u1", now}},
	)
	state.QueueResult(
		[]string{"id", "name", "category", "unit", "current_stock", "reorder_level", "status", "created_at", "updated_at"},
		[][]driver.Value{{"i1", "Soap", "Bath", "pcs", int64(10), int64(3), "active", now, now}},
	)
	txs, err := repo.GetTransactions(now.AddDate(0, -1, 0), now)
	if err != nil || len(txs) != 1 || txs[0].Id != "tx1" {
		t.Fatalf("unexpected GetTransactions: %+v, err=%v", txs, err)
	}

	state.SetError(errors.New("db error"))
	if _, err := repo.GetItems(); err == nil {
		t.Fatal("expected GetItems error")
	}
	if _, err := repo.GetItemById("i1"); err == nil {
		t.Fatal("expected GetItemById error")
	}
	if _, err := repo.GetTransactions(time.Time{}, time.Time{}); err == nil {
		t.Fatal("expected GetTransactions error")
	}
}
