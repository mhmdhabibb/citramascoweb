package approval

import (
	"bytes"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type mockRepo struct {
	workflows map[string]*ApprovalWorkflow
	requests  map[string]*ApprovalRequest
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		workflows: make(map[string]*ApprovalWorkflow),
		requests:  make(map[string]*ApprovalRequest),
	}
}

func sortLevels(levels []ApprovalWorkflowLevel) []ApprovalWorkflowLevel {
	cp := append([]ApprovalWorkflowLevel(nil), levels...)
	sort.Slice(cp, func(i, j int) bool { return cp[i].Level < cp[j].Level })
	return cp
}

func sortSteps(steps []ApprovalRequestStep) []ApprovalRequestStep {
	cp := append([]ApprovalRequestStep(nil), steps...)
	sort.Slice(cp, func(i, j int) bool { return cp[i].Level < cp[j].Level })
	return cp
}

func (m *mockRepo) ListWorkflows(module, subModule string, activeOnly bool) ([]ApprovalWorkflow, error) {
	var out []ApprovalWorkflow
	for _, wf := range m.workflows {
		if module != "" && !strings.EqualFold(wf.Module, module) {
			continue
		}
		if subModule != "" && !strings.EqualFold(wf.SubModule, subModule) {
			continue
		}
		if activeOnly && !wf.IsActive {
			continue
		}
		cp := *wf
		cp.Levels = sortLevels(wf.Levels)
		out = append(out, cp)
	}
	return out, nil
}

func (m *mockRepo) GetWorkflowById(id string) (*ApprovalWorkflow, error) {
	wf, ok := m.workflows[id]
	if !ok {
		return nil, errors.New("approval workflow not found")
	}
	cp := *wf
	cp.Levels = sortLevels(wf.Levels)
	return &cp, nil
}

func (m *mockRepo) GetWorkflowByModule(module, subModule string) (*ApprovalWorkflow, error) {
	for _, wf := range m.workflows {
		if strings.EqualFold(wf.Module, module) && strings.EqualFold(wf.SubModule, subModule) {
			cp := *wf
			cp.Levels = sortLevels(wf.Levels)
			return &cp, nil
		}
	}
	return nil, errors.New("approval workflow not configured for this module/sub-module")
}

func (m *mockRepo) CreateWorkflow(wf *ApprovalWorkflow) error {
	cp := *wf
	cp.Levels = sortLevels(wf.Levels)
	m.workflows[wf.Id] = &cp
	return nil
}

func (m *mockRepo) UpdateWorkflow(wf *ApprovalWorkflow) error {
	existing := m.workflows[wf.Id]
	cp := *wf
	cp.Levels = sortLevels(existing.Levels)
	m.workflows[wf.Id] = &cp
	return nil
}

func (m *mockRepo) DeleteWorkflow(id string) error {
	delete(m.workflows, id)
	return nil
}

func (m *mockRepo) ReplaceWorkflowLevels(workflowId string, levels []ApprovalWorkflowLevel) error {
	wf := m.workflows[workflowId]
	wf.Levels = sortLevels(levels)
	return nil
}

func (m *mockRepo) GetLevelById(workflowId, levelId string) (*ApprovalWorkflowLevel, error) {
	wf, ok := m.workflows[workflowId]
	if !ok {
		return nil, errors.New("approval workflow level not found")
	}
	for _, l := range wf.Levels {
		if l.Id == levelId {
			cp := l
			return &cp, nil
		}
	}
	return nil, errors.New("approval workflow level not found")
}

func (m *mockRepo) CreateLevel(level *ApprovalWorkflowLevel) error {
	wf := m.workflows[level.WorkflowId]
	wf.Levels = append(wf.Levels, *level)
	return nil
}

func (m *mockRepo) UpdateLevel(level *ApprovalWorkflowLevel) error {
	wf := m.workflows[level.WorkflowId]
	for i := range wf.Levels {
		if wf.Levels[i].Id == level.Id {
			wf.Levels[i] = *level
			return nil
		}
	}
	return nil
}

func (m *mockRepo) DeleteLevel(workflowId, levelId string) error {
	wf := m.workflows[workflowId]
	var next []ApprovalWorkflowLevel
	for _, l := range wf.Levels {
		if l.Id != levelId {
			next = append(next, l)
		}
	}
	wf.Levels = next
	return nil
}

func (m *mockRepo) ListRequests(filter RequestFilter) ([]ApprovalRequest, error) {
	var out []ApprovalRequest
	for _, r := range m.requests {
		if filter.Module != "" && !strings.EqualFold(r.Module, filter.Module) {
			continue
		}
		if filter.SubModule != "" && !strings.EqualFold(r.SubModule, filter.SubModule) {
			continue
		}
		if filter.Status != "" && !strings.EqualFold(filter.Status, "all") && !strings.EqualFold(r.Status, filter.Status) {
			continue
		}
		if filter.TargetId != "" && r.TargetId != filter.TargetId {
			continue
		}
		cp := *r
		cp.Steps = sortSteps(r.Steps)
		out = append(out, cp)
	}
	return out, nil
}

func (m *mockRepo) ListPendingForApprover(caller CallerContext, isAdmin bool) ([]ApprovalRequest, error) {
	var out []ApprovalRequest
	for _, r := range m.requests {
		if r.Status != RequestStatusPending {
			continue
		}
		steps := sortSteps(r.Steps)
		for i := range steps {
			s := &steps[i]
			if s.Level == r.CurrentLevel && s.Status == StepStatusPending && (isAdmin || isAuthorizedForStep(s, caller)) {
				cp := *r
				cp.Steps = steps
				out = append(out, cp)
				break
			}
		}
	}
	return out, nil
}

func (m *mockRepo) GetRequestById(id string) (*ApprovalRequest, error) {
	r, ok := m.requests[id]
	if !ok {
		return nil, errors.New("approval request not found")
	}
	cp := *r
	cp.Steps = sortSteps(r.Steps)
	return &cp, nil
}

func (m *mockRepo) CountRequestsByDate(datePrefix string) (int64, error) {
	return int64(len(m.requests)), nil
}

func (m *mockRepo) CreateRequest(req *ApprovalRequest) error {
	cp := *req
	cp.Steps = sortSteps(req.Steps)
	m.requests[req.Id] = &cp
	return nil
}

func (m *mockRepo) UpdateRequestAndSteps(req *ApprovalRequest, steps []ApprovalRequestStep) error {
	cp := *req
	cp.Steps = sortSteps(steps)
	m.requests[req.Id] = &cp
	return nil
}

func ptr(s string) *string { return &s }

func TestUnlimitedLevelsApprovalWorkflow(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	// 1. Create workflow with 12 levels (more than 10!)
	levels := make([]LevelInput, 0, 12)
	for i := 1; i <= 12; i++ {
		uid := fmt.Sprintf("user-%d", i)
		levels = append(levels, LevelInput{
			Level:          i,
			Name:           fmt.Sprintf("Approver Level %d", i),
			ApproverType:   ApproverTypeUser,
			ApproverUserId: &uid,
			ApproverName:   fmt.Sprintf("Staff %d", i),
		})
	}

	wf, err := svc.CreateWorkflow("admin-1", &CreateWorkflowRequest{
		Module:      "finance",
		Name:        "Finance Multi-Level Approval",
		Description: "12-level unlimited chain",
		Levels:      levels,
	})
	if err != nil {
		t.Fatalf("CreateWorkflow 12 levels failed: %v", err)
	}
	if len(wf.Levels) != 12 {
		t.Fatalf("expected 12 levels, got %d", len(wf.Levels))
	}

	// 2. Append level 13 using department approver (by department_id + name)
	lvl13, err := svc.AddLevel(wf.Id, &LevelInput{
		Name:                   "Finance Department Final Approval",
		ApproverType:           ApproverTypeDepartment,
		ApproverDepartmentId:   ptr("dept-finance"),
		ApproverDepartmentName: "Finance",
	})
	if err != nil || lvl13.Level != 13 || lvl13.ApproverType != ApproverTypeDepartment {
		t.Fatalf("expected appended department level 13, got lvl=%+v err=%v", lvl13, err)
	}

	// 3. Submit request into the 13-level workflow
	ar, err := svc.SubmitRequest("req-1", "Requester", &SubmitRequestInput{
		Module:   "finance",
		TargetId: "INV-001",
		Title:    "Purchase Invoice #INV-001",
	})
	if err != nil {
		t.Fatalf("SubmitRequest failed: %v", err)
	}
	if ar.TotalLevels != 13 || ar.CurrentLevel != 1 || ar.Status != RequestStatusPending {
		t.Fatalf("unexpected submitted request: total=%d current=%d status=%s", ar.TotalLevels, ar.CurrentLevel, ar.Status)
	}

	// 4. Unauthorized user cannot approve level 1
	if _, err := svc.ActOnRequest(ar.Id, CallerContext{UserId: "user-2", Role: "staff", Name: "Wrong User"}, &DecisionInput{Decision: "approve"}); err == nil || !strings.Contains(strings.ToLower(err.Error()), "forbidden") {
		t.Fatalf("expected forbidden for wrong approver at level 1, got %v", err)
	}

	// 5. Walk through ALL 12 user levels sequentially
	for i := 1; i <= 12; i++ {
		uid := fmt.Sprintf("user-%d", i)
		caller := CallerContext{UserId: uid, Role: "staff", Name: fmt.Sprintf("Staff %d", i)}
		inbox, err := svc.ListPendingForApprover(caller)
		if err != nil || len(inbox) != 1 {
			t.Fatalf("expected user-%d to have 1 pending item, got len=%d err=%v", i, len(inbox), err)
		}
		updated, err := svc.ActOnRequest(ar.Id, caller, &DecisionInput{
			Decision: "approve",
			Note:     fmt.Sprintf("OK L%d", i),
		})
		if err != nil {
			t.Fatalf("level %d approve failed: %v", i, err)
		}
		if updated.CurrentLevel != i+1 || updated.Status != RequestStatusPending {
			t.Fatalf("after level %d expected current=%d pending, got current=%d status=%s", i, i+1, updated.CurrentLevel, updated.Status)
		}
	}

	// 6. Wrong department cannot approve level 13
	wrongDept := CallerContext{UserId: "hk-1", Role: "housekeeping", Name: "HK Staff", DepartmentId: "dept-hk", DepartmentName: "Housekeeping"}
	if _, err := svc.ActOnRequest(ar.Id, wrongDept, &DecisionInput{Decision: "approve"}); err == nil || !strings.Contains(strings.ToLower(err.Error()), "forbidden") {
		t.Fatalf("expected forbidden for wrong department at level 13, got %v", err)
	}

	// Final level 13 approved by matching department "Finance"
	finDept := CallerContext{UserId: "fin-9", Role: "finance", Name: "Finance Head", DepartmentId: "dept-finance", DepartmentName: "Finance"}
	if inbox, err := svc.ListPendingForApprover(finDept); err != nil || len(inbox) != 1 {
		t.Fatalf("expected Finance department to see 1 pending item, got len=%d err=%v", len(inbox), err)
	}
	final, err := svc.ActOnRequest(ar.Id, finDept, &DecisionInput{Decision: "approve", Note: "Approved"})
	if err != nil {
		t.Fatalf("level 13 approve failed: %v", err)
	}
	if final.Status != RequestStatusApproved || final.CompletedAt == nil {
		t.Fatalf("expected final status approved, got %s", final.Status)
	}

	// 7. Rejection mid-chain skips remaining waiting steps
	ar2, err := svc.SubmitRequest("req-2", "Requester 2", &SubmitRequestInput{
		Module:   "finance",
		TargetId: "INV-002",
	})
	if err != nil {
		t.Fatalf("SubmitRequest #2 failed: %v", err)
	}
	rej, err := svc.ActOnRequest(ar2.Id, CallerContext{UserId: "user-1", Role: "staff", Name: "Staff 1"}, &DecisionInput{Decision: "reject", Note: "Missing receipt"})
	if err != nil {
		t.Fatalf("reject failed: %v", err)
	}
	if rej.Status != RequestStatusRejected {
		t.Fatalf("expected rejected, got %s", rej.Status)
	}
	for _, s := range rej.Steps {
		if s.Level == 1 && s.Status != StepStatusRejected {
			t.Errorf("expected level 1 rejected, got %s", s.Status)
		}
		if s.Level > 1 && s.Status != StepStatusSkipped {
			t.Errorf("expected level %d skipped, got %s", s.Level, s.Status)
		}
	}
}

func TestApprovalHandlersAndRepository(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newMockRepo()
	h := NewHandler(NewService(repo))

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", "admin-1")
		c.Set("role", "admin")
		c.Set("name", "Admin")
		c.Next()
	})
	r.GET("/approvals/modules", h.ListModules)
	r.GET("/approvals/workflows", h.ListWorkflows)
	r.POST("/approvals/workflows", h.CreateWorkflow)
	r.POST("/approvals/workflows/:id/levels", h.AddLevel)
	r.POST("/approvals/requests", h.SubmitRequest)
	r.GET("/approvals/requests/pending-for-me", h.ListPendingForMe)
	r.POST("/approvals/requests/:id/action", h.ActOnRequest)
	r.PATCH("/approvals/requests/:id/cancel", h.CancelRequest)

	// Modules dropdown includes approval module itself
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/approvals/modules", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"approval"`) {
		t.Fatalf("ListModules failed: %d %s", w.Code, w.Body.String())
	}

	// Create workflow via HTTP
	wfBody := `{"module":"inventory","name":"Stock Adjustment","levels":[{"level":1,"approver_type":"role","approver_role_id":"manager","approver_name":"Manager"}]}`
	w = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/approvals/workflows", bytes.NewBufferString(wfBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateWorkflow expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var wfResp struct {
		Data ApprovalWorkflow `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &wfResp)

	// Submit request via HTTP
	subBody := `{"module":"inventory","target_id":"ADJ-1","title":"Adjust towel stock"}`
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/approvals/requests", bytes.NewBufferString(subBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("SubmitRequest expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var arResp struct {
		Data ApprovalRequest `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &arResp)

	// Admin pending inbox sees it
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/approvals/requests/pending-for-me", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), arResp.Data.Id) {
		t.Fatalf("ListPendingForMe failed: %d %s", w.Code, w.Body.String())
	}

	// Admin approves via HTTP
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/approvals/requests/"+arResp.Data.Id+"/action", bytes.NewBufferString(`{"decision":"approve","note":"ok"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"approved"`) {
		t.Fatalf("ActOnRequest expected 200 approved, got %d: %s", w.Code, w.Body.String())
	}

	// Repository stub DB smoke check
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB: %v", err)
	}
	dbRepo := NewRepository(db)
	state.QueueResult([]string{"id", "module", "sub_module", "name"}, [][]driver.Value{{"wf-1", "inventory", "adjustment", "Stock"}})
	if list, err := dbRepo.ListWorkflows("inventory", "adjustment", true); err != nil || len(list) != 1 {
		t.Fatalf("ListWorkflows failed: %v %v", list, err)
	}
	state.QueueResult([]string{"id", "request_no", "module", "sub_module", "status"}, [][]driver.Value{{"ar-1", "APR-20261230-001", "inventory", "adjustment", "pending"}})
	if reqs, err := dbRepo.ListRequests(RequestFilter{Module: "inventory", SubModule: "adjustment", Status: "pending"}); err != nil || len(reqs) != 1 {
		t.Fatalf("ListRequests failed: %v %v", reqs, err)
	}
}

func TestMultipleSubModulesUnderOneModule(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	// Configure default + 2 distinct sub-module workflows under "housekeeping"
	if _, err := svc.CreateWorkflow("admin-1", &CreateWorkflowRequest{
		Module: "housekeeping",
		Name:   "HK Default Flow",
		Levels: []LevelInput{{Level: 1, ApproverType: ApproverTypeDepartment, ApproverDepartmentName: "Housekeeping"}},
	}); err != nil {
		t.Fatalf("create default hk workflow failed: %v", err)
	}
	if _, err := svc.CreateWorkflow("admin-1", &CreateWorkflowRequest{
		Module:    "housekeeping",
		SubModule: "room_supply",
		Name:      "Room Supply Approval",
		Levels: []LevelInput{
			{Level: 1, ApproverType: ApproverTypeUser, ApproverUserId: ptr("spv-hk"), ApproverName: "HK Spv"},
			{Level: 2, ApproverType: ApproverTypeDepartment, ApproverDepartmentName: "Manager"},
		},
	}); err != nil {
		t.Fatalf("create room_supply sub-module workflow failed: %v", err)
	}
	if _, err := svc.CreateWorkflow("admin-1", &CreateWorkflowRequest{
		Module:    "housekeeping",
		SubModule: "area_checklist",
		Name:      "Area Checklist Approval",
		Levels: []LevelInput{
			{Level: 1, ApproverType: ApproverTypeUser, ApproverUserId: ptr("mgr-1"), ApproverName: "Manager"},
		},
	}); err != nil {
		t.Fatalf("create area_checklist sub-module workflow failed: %v", err)
	}

	// Duplicate (module, sub_module) must be rejected
	if _, err := svc.CreateWorkflow("admin-1", &CreateWorkflowRequest{
		Module:    "housekeeping",
		SubModule: "room_supply",
		Levels:    []LevelInput{{Level: 1, ApproverType: ApproverTypeUser, ApproverUserId: ptr("u1")}},
	}); err == nil {
		t.Fatal("expected duplicate (module, sub_module) error")
	}

	// Listing all workflows under "housekeeping" returns all 3
	list, err := svc.ListWorkflows("housekeeping", "", false)
	if err != nil || len(list) != 3 {
		t.Fatalf("expected 3 workflows under housekeeping, got len=%d err=%v", len(list), err)
	}

	// Submitting to room_supply uses its 2-level workflow
	ar1, err := svc.SubmitRequest("hk-1", "HK Staff", &SubmitRequestInput{
		Module:    "housekeeping",
		SubModule: "room_supply",
		TargetId:  "RS-1",
	})
	if err != nil || ar1.TotalLevels != 2 || ar1.SubModule != "room_supply" {
		t.Fatalf("unexpected room_supply request: %+v err=%v", ar1, err)
	}

	// Submitting to an unconfigured sub-module ("ooo_ticket") falls back to module-wide default ("")
	ar2, err := svc.SubmitRequest("hk-1", "HK Staff", &SubmitRequestInput{
		Module:    "housekeeping",
		SubModule: "ooo_ticket",
		TargetId:  "OOO-1",
	})
	if err != nil || ar2.TotalLevels != 1 || ar2.SubModule != "ooo_ticket" {
		t.Fatalf("expected fallback to default hk workflow (1 level), got %+v err=%v", ar2, err)
	}
}
