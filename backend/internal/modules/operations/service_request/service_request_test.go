package service_request

import (
	"bytes"
	"citramascoweb-backend/internal/modules/rooms/room"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type mockSRRepo struct {
	items map[string]*ServiceRequest
	err   error
}

func newMockSRRepo() *mockSRRepo {
	return &mockSRRepo{items: make(map[string]*ServiceRequest)}
}

func (m *mockSRRepo) Create(req *ServiceRequest) error {
	if m.err != nil {
		return m.err
	}
	cp := *req
	m.items[req.Id] = &cp
	return nil
}

func (m *mockSRRepo) GetAll(status string) ([]ServiceRequest, error) {
	if m.err != nil {
		return nil, m.err
	}
	out := make([]ServiceRequest, 0, len(m.items))
	for _, it := range m.items {
		if status == "" || status == "all" || string(it.Status) == status {
			out = append(out, *it)
		}
	}
	return out, nil
}

func (m *mockSRRepo) GetById(id string) (*ServiceRequest, error) {
	if m.err != nil {
		return nil, m.err
	}
	it, ok := m.items[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := *it
	return &cp, nil
}

func (m *mockSRRepo) AssignTask(id, assignedUserId, notes, priority string) error {
	if m.err != nil {
		return m.err
	}
	it := m.items[id]
	it.Status = StatusAssignedToHousekeeper
	if notes != "" {
		n := notes
		it.NotesFromReception = &n
	}
	if assignedUserId != "" {
		uid := assignedUserId
		it.AssignedToUserId = &uid
	}
	if priority != "" {
		it.Priority = ServiceRequestPriority(priority)
	}
	return nil
}

func (m *mockSRRepo) CompleteTask(id string, damageCharge int, resMinutes int, isBreached bool, breachReason string) error {
	if m.err != nil {
		return m.err
	}
	it := m.items[id]
	it.Status = StatusCompleted
	it.DamageCharge = damageCharge
	it.ActualResolutionMinutes = &resMinutes
	it.IsResolutionBreached = isBreached
	it.BreachReason = &breachReason
	return nil
}

func (m *mockSRRepo) Cancel(id string) error {
	if m.err != nil {
		return m.err
	}
	if it, ok := m.items[id]; ok {
		it.Status = StatusCancelled
	}
	return nil
}

type mockRoomRepo struct {
	rooms.RoomRepositoryInterface
	room *rooms.Room
	err  error
}

func (m *mockRoomRepo) GetById(id string) (*rooms.Room, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.room == nil || m.room.Id != id {
		return nil, errors.New("room not found")
	}
	return m.room, nil
}

func setupSRRouter(h *serviceRequestHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", "user-1")
		c.Next()
	})
	r.POST("/requests", h.Create)
	r.GET("/requests", h.GetAll)
	r.GET("/requests/:id", h.GetById)
	r.POST("/requests/:id/assign", h.AssignToHousekeeping)
	r.POST("/requests/:id/complete", h.CompleteRequest)
	r.POST("/requests/:id/cancel", h.CancelRequest)
	return r
}

func execSRReq(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestServiceRequestService(t *testing.T) {
	repo := newMockSRRepo()
	roomRepo := &mockRoomRepo{room: &rooms.Room{Id: "room-1", Name: "Deluxe", Code: "DLX"}}
	svc := NewServiceRequestService(repo, roomRepo, nil)

	// Missing room
	if _, err := svc.CreateRequest(&CreateServiceRequestDto{RoomId: "missing"}, "u1"); err == nil {
		t.Errorf("expected error for missing room")
	}

	// Default urgent priority for broken item
	r1, err := svc.CreateRequest(&CreateServiceRequestDto{
		RoomId: "room-1", GuestName: "Budi", Category: CategoryBrokenItem, Title: "Lamp broken", Description: "Broken bulb",
	}, "u1")
	if err != nil || r1.Priority != PriorityUrgent {
		t.Fatalf("expected urgent priority, got %+v err=%v", r1, err)
	}

	// Default medium priority for non-broken category
	r2, err := svc.CreateRequest(&CreateServiceRequestDto{
		RoomId: "room-1", GuestName: "Siti", Category: CategoryAmenities, Title: "Towels", Description: "Need 2 towels",
	}, "u1")
	if err != nil || r2.Priority != PriorityMedium {
		t.Fatalf("expected medium priority, got %+v err=%v", r2, err)
	}

	if all, err := svc.GetAll(""); err != nil || len(all) != 2 {
		t.Fatalf("GetAll failed: len=%d err=%v", len(all), err)
	}
	if got, err := svc.GetById(r1.Id); err != nil || got.Id != r1.Id {
		t.Fatalf("GetById failed: %v", err)
	}

	// Assign
	if err := svc.AssignToHousekeeping("missing", &AssignTaskDto{}); err == nil {
		t.Errorf("expected error assigning missing request")
	}
	if err := svc.AssignToHousekeeping(r1.Id, &AssignTaskDto{AssignedToUserId: "hk-1", Notes: "ASAP", Priority: "urgent"}); err != nil {
		t.Fatalf("AssignToHousekeeping failed: %v", err)
	}

	// Complete breached urgent request
	repo.items[r1.Id].CreatedAt = time.Now().Add(-45 * time.Minute)
	if err := svc.CompleteRequest(r1.Id, &CompleteTaskDto{DamageCharge: 50000}, "hk-1"); err != nil {
		t.Fatalf("CompleteRequest failed: %v", err)
	}
	if !repo.items[r1.Id].IsResolutionBreached || repo.items[r1.Id].DamageCharge != 50000 {
		t.Errorf("expected breached task with damage charge, got %+v", repo.items[r1.Id])
	}
	if err := svc.CompleteRequest("missing", nil, "hk-1"); err == nil {
		t.Errorf("expected error completing missing request")
	}

	// Cancel
	if err := svc.CancelRequest(r2.Id); err != nil || repo.items[r2.Id].Status != StatusCancelled {
		t.Fatalf("CancelRequest failed: %v", err)
	}

	// Repo error propagation
	repo.err = errors.New("db fail")
	if _, err := svc.CreateRequest(&CreateServiceRequestDto{RoomId: "room-1"}, "u1"); err == nil {
		t.Errorf("expected error from CreateRequest")
	}
}

func TestServiceRequestHandler(t *testing.T) {
	repo := newMockSRRepo()
	roomRepo := &mockRoomRepo{room: &rooms.Room{Id: "room-1", Name: "Deluxe", Code: "DLX"}}
	h := NewServiceRequestHandler(NewServiceRequestService(repo, roomRepo, nil))
	r := setupSRRouter(h)

	body := `{"room_id":"room-1","guest_name":"Budi","category":"broken_item","title":"AC","description":"Not cold"}`
	if w := execSRReq(r, "POST", "/requests", body); w.Code != http.StatusCreated {
		t.Fatalf("Create expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var id string
	for k := range repo.items {
		id = k
	}
	if w := execSRReq(r, "GET", "/requests", ""); w.Code != http.StatusOK {
		t.Fatalf("GetAll expected 200, got %d", w.Code)
	}
	if w := execSRReq(r, "GET", "/requests/"+id, ""); w.Code != http.StatusOK {
		t.Fatalf("GetById expected 200, got %d", w.Code)
	}
	if w := execSRReq(r, "GET", "/requests/missing", ""); w.Code != http.StatusNotFound {
		t.Fatalf("GetById missing expected 404, got %d", w.Code)
	}
	if w := execSRReq(r, "POST", "/requests/"+id+"/assign", `{"assigned_to_user_id":"hk-1"}`); w.Code != http.StatusOK {
		t.Fatalf("Assign expected 200, got %d", w.Code)
	}
	if w := execSRReq(r, "POST", "/requests/"+id+"/complete", `{"damage_charge":1000}`); w.Code != http.StatusOK {
		t.Fatalf("Complete expected 200, got %d", w.Code)
	}
	if w := execSRReq(r, "POST", "/requests/"+id+"/cancel", ""); w.Code != http.StatusOK {
		t.Fatalf("Cancel expected 200, got %d", w.Code)
	}

	// Bad JSON (400)
	if w := execSRReq(r, "POST", "/requests", `{bad`); w.Code != http.StatusBadRequest {
		t.Errorf("Create bad json expected 400, got %d", w.Code)
	}
	if w := execSRReq(r, "POST", "/requests/"+id+"/assign", `{bad`); w.Code != http.StatusBadRequest {
		t.Errorf("Assign bad json expected 400, got %d", w.Code)
	}
	// Error (500/400)
	repo.err = errors.New("db fail")
	if w := execSRReq(r, "GET", "/requests", ""); w.Code != http.StatusInternalServerError {
		t.Errorf("GetAll db error expected 500, got %d", w.Code)
	}
	if w := execSRReq(r, "POST", "/requests/"+id+"/cancel", ""); w.Code != http.StatusBadRequest {
		t.Errorf("Cancel db error expected 400, got %d", w.Code)
	}
}
