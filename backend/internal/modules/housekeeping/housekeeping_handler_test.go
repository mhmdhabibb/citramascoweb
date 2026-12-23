package housekeeping

import (
	"bytes"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func setupHKRouter(h *HousekeepingHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", "hk-andi")
		c.Set("role", "housekeeping")
		c.Next()
	})
	r.GET("/dirty-rooms", h.GetDirtyRooms)
	r.GET("/staff", h.GetAvailableStaff)
	r.GET("/tasks", h.GetTasks)
	r.GET("/tasks/:id", h.GetTaskById)
	r.POST("/assign", h.AssignDirtyRoom)
	r.POST("/tasks/:id/start", h.StartTask)
	r.POST("/tasks/:id/complete", h.CompleteTask)
	r.POST("/units/:roomUnitId/clean", h.CleanRoomUnit)
	r.POST("/tasks/:id/cancel", h.CancelTask)
	return r
}

func execHKReq(r *gin.Engine, method, path, body, auth string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestHousekeepingHelpersAndLifecycle(t *testing.T) {
	// Shift window tests (normal + overnight + invalid)
	loc := wibLocation()
	morning := time.Date(2026, 1, 4, 9, 0, 0, 0, loc)
	if !IsWithinShiftWindow(morning, "07:00", "15:00", false, 30) {
		t.Errorf("expected morning to be within 07:00-15:00")
	}
	if IsWithinShiftWindow(morning, "15:00", "23:00", false, 30) {
		t.Errorf("expected morning to be outside 15:00-23:00")
	}
	lateNight := time.Date(2026, 1, 4, 1, 0, 0, 0, loc)
	if !IsWithinShiftWindow(lateNight, "23:00", "07:00", true, 30) {
		t.Errorf("expected 01:00 to be within overnight 23:00-07:00")
	}
	if IsWithinShiftWindow(morning, "bad", "15:00", false, 30) {
		t.Errorf("expected invalid start time to return false")
	}

	// isHousekeepingRosterEntry & buildStaffShiftItemFromRoster
	if !isHousekeepingRosterEntry(hrisShiftRoster{}) {
		t.Errorf("expected nil employee entry to be allowed")
	}
	item := buildStaffShiftItemFromRoster("u1", hrisShiftRoster{
		EmployeeId:  "e1",
		Employee:    &hrisEmployeeInfo{Name: "Andi"},
		ShiftMaster: &hrisShiftMaster{Name: "S1", Code: "S1", StartTime: "07:00", EndTime: "15:00"},
	}, morning)
	if !item.IsOnShift || item.StaffName != "Andi" {
		t.Errorf("unexpected shift item: %+v", item)
	}

	// parseAssignedAtTime
	if _, err := parseAssignedAtTime(""); err != nil {
		t.Fatalf("empty assigned_at should succeed: %v", err)
	}
	if _, err := parseAssignedAtTime("2026-01-04T11:00:00Z"); err != nil {
		t.Fatalf("RFC3339 assigned_at should succeed: %v", err)
	}
	if _, err := parseAssignedAtTime("bad-time"); err == nil {
		t.Errorf("expected error for invalid assigned_at")
	}

	// Service edge cases
	repo := newMockHousekeepingRepo()
	repo.hkRoleIds = []string{"hk-1"}
	repo.units["u-dirty"] = &unit.RoomUnit{Id: "u-dirty", RoomNumber: "101", Status: unit.StatusDirty, IsActive: true}
	repo.units["u-occ"] = &unit.RoomUnit{Id: "u-occ", RoomNumber: "102", Status: unit.StatusOccupied, IsActive: true}
	repo.units["u-mnt"] = &unit.RoomUnit{Id: "u-mnt", RoomNumber: "103", Status: unit.StatusMaintenance, IsActive: true}
	repo.units["u-vc"] = &unit.RoomUnit{Id: "u-vc", RoomNumber: "104", Status: unit.StatusVacantClean, IsActive: true}
	svc := NewHousekeepingService(repo, nil)

	staff, err := svc.GetAvailableHKStaff("", morning, false)
	if err != nil || len(staff) != 1 {
		t.Fatalf("GetAvailableHKStaff failed: %+v err=%v", staff, err)
	}

	if _, err := svc.AssignDirtyRoom("r", "", nil); err == nil {
		t.Errorf("expected error for nil request")
	}
	if _, err := svc.AssignDirtyRoom("r", "", &AssignHousekeepingRequest{RoomUnitId: "u-dirty"}); err == nil {
		t.Errorf("expected error for missing assignees")
	}
	if _, err := svc.AssignDirtyRoom("r", "", &AssignHousekeepingRequest{RoomUnitId: "u-mnt", AssignedToUserId: "hk-1"}); err == nil {
		t.Errorf("expected error for maintenance room")
	}
	if _, err := svc.AssignDirtyRoom("r", "", &AssignHousekeepingRequest{RoomUnitId: "u-occ", AssignedToUserId: "hk-1"}); err == nil {
		t.Errorf("expected error for occupied room")
	}
	if _, err := svc.AssignDirtyRoom("r", "", &AssignHousekeepingRequest{RoomUnitId: "u-vc", AssignedToUserId: "hk-1"}); err == nil {
		t.Errorf("expected error for non-dirty room")
	}

	// Assign, Start, Cancel lifecycle
	task, err := svc.AssignDirtyRoom("rec", "", &AssignHousekeepingRequest{
		RoomUnitId:        "u-dirty",
		AssignedToUserIds: []string{"hk-andi"},
		AssignedAt:        "2026-01-04 10:00",
	})
	if err != nil {
		t.Fatalf("AssignDirtyRoom failed: %v", err)
	}
	if _, err := svc.StartTask(task.Id, "hk-other", "housekeeping"); err == nil {
		t.Errorf("expected unassigned user blocked from starting")
	}
	started, err := svc.StartTask(task.Id, "hk-andi", "housekeeping")
	if err != nil || started.Status != TaskStatusInProgress {
		t.Fatalf("StartTask failed: %v", err)
	}
	if _, err := svc.CancelTask(task.Id); err != nil {
		t.Fatalf("CancelTask failed: %v", err)
	}
	if _, err := svc.CancelTask(task.Id); err == nil {
		t.Errorf("expected error cancelling already cancelled task")
	}

	// Direct CleanRoomUnit on dirty unit and rejection on occupied unit
	if _, err := svc.CleanRoomUnit("u-occ", "hk-andi", "housekeeping", nil); err == nil {
		t.Errorf("expected error cleaning occupied room")
	}
	cleaned, err := svc.CleanRoomUnit("u-dirty", "hk-andi", "housekeeping", &CompleteHousekeepingRequest{Notes: "done"})
	if err != nil || cleaned.Status != unit.StatusVacantClean {
		t.Fatalf("CleanRoomUnit failed: %v", err)
	}
}

func TestHousekeepingHandler_AllEndpoints(t *testing.T) {
	repo := newMockHousekeepingRepo()
	repo.units["u-101"] = &unit.RoomUnit{Id: "u-101", RoomNumber: "101", Status: unit.StatusDirty, IsActive: true}
	h := NewHousekeepingHandler(NewHousekeepingService(repo, nil))
	r := setupHKRouter(h)

	if w := execHKReq(r, "GET", "/dirty-rooms", "", "Bearer tok"); w.Code != http.StatusOK {
		t.Fatalf("GetDirtyRooms expected 200, got %d", w.Code)
	}
	if w := execHKReq(r, "GET", "/staff?only_on_shift=false", "", "Bearer tok"); w.Code != http.StatusOK {
		t.Fatalf("GetAvailableStaff expected 200, got %d", w.Code)
	}
	if w := execHKReq(r, "GET", "/staff?at=bad-time", "", ""); w.Code != http.StatusBadRequest {
		t.Fatalf("GetAvailableStaff bad time expected 400, got %d", w.Code)
	}
	if w := execHKReq(r, "GET", "/tasks", "", ""); w.Code != http.StatusOK {
		t.Fatalf("GetTasks expected 200, got %d", w.Code)
	}
	if w := execHKReq(r, "GET", "/tasks/missing", "", ""); w.Code != http.StatusNotFound {
		t.Fatalf("GetTaskById missing expected 404, got %d", w.Code)
	}

	assignBody := `{"room_unit_id":"u-101","assigned_to_user_ids":["hk-andi"],"assigned_at":"2026-01-04 10:00"}`
	if w := execHKReq(r, "POST", "/assign", assignBody, ""); w.Code != http.StatusCreated {
		t.Fatalf("AssignDirtyRoom expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var taskId string
	for id := range repo.tasks {
		taskId = id
	}
	if w := execHKReq(r, "GET", "/tasks/"+taskId, "", ""); w.Code != http.StatusOK {
		t.Fatalf("GetTaskById expected 200, got %d", w.Code)
	}
	if w := execHKReq(r, "POST", "/tasks/"+taskId+"/start", "", ""); w.Code != http.StatusOK {
		t.Fatalf("StartTask expected 200, got %d", w.Code)
	}
	if w := execHKReq(r, "POST", "/tasks/"+taskId+"/complete", `{"notes":"ok"}`, ""); w.Code != http.StatusOK {
		t.Fatalf("CompleteTask expected 200, got %d", w.Code)
	}
	if w := execHKReq(r, "POST", "/tasks/"+taskId+"/cancel", "", ""); w.Code != http.StatusBadRequest {
		t.Fatalf("CancelTask completed expected 400, got %d", w.Code)
	}

	repo.units["u-102"] = &unit.RoomUnit{Id: "u-102", RoomNumber: "102", Status: unit.StatusDirty, IsActive: true}
	if w := execHKReq(r, "POST", "/units/u-102/clean", `{"notes":"clean"}`, ""); w.Code != http.StatusOK {
		t.Fatalf("CleanRoomUnit expected 200, got %d", w.Code)
	}
	if w := execHKReq(r, "POST", "/assign", `{bad`, ""); w.Code != http.StatusBadRequest {
		t.Fatalf("AssignDirtyRoom bad json expected 400, got %d", w.Code)
	}
}
