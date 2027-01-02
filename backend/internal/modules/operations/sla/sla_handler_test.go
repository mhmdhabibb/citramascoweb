package sla

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type mockSLARepo struct {
	policies  map[string]*SLAPolicy
	tasks     map[string]*OperationalTask
	snapshots []StaffSLAPerformanceDaily
	cleaned   []string
	err       error
}

func newMockSLARepo() *mockSLARepo {
	return &mockSLARepo{
		policies: make(map[string]*SLAPolicy),
		tasks:    make(map[string]*OperationalTask),
	}
}

func (m *mockSLARepo) FindPolicies() ([]SLAPolicy, error) {
	if m.err != nil {
		return nil, m.err
	}
	out := make([]SLAPolicy, 0, len(m.policies))
	for _, p := range m.policies {
		out = append(out, *p)
	}
	return out, nil
}
func (m *mockSLARepo) FindPolicyById(id string) (*SLAPolicy, error) {
	if m.err != nil {
		return nil, m.err
	}
	p, ok := m.policies[id]
	if !ok {
		return nil, errors.New("policy not found")
	}
	cp := *p
	return &cp, nil
}
func (m *mockSLARepo) CreatePolicy(p *SLAPolicy) error {
	if m.err != nil {
		return m.err
	}
	cp := *p
	m.policies[p.Id] = &cp
	return nil
}
func (m *mockSLARepo) UpdatePolicy(p *SLAPolicy) error {
	if m.err != nil {
		return m.err
	}
	cp := *p
	m.policies[p.Id] = &cp
	return nil
}
func (m *mockSLARepo) DeletePolicy(id string) error {
	if m.err != nil {
		return m.err
	}
	delete(m.policies, id)
	return nil
}
func (m *mockSLARepo) FindTasks(status, taskType, assignedTo string, limit, offset int) ([]OperationalTask, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}
	var out []OperationalTask
	for _, t := range m.tasks {
		out = append(out, *t)
	}
	return out, int64(len(out)), nil
}
func (m *mockSLARepo) FindTaskById(id string) (*OperationalTask, error) {
	if m.err != nil {
		return nil, m.err
	}
	t, ok := m.tasks[id]
	if !ok {
		return nil, errors.New("task not found")
	}
	cp := *t
	return &cp, nil
}
func (m *mockSLARepo) CreateTask(t *OperationalTask) error {
	if m.err != nil {
		return m.err
	}
	cp := *t
	m.tasks[t.Id] = &cp
	return nil
}
func (m *mockSLARepo) UpdateTask(t *OperationalTask) error {
	if m.err != nil {
		return m.err
	}
	cp := *t
	m.tasks[t.Id] = &cp
	return nil
}
func (m *mockSLARepo) DeleteTask(id string) error {
	delete(m.tasks, id)
	return m.err
}
func (m *mockSLARepo) FindPerformanceSnapshots(startDate, endDate string) ([]StaffSLAPerformanceDaily, error) {
	return m.snapshots, m.err
}
func (m *mockSLARepo) SavePerformanceSnapshot(snap *StaffSLAPerformanceDaily) error {
	m.snapshots = append(m.snapshots, *snap)
	return m.err
}
func (m *mockSLARepo) MarkRoomUnitVacantClean(roomUnitId string) error {
	m.cleaned = append(m.cleaned, roomUnitId)
	return nil
}

func setupSLARouter(h *SLAHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", "user-1")
		c.Next()
	})
	r.GET("/policies", h.GetPolicies)
	r.POST("/policies", h.CreatePolicy)
	r.PUT("/policies/:id", h.UpdatePolicy)
	r.DELETE("/policies/:id", h.DeletePolicy)
	r.GET("/tasks", h.GetTasks)
	r.GET("/tasks/:id", h.GetTaskById)
	r.POST("/tasks", h.CreateTask)
	r.POST("/tasks/:id/assign", h.AssignTask)
	r.PUT("/tasks/:id/status", h.UpdateTaskStatus)
	r.GET("/performance", h.GetPerformance)
	return r
}

func execSLAReq(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestSLAService_PoliciesAndTasks(t *testing.T) {
	repo := newMockSLARepo()
	svc := NewSLAService(repo)

	p, err := svc.CreatePolicy(&CreateSLAPolicyRequest{
		Name: "Cleaning", Category: "housekeeping", Priority: "high",
		TargetResponseMinutes: 10, TargetResolutionMinutes: 30, IsActive: true,
	})
	if err != nil {
		t.Fatalf("CreatePolicy failed: %v", err)
	}
	if _, err := svc.GetPolicyById(p.Id); err != nil {
		t.Fatalf("GetPolicyById failed: %v", err)
	}
	if list, err := svc.GetPolicies(); err != nil || len(list) != 1 {
		t.Fatalf("GetPolicies failed: %v", err)
	}
	updated, err := svc.UpdatePolicy(p.Id, &UpdateSLAPolicyRequest{
		Name: "Cleaning Fast", Category: "hk", Priority: "urgent",
		TargetResponseMinutes: 5, TargetResolutionMinutes: 20, IsActive: false,
	})
	if err != nil || updated.Name != "Cleaning Fast" || updated.TargetResolutionMinutes != 20 {
		t.Fatalf("UpdatePolicy failed: %+v err=%v", updated, err)
	}
	if _, err := svc.UpdatePolicy("missing", &UpdateSLAPolicyRequest{}); err == nil {
		t.Errorf("expected error updating missing policy")
	}

	unitId := "unit-101"
	task, err := svc.CreateTask("u1", &CreateOperationalTaskRequest{
		RoomUnitId: &unitId, Title: "Clean 101", TaskType: "cleaning",
	})
	if err != nil || task.Priority != "medium" {
		t.Fatalf("CreateTask failed: %+v err=%v", task, err)
	}
	// Attach policy and backdate CreatedAt to trigger breaches
	repo.tasks[task.Id].SLAPolicy = p
	repo.tasks[task.Id].CreatedAt = time.Now().Add(-60 * time.Minute)

	assigned, err := svc.AssignTask(task.Id, &AssignTaskRequest{AssignedToUserId: "hk-1"})
	if err != nil || !assigned.IsResponseBreached {
		t.Fatalf("AssignTask expected response breach, got %+v err=%v", assigned, err)
	}

	// Update to resolved -> marks cleaning room unit vacant clean and breaches resolution
	repo.tasks[task.Id].SLAPolicy = p
	repo.tasks[task.Id].CreatedAt = time.Now().Add(-60 * time.Minute)
	resolved, err := svc.UpdateTaskStatus(task.Id, &UpdateTaskStatusRequest{Status: "resolved"})
	if err != nil || !resolved.IsResolutionBreached || len(repo.cleaned) != 1 {
		t.Fatalf("UpdateTaskStatus resolved failed: %+v cleaned=%v err=%v", resolved, repo.cleaned, err)
	}
	if _, err := svc.UpdateTaskStatus(task.Id, &UpdateTaskStatusRequest{Status: "inspected"}); err != nil {
		t.Fatalf("UpdateTaskStatus inspected failed: %v", err)
	}

	if _, _, err := svc.GetTasks("", "", "", 0, 0); err != nil {
		t.Fatalf("GetTasks failed: %v", err)
	}
	if _, err := svc.GetDailyPerformance("", ""); err != nil {
		t.Fatalf("GetDailyPerformance failed: %v", err)
	}
	if err := svc.DeletePolicy(p.Id); err != nil {
		t.Fatalf("DeletePolicy failed: %v", err)
	}
}

func TestSLAHandler_AllEndpoints(t *testing.T) {
	repo := newMockSLARepo()
	h := NewSLAHandler(NewSLAService(repo))
	r := setupSLARouter(h)

	if w := execSLAReq(r, "POST", "/policies", `{"name":"P1","category":"hk","priority":"high","target_response_minutes":10,"target_resolution_minutes":30}`); w.Code != http.StatusCreated {
		t.Fatalf("CreatePolicy expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var pId string
	for k := range repo.policies {
		pId = k
	}
	if w := execSLAReq(r, "GET", "/policies", ""); w.Code != http.StatusOK {
		t.Fatalf("GetPolicies expected 200, got %d", w.Code)
	}
	if w := execSLAReq(r, "PUT", "/policies/"+pId, `{"name":"P2"}`); w.Code != http.StatusOK {
		t.Fatalf("UpdatePolicy expected 200, got %d", w.Code)
	}
	if w := execSLAReq(r, "DELETE", "/policies/"+pId, ""); w.Code != http.StatusOK {
		t.Fatalf("DeletePolicy expected 200, got %d", w.Code)
	}

	if w := execSLAReq(r, "POST", "/tasks", `{"title":"Clean","task_type":"cleaning"}`); w.Code != http.StatusCreated {
		t.Fatalf("CreateTask expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var tId string
	for k := range repo.tasks {
		tId = k
	}
	if w := execSLAReq(r, "GET", "/tasks?page=1&limit=10", ""); w.Code != http.StatusOK {
		t.Fatalf("GetTasks expected 200, got %d", w.Code)
	}
	if w := execSLAReq(r, "GET", "/tasks/"+tId, ""); w.Code != http.StatusOK {
		t.Fatalf("GetTaskById expected 200, got %d", w.Code)
	}
	if w := execSLAReq(r, "GET", "/tasks/missing", ""); w.Code != http.StatusNotFound {
		t.Fatalf("GetTaskById missing expected 404, got %d", w.Code)
	}
	if w := execSLAReq(r, "POST", "/tasks/"+tId+"/assign", `{"assigned_to_user_id":"hk-1"}`); w.Code != http.StatusOK {
		t.Fatalf("AssignTask expected 200, got %d", w.Code)
	}
	if w := execSLAReq(r, "PUT", "/tasks/"+tId+"/status", `{"status":"resolved"}`); w.Code != http.StatusOK {
		t.Fatalf("UpdateTaskStatus expected 200, got %d", w.Code)
	}
	if w := execSLAReq(r, "GET", "/performance", ""); w.Code != http.StatusOK {
		t.Fatalf("GetPerformance expected 200, got %d", w.Code)
	}

	// Bad JSON (400)
	for _, tc := range []struct{ method, path string }{
		{"POST", "/policies"}, {"PUT", "/policies/1"}, {"POST", "/tasks"},
		{"POST", "/tasks/1/assign"}, {"PUT", "/tasks/1/status"},
	} {
		if w := execSLAReq(r, tc.method, tc.path, `{bad`); w.Code != http.StatusBadRequest {
			t.Errorf("%s %s bad json expected 400, got %d", tc.method, tc.path, w.Code)
		}
	}

	// Internal error (500)
	repo.err = errors.New("db fail")
	for _, path := range []string{"/policies", "/tasks", "/performance"} {
		if w := execSLAReq(r, "GET", path, ""); w.Code != http.StatusInternalServerError {
			t.Errorf("GET %s db error expected 500, got %d", path, w.Code)
		}
	}
}
