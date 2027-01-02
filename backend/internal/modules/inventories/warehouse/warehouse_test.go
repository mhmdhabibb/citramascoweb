package warehouse

import (
	"bytes"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type mockRepo struct {
	warehouses map[string]*Warehouse
	stocks     map[string]*WarehouseStock // key: whId|productId
	movements  []WarehouseStockMovement
	transfers  map[string]*WarehouseTransfer
	products   map[string]bool
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		warehouses: make(map[string]*Warehouse),
		stocks:     make(map[string]*WarehouseStock),
		transfers:  make(map[string]*WarehouseTransfer),
		products:   map[string]bool{"prod-towel": true, "prod-soap": true},
	}
}

func (m *mockRepo) ListWarehouses(filter WarehouseFilter) ([]Warehouse, error) {
	var out []Warehouse
	for _, w := range m.warehouses {
		if filter.ActiveOnly && !w.IsActive {
			continue
		}
		if filter.Search != "" && !strings.Contains(strings.ToLower(w.Code+" "+w.Name), strings.ToLower(filter.Search)) {
			continue
		}
		out = append(out, *w)
	}
	return out, nil
}

func (m *mockRepo) GetWarehouseById(id string) (*Warehouse, error) {
	w, ok := m.warehouses[id]
	if !ok {
		return nil, errors.New("warehouse not found")
	}
	cp := *w
	return &cp, nil
}

func (m *mockRepo) GetWarehouseByCode(code string) (*Warehouse, error) {
	for _, w := range m.warehouses {
		if strings.EqualFold(w.Code, code) {
			cp := *w
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *mockRepo) CountWarehousesByPrefix(prefix string) (int64, error) {
	var n int64
	up := strings.ToUpper(prefix) + "-"
	for _, w := range m.warehouses {
		if strings.HasPrefix(strings.ToUpper(w.Code), up) {
			n++
		}
	}
	return n, nil
}

func (m *mockRepo) CreateWarehouse(w *Warehouse) error {
	if w.IsDefault {
		for _, other := range m.warehouses {
			other.IsDefault = false
		}
	}
	cp := *w
	m.warehouses[w.Id] = &cp
	return nil
}

func (m *mockRepo) UpdateWarehouse(w *Warehouse) error {
	if w.IsDefault {
		for id, other := range m.warehouses {
			if id != w.Id {
				other.IsDefault = false
			}
		}
	}
	cp := *w
	m.warehouses[w.Id] = &cp
	return nil
}

func (m *mockRepo) DeleteWarehouse(id string) error {
	delete(m.warehouses, id)
	return nil
}

func (m *mockRepo) GetStockSummariesByWarehouse() (map[string][2]int64, error) {
	out := make(map[string][2]int64)
	for _, s := range m.stocks {
		if s.Quantity > 0 {
			pair := out[s.WarehouseId]
			pair[0]++
			pair[1] += int64(s.Quantity)
			out[s.WarehouseId] = pair
		}
	}
	return out, nil
}

func (m *mockRepo) HasNonZeroStock(warehouseId string) (bool, error) {
	for _, s := range m.stocks {
		if s.WarehouseId == warehouseId && s.Quantity > 0 {
			return true, nil
		}
	}
	return false, nil
}

func (m *mockRepo) GetWarehouseStocks(warehouseId, search string) ([]WarehouseStock, error) {
	var out []WarehouseStock
	for _, s := range m.stocks {
		if s.WarehouseId == warehouseId {
			out = append(out, *s)
		}
	}
	return out, nil
}

func (m *mockRepo) GetStock(warehouseId, productId string) (*WarehouseStock, error) {
	s, ok := m.stocks[warehouseId+"|"+productId]
	if !ok {
		return nil, nil
	}
	cp := *s
	return &cp, nil
}

func (m *mockRepo) ProductExists(productId string) (bool, error) {
	return m.products[productId], nil
}

func (m *mockRepo) AdjustStock(warehouseId string, req *AdjustStockRequest, actor ActorInfo) (*WarehouseStock, error) {
	key := warehouseId + "|" + req.ProductId
	s, ok := m.stocks[key]
	if !ok {
		s = &WarehouseStock{Id: uuid.NewString(), WarehouseId: warehouseId, ProductId: req.ProductId}
		m.stocks[key] = s
	}
	before := s.Quantity
	moveType := MovementStockSet
	switch strings.ToLower(req.Type) {
	case StockAdjustIn:
		s.Quantity += req.Quantity
		moveType = MovementStockIn
	case StockAdjustOut:
		if s.Quantity < req.Quantity {
			return nil, errors.New("insufficient stock")
		}
		s.Quantity -= req.Quantity
		moveType = MovementStockOut
	case StockAdjustSet:
		s.Quantity = req.Quantity
	}
	if req.MinStock != nil {
		s.MinStock = *req.MinStock
	}
	if req.BackupStock != nil {
		if *req.BackupStock < 0 {
			return nil, errors.New("backup_stock cannot be negative")
		}
		s.BackupStock = *req.BackupStock
	}
	m.movements = append([]WarehouseStockMovement{{
		Id:             uuid.NewString(),
		WarehouseId:    warehouseId,
		ProductId:      req.ProductId,
		ReferenceNo:    "ADJ",
		MovementType:   moveType,
		Quantity:       req.Quantity,
		QuantityBefore: before,
		QuantityAfter:  s.Quantity,
		MovedById:      actorUserIdPtr(actor.UserId),
		MovedByName:    actorDisplayName(actor),
		MovedByRole:    actor.Role,
		CreatedAt:      time.Now(),
	}}, m.movements...)
	cp := *s
	return &cp, nil
}

func (m *mockRepo) ListMovements(filter MovementFilter) ([]WarehouseStockMovement, error) {
	var out []WarehouseStockMovement
	for _, mv := range m.movements {
		if filter.WarehouseId != "" && mv.WarehouseId != filter.WarehouseId {
			continue
		}
		if filter.TransferId != "" && (mv.TransferId == nil || *mv.TransferId != filter.TransferId) {
			continue
		}
		if filter.MovedById != "" && (mv.MovedById == nil || *mv.MovedById != filter.MovedById) {
			continue
		}
		out = append(out, mv)
	}
	return out, nil
}

func (m *mockRepo) ListTransfers(filter TransferFilter) ([]WarehouseTransfer, error) {
	var out []WarehouseTransfer
	for _, t := range m.transfers {
		if filter.Status != "" && !strings.EqualFold(t.Status, filter.Status) {
			continue
		}
		if filter.FromWarehouseId != "" && t.FromWarehouseId != filter.FromWarehouseId {
			continue
		}
		out = append(out, *t)
	}
	return out, nil
}

func (m *mockRepo) GetTransferById(id string) (*WarehouseTransfer, error) {
	t, ok := m.transfers[id]
	if !ok {
		return nil, errors.New("warehouse transfer not found")
	}
	cp := *t
	cp.Items = append([]WarehouseTransferItem(nil), t.Items...)
	return &cp, nil
}

func (m *mockRepo) CountTransfersByDate(datePrefix string) (int64, error) {
	return int64(len(m.transfers)), nil
}

func (m *mockRepo) CreateTransfer(t *WarehouseTransfer) error {
	cp := *t
	cp.Items = append([]WarehouseTransferItem(nil), t.Items...)
	m.transfers[t.Id] = &cp
	return nil
}

func (m *mockRepo) UpdateTransfer(t *WarehouseTransfer, replaceItems bool) error {
	existing := m.transfers[t.Id]
	cp := *t
	if !replaceItems {
		cp.Items = existing.Items
	} else {
		cp.Items = append([]WarehouseTransferItem(nil), t.Items...)
	}
	m.transfers[t.Id] = &cp
	return nil
}

func (m *mockRepo) CompleteTransfer(transferId string, actor ActorInfo, completedAt time.Time) (*WarehouseTransfer, error) {
	tr, ok := m.transfers[transferId]
	if !ok {
		return nil, errors.New("warehouse transfer not found")
	}
	if tr.Status != TransferStatusDraft && tr.Status != TransferStatusPending {
		return nil, errors.New("invalid transfer status")
	}
	for _, it := range tr.Items {
		src := m.stocks[tr.FromWarehouseId+"|"+it.ProductId]
		if src == nil || src.Quantity < it.Quantity {
			return nil, errors.New("insufficient stock in source warehouse")
		}
	}
	trId := tr.Id
	fromId := tr.FromWarehouseId
	toId := tr.ToWarehouseId
	movedById := actorUserIdPtr(actor.UserId)
	movedByName := actorDisplayName(actor)
	for _, it := range tr.Items {
		src := m.stocks[fromId+"|"+it.ProductId]
		srcBefore := src.Quantity
		src.Quantity -= it.Quantity
		m.movements = append([]WarehouseStockMovement{{
			Id: uuid.NewString(), WarehouseId: fromId, CounterpartyWarehouseId: &toId,
			ProductId: it.ProductId, TransferId: &trId, ReferenceNo: tr.TransferNo,
			MovementType: MovementTransferOut, Quantity: it.Quantity, QuantityBefore: srcBefore, QuantityAfter: src.Quantity,
			MovedById: movedById, MovedByName: movedByName, MovedByRole: actor.Role, CreatedAt: completedAt,
		}}, m.movements...)

		dstKey := toId + "|" + it.ProductId
		dst := m.stocks[dstKey]
		dstBefore := 0
		if dst == nil {
			dst = &WarehouseStock{Id: uuid.NewString(), WarehouseId: toId, ProductId: it.ProductId}
			m.stocks[dstKey] = dst
		} else {
			dstBefore = dst.Quantity
		}
		dst.Quantity += it.Quantity
		m.movements = append([]WarehouseStockMovement{{
			Id: uuid.NewString(), WarehouseId: toId, CounterpartyWarehouseId: &fromId,
			ProductId: it.ProductId, TransferId: &trId, ReferenceNo: tr.TransferNo,
			MovementType: MovementTransferIn, Quantity: it.Quantity, QuantityBefore: dstBefore, QuantityAfter: dst.Quantity,
			MovedById: movedById, MovedByName: movedByName, MovedByRole: actor.Role, CreatedAt: completedAt,
		}}, m.movements...)
	}
	tr.Status = TransferStatusCompleted
	tr.CompletedById = movedById
	tr.CompletedByName = movedByName
	tr.CompletedByRole = actor.Role
	tr.CompletedAt = &completedAt
	return m.GetTransferById(transferId)
}

func (m *mockRepo) DeleteTransfer(id string) error {
	delete(m.transfers, id)
	return nil
}

func TestWarehouseAndTransferLifecycle(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newMockRepo()
	h := NewHandler(NewService(repo))

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", "inv-1")
		c.Set("name", "Inventory Staff")
		c.Set("role", "inventory")
		c.Next()
	})
	r.GET("/warehouses", h.ListWarehouses)
	r.GET("/warehouses/movements", h.ListMovements)
	r.POST("/warehouses", h.CreateWarehouse)
	r.DELETE("/warehouses/:id", h.DeleteWarehouse)
	r.GET("/warehouses/:id/stocks", h.GetWarehouseStocks)
	r.GET("/warehouses/:id/movements", h.ListMovements)
	r.POST("/warehouses/:id/stock-adjust", h.AdjustStock)
	r.GET("/warehouse-transfers", h.ListTransfers)
	r.GET("/warehouse-transfers/:id/movements", h.ListMovements)
	r.POST("/warehouse-transfers", h.CreateTransfer)
	r.POST("/warehouse-transfers/:id/complete", h.CompleteTransfer)
	r.PATCH("/warehouse-transfers/:id/cancel", h.CancelTransfer)

	// 1. Create Main & Housekeeping warehouses (auto-code GD-001, GD-002)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/warehouses", bytes.NewBufferString(`{"name":"Gudang Utama","location":"Lt 1","is_default":true}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateWarehouse 1 expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var wh1Resp struct {
		Data Warehouse `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &wh1Resp)
	wh1 := wh1Resp.Data
	if wh1.Code != "GD-001" || !wh1.IsDefault {
		t.Fatalf("unexpected wh1: %+v", wh1)
	}
	if wh1.PicUserId == nil || *wh1.PicUserId != "inv-1" || wh1.PicName != "Inventory Staff" {
		t.Fatalf("expected wh1 PIC auto-set from logged-in user (inv-1/Inventory Staff), got pic_user_id=%v pic_name=%q", wh1.PicUserId, wh1.PicName)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/warehouses", bytes.NewBufferString(`{"name":"Gudang HK Lt 3","location":"Lt 3"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateWarehouse 2 expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var wh2Resp struct {
		Data Warehouse `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &wh2Resp)
	wh2 := wh2Resp.Data
	if wh2.Code != "GD-002" {
		t.Fatalf("expected GD-002, got %s", wh2.Code)
	}

	// 2. Load initial stock into Gudang Utama: 50 towels with backup_stock 15
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/warehouses/"+wh1.Id+"/stock-adjust", bytes.NewBufferString(`{"product_id":"prod-towel","type":"in","quantity":50,"min_stock":10,"backup_stock":15}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("AdjustStock expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if st, _ := repo.GetStock(wh1.Id, "prod-towel"); st == nil || st.BackupStock != 15 || st.MinStock != 10 {
		t.Fatalf("expected backup_stock=15 min_stock=10, got %+v", st)
	}

	// 3. Cannot delete warehouse holding stock (409)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/warehouses/"+wh1.Id, nil))
	if w.Code != http.StatusConflict {
		t.Fatalf("delete stocked warehouse expected 409, got %d", w.Code)
	}

	// 4. Reject same-warehouse transfer (400)
	sameBody := `{"from_warehouse_id":"` + wh1.Id + `","to_warehouse_id":"` + wh1.Id + `","items":[{"product_id":"prod-towel","quantity":5}]}`
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/warehouse-transfers", bytes.NewBufferString(sameBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("same-warehouse transfer expected 400, got %d", w.Code)
	}

	// 5. Create transfer (duplicate product lines merged: 10 + 5 = 15 towels) & complete it
	trBody := `{"from_warehouse_id":"` + wh1.Id + `","to_warehouse_id":"` + wh2.Id + `","transfer_date":"2026-12-31","items":[{"product_id":"prod-towel","quantity":10},{"product_id":"prod-towel","quantity":5}]}`
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/warehouse-transfers", bytes.NewBufferString(trBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateTransfer expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var trResp struct {
		Data WarehouseTransfer `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &trResp)
	if len(trResp.Data.Items) != 1 || trResp.Data.Items[0].Quantity != 15 {
		t.Fatalf("expected merged 1 line item qty=15, got %+v", trResp.Data.Items)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/warehouse-transfers/"+trResp.Data.Id+"/complete", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("CompleteTransfer expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Verify stock balances: wh1 = 35, wh2 = 15
	srcStock, _ := repo.GetStock(wh1.Id, "prod-towel")
	dstStock, _ := repo.GetStock(wh2.Id, "prod-towel")
	if srcStock.Quantity != 35 || dstStock.Quantity != 15 {
		t.Fatalf("expected wh1=35, wh2=15, got wh1=%d, wh2=%d", srcStock.Quantity, dstStock.Quantity)
	}

	// Verify movement audit trail automatically tracks user who moved items (transfer_out + transfer_in)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/warehouse-transfers/"+trResp.Data.Id+"/movements", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("ListMovements for transfer expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var mvResp struct {
		Data []WarehouseStockMovement `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &mvResp)
	if len(mvResp.Data) != 2 {
		t.Fatalf("expected 2 movements (transfer_out & transfer_in), got %d", len(mvResp.Data))
	}
	for _, mv := range mvResp.Data {
		if mv.MovedById == nil || *mv.MovedById != "inv-1" || mv.MovedByName != "Inventory Staff" || mv.MovedByRole != "inventory" {
			t.Fatalf("expected movement attributed to inv-1/Inventory Staff/inventory, got %+v", mv)
		}
	}

	// 6. Transfer exceeding available stock fails cleanly
	overBody := `{"from_warehouse_id":"` + wh1.Id + `","to_warehouse_id":"` + wh2.Id + `","auto_complete":true,"items":[{"product_id":"prod-towel","quantity":999}]}`
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/warehouse-transfers", bytes.NewBufferString(overBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("over-stock transfer expected 400, got %d: %s", w.Code, w.Body.String())
	}

	// 7. Repository stub DB smoke check
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB: %v", err)
	}
	dbRepo := NewRepository(db)
	state.QueueResult([]string{"id", "code", "name"}, [][]driver.Value{{"w1", "GD-001", "Main"}})
	if list, err := dbRepo.ListWarehouses(WarehouseFilter{ActiveOnly: true}); err != nil || len(list) != 1 {
		t.Fatalf("ListWarehouses failed: %v %v", list, err)
	}
}
