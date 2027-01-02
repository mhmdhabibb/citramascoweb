package purchasing_test

import (
	"bytes"
	"citramascoweb-backend/internal/modules/system/approval"
	"citramascoweb-backend/internal/modules/purchasing/common"
	"citramascoweb-backend/internal/modules/purchasing/purchase_invoice"
	"citramascoweb-backend/internal/modules/purchasing/purchase_order"
	"citramascoweb-backend/internal/modules/purchasing/purchase_request"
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
)

// --- In-memory mock for approval.Service ---

type mockApprovalSvc struct {
	workflows map[string]*approval.ApprovalWorkflow
	requests  map[string]*approval.ApprovalRequest
	seq       int
}

func newMockApprovalSvc() *mockApprovalSvc {
	return &mockApprovalSvc{
		workflows: make(map[string]*approval.ApprovalWorkflow),
		requests:  make(map[string]*approval.ApprovalRequest),
	}
}

func (m *mockApprovalSvc) key(mod, sub string) string {
	return strings.ToLower(mod) + "|" + strings.ToLower(sub)
}

func (m *mockApprovalSvc) setWorkflow(wf *approval.ApprovalWorkflow) {
	m.workflows[m.key(wf.Module, wf.SubModule)] = wf
}

func (m *mockApprovalSvc) ListModules() []approval.ModuleOption { return nil }
func (m *mockApprovalSvc) ListWorkflows(module, subModule string, activeOnly bool) ([]approval.ApprovalWorkflow, error) {
	return nil, nil
}
func (m *mockApprovalSvc) GetWorkflowById(id string) (*approval.ApprovalWorkflow, error) {
	return nil, errors.New("not implemented")
}
func (m *mockApprovalSvc) GetWorkflowByModule(module, subModule string) (*approval.ApprovalWorkflow, error) {
	wf, ok := m.workflows[m.key(module, subModule)]
	if !ok {
		return nil, errors.New("workflow not found")
	}
	return wf, nil
}
func (m *mockApprovalSvc) CreateWorkflow(callerUserId string, req *approval.CreateWorkflowRequest) (*approval.ApprovalWorkflow, error) {
	return nil, errors.New("not implemented")
}
func (m *mockApprovalSvc) UpdateWorkflow(id, callerUserId string, req *approval.UpdateWorkflowRequest) (*approval.ApprovalWorkflow, error) {
	return nil, errors.New("not implemented")
}
func (m *mockApprovalSvc) DeleteWorkflow(id string) error { return nil }
func (m *mockApprovalSvc) ReplaceLevels(workflowId string, req *approval.ReplaceLevelsRequest) (*approval.ApprovalWorkflow, error) {
	return nil, errors.New("not implemented")
}
func (m *mockApprovalSvc) AddLevel(workflowId string, req *approval.LevelInput) (*approval.ApprovalWorkflowLevel, error) {
	return nil, errors.New("not implemented")
}
func (m *mockApprovalSvc) UpdateLevel(workflowId, levelId string, req *approval.LevelInput) (*approval.ApprovalWorkflowLevel, error) {
	return nil, errors.New("not implemented")
}
func (m *mockApprovalSvc) DeleteLevel(workflowId, levelId string) error { return nil }
func (m *mockApprovalSvc) ListRequests(filter approval.RequestFilter) ([]approval.ApprovalRequest, error) {
	return nil, nil
}
func (m *mockApprovalSvc) ListPendingForApprover(caller approval.CallerContext) ([]approval.ApprovalRequest, error) {
	return nil, nil
}
func (m *mockApprovalSvc) GetRequestById(id string) (*approval.ApprovalRequest, error) {
	ar, ok := m.requests[id]
	if !ok {
		return nil, errors.New("approval request not found")
	}
	cp := *ar
	cp.Steps = append([]approval.ApprovalRequestStep(nil), ar.Steps...)
	return &cp, nil
}
func (m *mockApprovalSvc) SubmitRequest(callerUserId, callerName string, req *approval.SubmitRequestInput) (*approval.ApprovalRequest, error) {
	wf, err := m.GetWorkflowByModule(req.Module, req.SubModule)
	if err != nil {
		return nil, err
	}
	m.seq++
	id := "apr-" + req.SubModule + "-" + string(rune('0'+m.seq))
	steps := make([]approval.ApprovalRequestStep, 0, len(wf.Levels))
	for i, lvl := range wf.Levels {
		st := approval.StepStatusWaiting
		if i == 0 {
			st = approval.StepStatusPending
		}
		steps = append(steps, approval.ApprovalRequestStep{
			Id:             id + "-s" + string(rune('1'+i)),
			RequestId:      id,
			Level:          lvl.Level,
			LevelName:      lvl.Name,
			ApproverType:   lvl.ApproverType,
			ApproverRoleId: lvl.ApproverRoleId,
			ApproverName:   lvl.ApproverName,
			Status:         st,
		})
	}
	ar := &approval.ApprovalRequest{
		Id:              id,
		RequestNo:       "APR-TEST-" + id,
		WorkflowId:      wf.Id,
		Module:          req.Module,
		SubModule:       req.SubModule,
		TargetId:        req.TargetId,
		Title:           req.Title,
		Status:          approval.RequestStatusPending,
		CurrentLevel:    wf.Levels[0].Level,
		TotalLevels:     len(wf.Levels),
		RequestedByName: callerName,
		Steps:           steps,
	}
	m.requests[id] = ar
	return m.GetRequestById(id)
}
func (m *mockApprovalSvc) ActOnRequest(id string, caller approval.CallerContext, req *approval.DecisionInput) (*approval.ApprovalRequest, error) {
	ar, ok := m.requests[id]
	if !ok {
		return nil, errors.New("approval request not found")
	}
	if ar.Status != approval.RequestStatusPending {
		return nil, errors.New("not pending")
	}
	idx := -1
	for i := range ar.Steps {
		if ar.Steps[i].Level == ar.CurrentLevel && ar.Steps[i].Status == approval.StepStatusPending {
			idx = i
			break
		}
	}
	if idx == -1 {
		return nil, errors.New("no pending step")
	}
	step := &ar.Steps[idx]
	if step.ApproverType == approval.ApproverTypeRole && (step.ApproverRoleId == nil || !strings.EqualFold(*step.ApproverRoleId, caller.Role)) {
		return nil, errors.New("forbidden: you are not the assigned approver")
	}
	now := time.Now()
	step.ActedByName = caller.Name
	step.ActionNote = req.Note
	step.ActedAt = &now
	switch strings.ToLower(req.Decision) {
	case "approve", "approved":
		step.Status = approval.StepStatusApproved
		if idx+1 < len(ar.Steps) {
			ar.Steps[idx+1].Status = approval.StepStatusPending
			ar.CurrentLevel = ar.Steps[idx+1].Level
		} else {
			ar.Status = approval.RequestStatusApproved
			ar.CompletedAt = &now
		}
	case "reject", "rejected":
		step.Status = approval.StepStatusRejected
		ar.Status = approval.RequestStatusRejected
		ar.CompletedAt = &now
	default:
		return nil, errors.New("invalid decision")
	}
	return m.GetRequestById(id)
}
func (m *mockApprovalSvc) CancelRequest(id string) (*approval.ApprovalRequest, error) {
	ar, ok := m.requests[id]
	if !ok {
		return nil, errors.New("approval request not found")
	}
	ar.Status = approval.RequestStatusCancelled
	return m.GetRequestById(id)
}

// --- In-memory mock repos ---

type mockPRRepo struct {
	products   map[string]string
	warehouses map[string]bool
	prs        map[string]*purchase_request.PurchaseRequest
	approval   *mockApprovalSvc
}

func (m *mockPRRepo) ProductUnit(id string) (bool, string, error) { u, ok := m.products[id]; return ok, u, nil }
func (m *mockPRRepo) WarehouseExists(id string) (bool, error)     { return m.warehouses[id], nil }
func (m *mockPRRepo) List(filter purchase_request.Filter) ([]purchase_request.PurchaseRequest, error) {
	var out []purchase_request.PurchaseRequest
	for _, pr := range m.prs {
		out = append(out, *pr)
	}
	return out, nil
}
func (m *mockPRRepo) GetById(id string) (*purchase_request.PurchaseRequest, error) {
	pr, ok := m.prs[id]
	if !ok {
		return nil, errors.New("purchase request not found")
	}
	cp := *pr
	cp.Items = append([]purchase_request.PurchaseRequestItem(nil), pr.Items...)
	if pr.ApprovalRequestId != nil && m.approval != nil {
		if ar, err := m.approval.GetRequestById(*pr.ApprovalRequestId); err == nil {
			cp.ApprovalRequest = ar
		}
	}
	return &cp, nil
}
func (m *mockPRRepo) CountByDate(string) (int64, error) { return int64(len(m.prs)), nil }
func (m *mockPRRepo) Create(pr *purchase_request.PurchaseRequest) error {
	cp := *pr
	cp.Items = append([]purchase_request.PurchaseRequestItem(nil), pr.Items...)
	m.prs[pr.Id] = &cp
	return nil
}
func (m *mockPRRepo) Update(pr *purchase_request.PurchaseRequest, replaceItems bool) error {
	existing := m.prs[pr.Id]
	cp := *pr
	if !replaceItems {
		cp.Items = existing.Items
	} else {
		cp.Items = append([]purchase_request.PurchaseRequestItem(nil), pr.Items...)
	}
	m.prs[pr.Id] = &cp
	return nil
}
func (m *mockPRRepo) Delete(id string) error { delete(m.prs, id); return nil }

type mockPORepo struct {
	products   map[string]string
	warehouses map[string]bool
	pos        map[string]*purchase_order.PurchaseOrder
	approval   *mockApprovalSvc
}

func (m *mockPORepo) ProductUnit(id string) (bool, string, error) { u, ok := m.products[id]; return ok, u, nil }
func (m *mockPORepo) WarehouseExists(id string) (bool, error)     { return m.warehouses[id], nil }
func (m *mockPORepo) List(filter purchase_order.Filter) ([]purchase_order.PurchaseOrder, error) {
	var out []purchase_order.PurchaseOrder
	for _, po := range m.pos {
		out = append(out, *po)
	}
	return out, nil
}
func (m *mockPORepo) GetById(id string) (*purchase_order.PurchaseOrder, error) {
	po, ok := m.pos[id]
	if !ok {
		return nil, errors.New("purchase order not found")
	}
	cp := *po
	cp.Items = append([]purchase_order.PurchaseOrderItem(nil), po.Items...)
	if po.ApprovalRequestId != nil && m.approval != nil {
		if ar, err := m.approval.GetRequestById(*po.ApprovalRequestId); err == nil {
			cp.ApprovalRequest = ar
		}
	}
	return &cp, nil
}
func (m *mockPORepo) CountByDate(string) (int64, error) { return int64(len(m.pos)), nil }
func (m *mockPORepo) Create(po *purchase_order.PurchaseOrder) error {
	cp := *po
	cp.Items = append([]purchase_order.PurchaseOrderItem(nil), po.Items...)
	m.pos[po.Id] = &cp
	return nil
}
func (m *mockPORepo) Update(po *purchase_order.PurchaseOrder, replaceItems bool) error {
	existing := m.pos[po.Id]
	cp := *po
	if !replaceItems {
		cp.Items = existing.Items
	} else {
		cp.Items = append([]purchase_order.PurchaseOrderItem(nil), po.Items...)
	}
	m.pos[po.Id] = &cp
	return nil
}
func (m *mockPORepo) Delete(id string) error { delete(m.pos, id); return nil }

type mockPIRepo struct {
	products   map[string]string
	warehouses map[string]bool
	pis        map[string]*purchase_invoice.PurchaseInvoice
	approval   *mockApprovalSvc
}

func (m *mockPIRepo) ProductUnit(id string) (bool, string, error) { u, ok := m.products[id]; return ok, u, nil }
func (m *mockPIRepo) WarehouseExists(id string) (bool, error)     { return m.warehouses[id], nil }
func (m *mockPIRepo) List(filter purchase_invoice.Filter) ([]purchase_invoice.PurchaseInvoice, error) {
	var out []purchase_invoice.PurchaseInvoice
	for _, pi := range m.pis {
		out = append(out, *pi)
	}
	return out, nil
}
func (m *mockPIRepo) GetById(id string) (*purchase_invoice.PurchaseInvoice, error) {
	pi, ok := m.pis[id]
	if !ok {
		return nil, errors.New("purchase invoice not found")
	}
	cp := *pi
	cp.Items = append([]purchase_invoice.PurchaseInvoiceItem(nil), pi.Items...)
	if pi.ApprovalRequestId != nil && m.approval != nil {
		if ar, err := m.approval.GetRequestById(*pi.ApprovalRequestId); err == nil {
			cp.ApprovalRequest = ar
		}
	}
	return &cp, nil
}
func (m *mockPIRepo) CountByDate(string) (int64, error) { return int64(len(m.pis)), nil }
func (m *mockPIRepo) Create(pi *purchase_invoice.PurchaseInvoice) error {
	cp := *pi
	cp.Items = append([]purchase_invoice.PurchaseInvoiceItem(nil), pi.Items...)
	m.pis[pi.Id] = &cp
	return nil
}
func (m *mockPIRepo) Update(pi *purchase_invoice.PurchaseInvoice, replaceItems bool) error {
	existing := m.pis[pi.Id]
	cp := *pi
	if !replaceItems {
		cp.Items = existing.Items
	} else {
		cp.Items = append([]purchase_invoice.PurchaseInvoiceItem(nil), pi.Items...)
	}
	m.pis[pi.Id] = &cp
	return nil
}
func (m *mockPIRepo) Delete(id string) error { delete(m.pis, id); return nil }

func TestPurchasingApprovalChain(t *testing.T) {
	gin.SetMode(gin.TestMode)
	roleManager := "manager"
	roleFinance := "finance"
	products := map[string]string{"prod-towel": "pcs", "prod-soap": "btl"}
	warehouses := map[string]bool{"wh-main": true}

	aprSvc := newMockApprovalSvc()
	aprSvc.setWorkflow(&approval.ApprovalWorkflow{
		Id: "wf-pr", Module: "purchasing", SubModule: "pr", Name: "PR", IsActive: true,
		Levels: []approval.ApprovalWorkflowLevel{
			{Level: 1, Name: "L1 Manager", ApproverType: approval.ApproverTypeRole, ApproverRoleId: &roleManager, ApproverName: "Manager", IsActive: true},
		},
	})
	aprSvc.setWorkflow(&approval.ApprovalWorkflow{
		Id: "wf-po", Module: "purchasing", SubModule: "po", Name: "PO", IsActive: true,
		Levels: []approval.ApprovalWorkflowLevel{
			{Level: 1, Name: "L1 Manager", ApproverType: approval.ApproverTypeRole, ApproverRoleId: &roleManager, ApproverName: "Manager", IsActive: true},
			{Level: 2, Name: "L2 Finance", ApproverType: approval.ApproverTypeRole, ApproverRoleId: &roleFinance, ApproverName: "Finance", IsActive: true},
		},
	})
	aprSvc.setWorkflow(&approval.ApprovalWorkflow{
		Id: "wf-pi", Module: "purchasing", SubModule: "pi", Name: "PI", IsActive: true,
		Levels: []approval.ApprovalWorkflowLevel{
			{Level: 1, Name: "L1 Manager", ApproverType: approval.ApproverTypeRole, ApproverRoleId: &roleManager, ApproverName: "Manager", IsActive: true},
			{Level: 2, Name: "L2 Finance", ApproverType: approval.ApproverTypeRole, ApproverRoleId: &roleFinance, ApproverName: "Finance", IsActive: true},
		},
	})

	prSvc := purchase_request.NewService(&mockPRRepo{products: products, warehouses: warehouses, prs: make(map[string]*purchase_request.PurchaseRequest), approval: aprSvc}, aprSvc)
	poSvc := purchase_order.NewService(&mockPORepo{products: products, warehouses: warehouses, pos: make(map[string]*purchase_order.PurchaseOrder), approval: aprSvc}, prSvc, aprSvc)
	piSvc := purchase_invoice.NewService(&mockPIRepo{products: products, warehouses: warehouses, pis: make(map[string]*purchase_invoice.PurchaseInvoice), approval: aprSvc}, poSvc, aprSvc)

	prH := purchase_request.NewHandler(prSvc)
	poH := purchase_order.NewHandler(poSvc)
	piH := purchase_invoice.NewHandler(piSvc)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		role := c.GetHeader("X-Test-Role")
		if role == "" {
			role = "inventory"
		}
		c.Set("user_id", role+"-1")
		c.Set("name", strings.ToUpper(role)+" User")
		c.Set("role", role)
		c.Next()
	})
	r.POST("/purchase-requests", prH.Create)
	r.POST("/purchase-requests/:id/submit", prH.Submit)
	r.POST("/purchase-requests/:id/approval", prH.ActOnApproval)
	r.POST("/purchase-orders", poH.Create)
	r.POST("/purchase-orders/:id/approval", poH.ActOnApproval)
	r.POST("/purchase-invoices", piH.Create)
	r.POST("/purchase-invoices/:id/submit", piH.Submit)
	r.POST("/purchase-invoices/:id/approval", piH.ActOnApproval)
	r.GET("/purchase-invoices/:id/print", piH.Print)

	// 1. Create PR
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/purchase-requests", bytes.NewBufferString(`{"warehouse_id":"wh-main","items":[{"product_id":"prod-towel","quantity":50}]}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreatePR expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var prResp struct{ Data purchase_request.PurchaseRequest `json:"data"` }
	_ = json.Unmarshal(w.Body.Bytes(), &prResp)
	pr := prResp.Data

	// 2. PO from unapproved PR blocked (403)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/purchase-orders", bytes.NewBufferString(`{"purchase_request_id":"`+pr.Id+`","supplier_name":"PT Linen Jaya","items":[{"product_id":"prod-towel","quantity":50,"unit_price":20000}]}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("PO from draft PR expected 403, got %d", w.Code)
	}

	// 3. Submit & approve PR (L1 Manager)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/purchase-requests/"+pr.Id+"/submit", nil))
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/purchase-requests/"+pr.Id+"/approval", bytes.NewBufferString(`{"decision":"approve"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-Role", "manager")
	r.ServeHTTP(w, req)
	_ = json.Unmarshal(w.Body.Bytes(), &prResp)
	if prResp.Data.Status != common.StatusApproved {
		t.Fatalf("expected PR approved, got %s", prResp.Data.Status)
	}

	// 4. Create PO from approved PR with auto_submit -> approve L1 Manager -> approve L2 Finance
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/purchase-orders", bytes.NewBufferString(`{"purchase_request_id":"`+pr.Id+`","warehouse_id":"wh-main","supplier_name":"PT Linen Jaya","auto_submit":true,"items":[{"product_id":"prod-towel","quantity":50,"unit_price":20000}]}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	var poResp struct{ Data purchase_order.PurchaseOrder `json:"data"` }
	_ = json.Unmarshal(w.Body.Bytes(), &poResp)
	po := poResp.Data

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/purchase-orders/"+po.Id+"/approval", bytes.NewBufferString(`{"decision":"approve"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-Role", "manager")
	r.ServeHTTP(w, req)

	// PI from partially approved PO blocked (403)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/purchase-invoices", bytes.NewBufferString(`{"purchase_order_id":"`+po.Id+`","supplier_name":"PT Linen Jaya","items":[{"product_id":"prod-towel","quantity":50,"unit_price":20000}]}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("PI from partially approved PO expected 403, got %d", w.Code)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/purchase-orders/"+po.Id+"/approval", bytes.NewBufferString(`{"decision":"approve"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-Role", "finance")
	r.ServeHTTP(w, req)
	_ = json.Unmarshal(w.Body.Bytes(), &poResp)
	if poResp.Data.Status != common.StatusApproved {
		t.Fatalf("expected PO approved, got %s", poResp.Data.Status)
	}

	// 5. Create PI from approved PO -> Print blocked until L2 Finance approves -> Print succeeds
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/purchase-invoices", bytes.NewBufferString(`{"purchase_order_id":"`+po.Id+`","supplier_name":"PT Linen Jaya","supplier_invoice_no":"INV-001","items":[{"product_id":"prod-towel","quantity":50,"unit_price":20000}]}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	var piResp struct{ Data purchase_invoice.PurchaseInvoice `json:"data"` }
	_ = json.Unmarshal(w.Body.Bytes(), &piResp)
	pi := piResp.Data

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/purchase-invoices/"+pi.Id+"/submit", nil))
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/purchase-invoices/"+pi.Id+"/approval", bytes.NewBufferString(`{"decision":"approve"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-Role", "manager")
	r.ServeHTTP(w, req)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/purchase-invoices/"+pi.Id+"/print", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("print PI after L1 only expected 403, got %d", w.Code)
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/purchase-invoices/"+pi.Id+"/approval", bytes.NewBufferString(`{"decision":"approve"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-Role", "finance")
	r.ServeHTTP(w, req)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/purchase-invoices/"+pi.Id+"/print", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("print PI after final approval expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Stub DB smoke check
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB: %v", err)
	}
	state.QueueResult([]string{"id", "pr_no", "status"}, [][]driver.Value{{"pr-1", "PR-20270102-001", "draft"}})
	if list, err := purchase_request.NewRepository(db).List(purchase_request.Filter{Status: "draft"}); err != nil || len(list) != 1 {
		t.Fatalf("ListPRs failed: %v %v", list, err)
	}
}
