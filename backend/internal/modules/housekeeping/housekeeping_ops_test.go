package housekeeping

import (
	"citramascoweb-backend/internal/modules/rooms"
	"citramascoweb-backend/internal/modules/rooms/floor"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type mockOpsStore struct {
	settings      *HousekeepingSettings
	attendants    map[string]*HousekeepingAttendant
	oooTickets    map[string]*HousekeepingOOOTicket
	auditLogs     []HousekeepingAuditLog
	approvals     map[string]*HousekeepingRoomApproval
	areas         []HousekeepingArea
	areaChecks    map[string]HousekeepingAreaCheck // key: areaId|date
	submissions   []HousekeepingAreaSubmission
	lostFound     map[string]*LostAndFoundItem
	checkInToday  map[string]bool
}

func (m *mockHousekeepingRepo) ensureOps() *mockOpsStore {
	if m.ops == nil {
		m.ops = &mockOpsStore{
			attendants:   make(map[string]*HousekeepingAttendant),
			oooTickets:   make(map[string]*HousekeepingOOOTicket),
			approvals:    make(map[string]*HousekeepingRoomApproval),
			areas:        append([]HousekeepingArea(nil), DefaultHomestayAreas...),
			areaChecks:   make(map[string]HousekeepingAreaCheck),
			lostFound:    make(map[string]*LostAndFoundItem),
			checkInToday: make(map[string]bool),
		}
	}
	return m.ops
}

func (m *mockHousekeepingRepo) GetAllActiveRoomUnits() ([]unit.RoomUnit, error) {
	out := make([]unit.RoomUnit, 0, len(m.units))
	for _, u := range m.units {
		if u.IsActive {
			cp := *u
			cp.OperationalStatus = unit.ResolveOperationalStatus(cp.Status, cp.RoomStatus)
			out = append(out, cp)
		}
	}
	return out, nil
}

func (m *mockHousekeepingRepo) GetCheckInTodayRoomUnitIds(dateISO string) (map[string]bool, error) {
	return m.ensureOps().checkInToday, nil
}

func (m *mockHousekeepingRepo) UpdateRoomUnitStatus(roomUnitId, targetStatus string) error {
	u, ok := m.units[roomUnitId]
	if !ok {
		return errors.New("room unit not found")
	}
	code, _, ok := unit.CanonicalStatusAndCode(targetStatus)
	if !ok {
		return errors.New("invalid status")
	}
	u.Status = code
	return nil
}

func (m *mockHousekeepingRepo) GetSettings() (*HousekeepingSettings, error) {
	s := m.ensureOps().settings
	if s == nil {
		return &HousekeepingSettings{Id: DefaultSettingsID, RequireInspection: false, MaxCleaningMinutes: 45}, nil
	}
	cp := *s
	return &cp, nil
}

func (m *mockHousekeepingRepo) SaveSettings(settings *HousekeepingSettings) error {
	cp := *settings
	m.ensureOps().settings = &cp
	return nil
}

func (m *mockHousekeepingRepo) GetAttendants(includeInactive bool) ([]HousekeepingAttendant, error) {
	var out []HousekeepingAttendant
	for _, a := range m.ensureOps().attendants {
		if !includeInactive && !a.Active {
			continue
		}
		out = append(out, *a)
	}
	return out, nil
}

func (m *mockHousekeepingRepo) GetAttendantById(id string) (*HousekeepingAttendant, error) {
	a, ok := m.ensureOps().attendants[id]
	if !ok {
		return nil, errors.New("housekeeping attendant not found")
	}
	cp := *a
	return &cp, nil
}

func (m *mockHousekeepingRepo) SaveAttendant(att *HousekeepingAttendant) error {
	cp := *att
	cp.AssignedFloors = joinFloorsCSV(att.Floors)
	m.ensureOps().attendants[att.Id] = &cp
	return nil
}

func (m *mockHousekeepingRepo) DeleteAttendant(id string) error {
	delete(m.ensureOps().attendants, id)
	return nil
}

func (m *mockHousekeepingRepo) GetOOOTickets(status, roomUnitId string) ([]HousekeepingOOOTicket, error) {
	var out []HousekeepingOOOTicket
	for _, t := range m.ensureOps().oooTickets {
		if status != "" && !strings.EqualFold(t.Status, status) {
			continue
		}
		if roomUnitId != "" && t.RoomUnitId != roomUnitId {
			continue
		}
		out = append(out, *t)
	}
	return out, nil
}

func (m *mockHousekeepingRepo) GetOOOTicketById(id string) (*HousekeepingOOOTicket, error) {
	t, ok := m.ensureOps().oooTickets[id]
	if !ok {
		return nil, errors.New("OOO ticket not found")
	}
	cp := *t
	return &cp, nil
}

func (m *mockHousekeepingRepo) GetOpenOOOTicketByRoomUnitId(roomUnitId string) (*HousekeepingOOOTicket, error) {
	for _, t := range m.ensureOps().oooTickets {
		if t.RoomUnitId == roomUnitId && t.Status == OOOTicketStatusOpen {
			cp := *t
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *mockHousekeepingRepo) CreateOOOTicket(ticket *HousekeepingOOOTicket) error {
	cp := *ticket
	m.ensureOps().oooTickets[ticket.Id] = &cp
	if u, ok := m.units[ticket.RoomUnitId]; ok {
		u.Status = unit.StatusMaintenance
	}
	return nil
}

func (m *mockHousekeepingRepo) CloseOOOTicketAndMarkDirty(ticket *HousekeepingOOOTicket) error {
	cp := *ticket
	m.ensureOps().oooTickets[ticket.Id] = &cp
	if u, ok := m.units[ticket.RoomUnitId]; ok {
		u.Status = unit.StatusDirty
	}
	return nil
}

func (m *mockHousekeepingRepo) CreateAuditLog(entry *HousekeepingAuditLog) error {
	m.ensureOps().auditLogs = append([]HousekeepingAuditLog{*entry}, m.ensureOps().auditLogs...)
	return nil
}

func (m *mockHousekeepingRepo) GetAuditLogs(roomUnitId, action string, limit int) ([]HousekeepingAuditLog, error) {
	var out []HousekeepingAuditLog
	for _, l := range m.ensureOps().auditLogs {
		if roomUnitId != "" && (l.RoomUnitId == nil || *l.RoomUnitId != roomUnitId) {
			continue
		}
		if action != "" && !strings.EqualFold(l.Action, action) {
			continue
		}
		out = append(out, l)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (m *mockHousekeepingRepo) GetRoomApprovals(status, search string) ([]HousekeepingRoomApproval, error) {
	var out []HousekeepingRoomApproval
	for _, a := range m.ensureOps().approvals {
		if status != "" && !strings.EqualFold(status, "all") && !strings.EqualFold(a.ApprovalStatus, status) {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(a.RoomNumber+" "+a.RequestNo+" "+a.ReportedBy), strings.ToLower(search)) {
			continue
		}
		out = append(out, *a)
	}
	return out, nil
}

func (m *mockHousekeepingRepo) GetRoomApprovalById(id string) (*HousekeepingRoomApproval, error) {
	a, ok := m.ensureOps().approvals[id]
	if !ok {
		return nil, errors.New("housekeeping approval request not found")
	}
	cp := *a
	return &cp, nil
}

func (m *mockHousekeepingRepo) CreateRoomApproval(approval *HousekeepingRoomApproval) error {
	cp := *approval
	cp.Items = append([]HousekeepingApprovalItem(nil), approval.Items...)
	m.ensureOps().approvals[approval.Id] = &cp
	return nil
}

func (m *mockHousekeepingRepo) DecideRoomApproval(approval *HousekeepingRoomApproval, applyInventory bool) error {
	cp := *approval
	if applyInventory && approval.ApprovalStatus == ApprovalStatusApproved {
		cp.InventoryApplied = true
	}
	m.ensureOps().approvals[approval.Id] = &cp
	return nil
}

func (m *mockHousekeepingRepo) GetAreas(activeOnly bool) ([]HousekeepingArea, error) {
	return m.ensureOps().areas, nil
}

func (m *mockHousekeepingRepo) GetAreaByIdOrCode(idOrCode string) (*HousekeepingArea, error) {
	for _, a := range m.ensureOps().areas {
		if a.Id == idOrCode || a.Code == idOrCode {
			cp := a
			return &cp, nil
		}
	}
	return nil, errors.New("housekeeping area not found")
}

func (m *mockHousekeepingRepo) SeedDefaultAreas() error {
	m.ensureOps().areas = append([]HousekeepingArea(nil), DefaultHomestayAreas...)
	return nil
}

func (m *mockHousekeepingRepo) GetAreaChecksByDate(dateISO string) ([]HousekeepingAreaCheck, error) {
	var out []HousekeepingAreaCheck
	for _, c := range m.ensureOps().areaChecks {
		if c.CheckDate == dateISO {
			out = append(out, c)
		}
	}
	return out, nil
}

func (m *mockHousekeepingRepo) GetAreaChecksByMonth(monthKey string) ([]HousekeepingAreaCheck, error) {
	var out []HousekeepingAreaCheck
	prefix := monthKey + "-"
	for _, c := range m.ensureOps().areaChecks {
		if strings.HasPrefix(c.CheckDate, prefix) {
			out = append(out, c)
		}
	}
	return out, nil
}

func (m *mockHousekeepingRepo) UpsertAreaCheck(check *HousekeepingAreaCheck) error {
	key := check.AreaId + "|" + check.CheckDate
	m.ensureOps().areaChecks[key] = *check
	return nil
}

func (m *mockHousekeepingRepo) DeleteAreaCheck(areaId, dateISO string) error {
	delete(m.ensureOps().areaChecks, areaId+"|"+dateISO)
	for k, v := range m.ensureOps().areaChecks {
		if (v.AreaId == areaId || v.AreaCode == areaId) && v.CheckDate == dateISO {
			delete(m.ensureOps().areaChecks, k)
		}
	}
	return nil
}

func (m *mockHousekeepingRepo) GetAreaSubmissions(dateKey, monthKey string) ([]HousekeepingAreaSubmission, error) {
	var out []HousekeepingAreaSubmission
	for _, s := range m.ensureOps().submissions {
		if dateKey != "" && s.DateKey != dateKey {
			continue
		}
		if monthKey != "" && !strings.HasPrefix(s.DateKey, monthKey+"-") {
			continue
		}
		out = append(out, s)
	}
	return out, nil
}

func (m *mockHousekeepingRepo) CreateAreaSubmission(sub *HousekeepingAreaSubmission) error {
	m.ensureOps().submissions = append([]HousekeepingAreaSubmission{*sub}, m.ensureOps().submissions...)
	return nil
}

func (m *mockHousekeepingRepo) GetLostAndFoundItems(status, search, roomNumber string) ([]LostAndFoundItem, error) {
	var out []LostAndFoundItem
	for _, it := range m.ensureOps().lostFound {
		if status != "" && !strings.EqualFold(status, "all") && !strings.EqualFold(it.Status, status) {
			continue
		}
		if roomNumber != "" && it.RoomNumber != roomNumber {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(it.ItemName+" "+it.LocationFound+" "+it.ReportNo), strings.ToLower(search)) {
			continue
		}
		out = append(out, *it)
	}
	return out, nil
}

func (m *mockHousekeepingRepo) GetLostAndFoundById(id string) (*LostAndFoundItem, error) {
	it, ok := m.ensureOps().lostFound[id]
	if !ok {
		return nil, errors.New("lost & found report not found")
	}
	cp := *it
	return &cp, nil
}

func (m *mockHousekeepingRepo) CreateLostAndFound(item *LostAndFoundItem) error {
	cp := *item
	m.ensureOps().lostFound[item.Id] = &cp
	return nil
}

func (m *mockHousekeepingRepo) UpdateLostAndFound(item *LostAndFoundItem) error {
	cp := *item
	m.ensureOps().lostFound[item.Id] = &cp
	return nil
}

func (m *mockHousekeepingRepo) DeleteLostAndFound(id string) error {
	delete(m.ensureOps().lostFound, id)
	return nil
}

func (m *mockHousekeepingRepo) CountLostAndFoundByDate(dateISO string) (total, stored, returned, loggedToday int, err error) {
	for _, it := range m.ensureOps().lostFound {
		total++
		if it.Status == LostFoundStatusReturned {
			returned++
		} else {
			stored++
		}
		if it.FoundDate == dateISO || it.CreatedAt.Format("2006-01-02") == dateISO {
			loggedToday++
		}
	}
	return total, stored, returned, loggedToday, nil
}

func TestHousekeepingPMSOperations(t *testing.T) {
	repo := newMockHousekeepingRepo()
	repo.units["u-101"] = &unit.RoomUnit{
		Id:         "u-101",
		RoomNumber: "101",
		Status:     unit.StatusDirty,
		IsActive:   true,
		Room:       rooms.Room{Name: "Superior Room"},
		Floor:      floor.Floor{FloorNumber: 1},
	}
	repo.units["u-202"] = &unit.RoomUnit{
		Id:         "u-202",
		RoomNumber: "202",
		Status:     unit.StatusVacantClean,
		IsActive:   true,
		Room:       rooms.Room{Name: "Deluxe Room"},
		Floor:      floor.Floor{FloorNumber: 2},
	}
	repo.ensureOps().checkInToday["u-101"] = true

	svc := NewHousekeepingService(repo, nil)
	today := time.Now().In(wibLocation()).Format("2006-01-02")

	// 1. Settings
	reqInsp := true
	maxMin := 60
	settings, err := svc.UpdateSettings("mgr-1", "Manager", &UpdateSettingsRequest{
		RequireInspection:  &reqInsp,
		MaxCleaningMinutes: &maxMin,
	})
	if err != nil || !settings.RequireInspection || settings.MaxCleaningMinutes != 60 {
		t.Fatalf("UpdateSettings failed: %+v err=%v", settings, err)
	}
	badMin := 2
	if _, err := svc.UpdateSettings("mgr-1", "Manager", &UpdateSettingsRequest{MaxCleaningMinutes: &badMin}); err == nil {
		t.Errorf("expected validation error for max_cleaning_minutes=2")
	}

	// 2. Attendants CRUD
	att, err := svc.CreateAttendant(&SaveAttendantRequest{
		Name:           "Siti",
		Shift:          "Shift 1",
		AssignedFloors: []int{1, 2},
	})
	if err != nil || att.Name != "Siti" || len(att.Floors) != 2 {
		t.Fatalf("CreateAttendant failed: %+v err=%v", att, err)
	}
	if _, err := svc.UpdateAttendant(att.Id, &SaveAttendantRequest{Name: "Siti Rahma", Shift: "Shift 2"}); err != nil {
		t.Fatalf("UpdateAttendant failed: %v", err)
	}
	if err := svc.DeleteAttendant(att.Id); err != nil {
		t.Fatalf("DeleteAttendant failed: %v", err)
	}

	// 3. OOO ticket lifecycle + duplicate open ticket update
	tkt, err := svc.CreateOOOTicket("hk-1", "housekeeping", "Andi", &CreateOOOTicketRequest{
		RoomUnitId: "u-202",
		Reason:     "AC leak",
	})
	if err != nil || tkt.Status != OOOTicketStatusOpen {
		t.Fatalf("CreateOOOTicket failed: %+v err=%v", tkt, err)
	}
	if repo.units["u-202"].Status != unit.StatusMaintenance {
		t.Fatalf("expected u-202 status OOO, got %s", repo.units["u-202"].Status)
	}
	updatedTkt, err := svc.CreateOOOTicket("hk-1", "housekeeping", "Andi", &CreateOOOTicketRequest{
		RoomUnitId: "u-202",
		Reason:     "AC compressor fault",
	})
	if err != nil || updatedTkt.Id != tkt.Id || updatedTkt.Reason != "AC compressor fault" {
		t.Fatalf("expected existing OOO ticket update, got %+v err=%v", updatedTkt, err)
	}
	closedTkt, err := svc.CloseOOOTicket(tkt.Id, "eng-1", "engineer", "Budi", &CloseOOOTicketRequest{
		ResolutionNote: "Replaced valve",
	})
	if err != nil || closedTkt.Status != OOOTicketStatusClosed {
		t.Fatalf("CloseOOOTicket failed: %+v err=%v", closedTkt, err)
	}
	if repo.units["u-202"].Status != unit.StatusDirty {
		t.Fatalf("expected u-202 back to VD after OOO close, got %s", repo.units["u-202"].Status)
	}

	// 4. Inspect & Override
	if _, err := svc.OverrideRoomStatus("u-202", "mgr-1", "manager", "Manager", &OverrideRoomStatusRequest{NextStatus: "VC", Reason: "  "}); err == nil {
		t.Errorf("expected error when override reason is empty")
	}
	if _, err := svc.OverrideRoomStatus("u-202", "mgr-1", "manager", "Manager", &OverrideRoomStatusRequest{NextStatus: "VC", Reason: "Verified clean"}); err != nil {
		t.Fatalf("OverrideRoomStatus failed: %v", err)
	}
	if _, err := svc.InspectRoomUnit("u-202", "mgr-1", "manager", "Manager", &InspectRoomRequest{Notes: "Spotless"}); err != nil {
		t.Fatalf("InspectRoomUnit failed: %v", err)
	}

	// 5. Room cleaning & supply approval workflow
	invId := "inv-towel"
	appr, err := svc.CreateRoomApproval("hk-1", "Andi", &CreateRoomApprovalRequest{
		RoomUnitId: "u-101",
		StatusIn:   "VD",
		StatusOut:  "VC",
		ItemMovements: []ApprovalItemInput{
			{InventoryItemId: &invId, ItemKey: "towel", Name: "Towel", Category: "Linen", Unit: "pcs", QtyIn: 2, QtyOut: 2},
		},
	})
	if err != nil || appr.TotalIn != 2 || appr.TotalOut != 2 || appr.ApprovalStatus != ApprovalStatusPending {
		t.Fatalf("CreateRoomApproval failed: %+v err=%v", appr, err)
	}
	decided, err := svc.DecideRoomApproval(appr.Id, "mgr-1", "manager", "Manager", &ApprovalDecisionRequest{Decision: "Approved", Note: "OK"})
	if err != nil || decided.ApprovalStatus != ApprovalStatusApproved || !decided.InventoryApplied {
		t.Fatalf("DecideRoomApproval failed: %+v err=%v", decided, err)
	}
	if _, err := svc.DecideRoomApproval(appr.Id, "mgr-1", "manager", "Manager", &ApprovalDecisionRequest{Decision: "Rejected"}); err == nil {
		t.Errorf("expected error re-deciding an already approved request")
	}

	// 6. Area Checklist (daily, issue, mark remaining, monthly, submission)
	if _, err := svc.UpsertAreaCheck("hk-1", "housekeeping", "Andi", &UpsertAreaCheckRequest{
		AreaId:    "lift",
		CheckDate: today,
		Status:    AreaCheckStatusIssue,
		Note:      "Light out",
		Severity:  "urgent",
	}); err != nil {
		t.Fatalf("UpsertAreaCheck issue failed: %v", err)
	}
	daily, err := svc.MarkRemainingAreasDone("hk-1", "housekeeping", "Andi", &MarkRemainingDoneRequest{CheckDate: today})
	if err != nil || daily.Stats.Total != 11 || daily.Stats.Issue != 1 || daily.Stats.Done != 10 || daily.Stats.Pending != 0 {
		t.Fatalf("MarkRemainingAreasDone unexpected stats: %+v err=%v", daily, err)
	}
	monthResp, err := svc.GetAreaChecklistMonthly(today[:7])
	if err != nil || monthResp.TotalAreas != 11 || monthResp.MonthDone != 10 {
		t.Fatalf("GetAreaChecklistMonthly failed: %+v err=%v", monthResp, err)
	}
	sub, err := svc.CreateAreaSubmission("hk-1", "housekeeping", "Andi", &CreateAreaSubmissionRequest{
		DateKey:   today,
		Recipient: "both",
		Note:      "All checked except lift light",
	})
	if err != nil || sub.DoneCount != 10 || sub.IssueCount != 1 || len(sub.Items) != 11 {
		t.Fatalf("CreateAreaSubmission failed: %+v err=%v", sub, err)
	}

	// 7. Lost & Found lifecycle
	lf, err := svc.CreateLostAndFound("hk-1", "Andi", &CreateLostAndFoundRequest{
		ItemName:      "Black Wallet",
		FoundDate:     today,
		LocationFound: "Guest Room",
		RoomNumber:    "101",
	})
	if err != nil || lf.Status != LostFoundStatusStored {
		t.Fatalf("CreateLostAndFound failed: %+v err=%v", lf, err)
	}
	if _, err := svc.LogLostAndFoundEmail(lf.Id, &EmailLogLostAndFoundRequest{EmailSentTo: "guest@example.com"}); err != nil {
		t.Fatalf("LogLostAndFoundEmail failed: %v", err)
	}
	ret, err := svc.ReturnLostAndFound(lf.Id, "Front Desk", &ReturnLostAndFoundRequest{
		ReturnedDate: today,
		OwnerName:    "John Doe",
		OwnerPhone:   "08123456789",
	})
	if err != nil || ret.Status != LostFoundStatusReturned || ret.OwnerName != "John Doe" {
		t.Fatalf("ReturnLostAndFound failed: %+v err=%v", ret, err)
	}

	// 8. Dashboard & Audit Logs
	dash, err := svc.GetDashboard(today)
	if err != nil {
		t.Fatalf("GetDashboard failed: %v", err)
	}
	if dash.Counts.Total != 2 || dash.Counts.VacantDirty != 1 || dash.ChecklistToday.Done != 10 || dash.LostAndFound.Returned != 1 || dash.Approvals.Approved != 1 {
		t.Fatalf("GetDashboard unexpected snapshot: %+v", dash)
	}
	logs, err := svc.GetAuditLogs("", "", 50)
	if err != nil || len(logs) < 4 {
		t.Fatalf("expected audit logs to be recorded, got len=%d err=%v", len(logs), err)
	}
}

func TestHousekeepingOpsHandlersAndSeed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newMockHousekeepingRepo()
	repo.units["u-101"] = &unit.RoomUnit{Id: "u-101", RoomNumber: "101", Status: unit.StatusDirty, IsActive: true}
	h := NewHousekeepingHandler(NewHousekeepingService(repo, nil))

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", "admin-1")
		c.Set("role", "admin")
		c.Set("name", "Admin User")
		c.Next()
	})
	r.GET("/dashboard", h.GetDashboard)
	r.GET("/settings", h.GetSettings)
	r.PUT("/settings", h.UpdateSettings)
	r.GET("/attendants", h.GetAttendants)
	r.POST("/attendants", h.CreateAttendant)
	r.GET("/ooo-tickets", h.GetOOOTickets)
	r.POST("/ooo-tickets", h.CreateOOOTicket)
	r.POST("/rooms/:roomUnitId/override", h.OverrideRoomStatus)
	r.GET("/audit-logs", h.GetAuditLogs)
	r.GET("/approvals", h.GetRoomApprovals)
	r.POST("/approvals", h.CreateRoomApproval)
	r.GET("/area-checklist/areas", h.GetChecklistAreas)
	r.GET("/area-checklist", h.GetAreaChecklistDaily)
	r.PUT("/area-checklist/entries", h.UpsertAreaCheck)
	r.GET("/lost-and-found", h.GetLostAndFoundItems)
	r.POST("/lost-and-found", h.CreateLostAndFound)

	checks := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{"GET", "/dashboard", "", http.StatusOK},
		{"GET", "/settings", "", http.StatusOK},
		{"PUT", "/settings", `{"require_inspection":true,"max_cleaning_minutes":40}`, http.StatusOK},
		{"POST", "/attendants", `{"name":"Rina","shift":"Shift 1","assigned_floors":[1,2]}`, http.StatusCreated},
		{"GET", "/attendants", "", http.StatusOK},
		{"POST", "/ooo-tickets", `{"room_unit_id":"u-101","reason":"Plumbing"}`, http.StatusCreated},
		{"GET", "/ooo-tickets", "", http.StatusOK},
		{"POST", "/rooms/u-101/override", `{"next_status":"VC","reason":"Fixed and verified"}`, http.StatusOK},
		{"GET", "/audit-logs", "", http.StatusOK},
		{"POST", "/approvals", `{"room_unit_id":"u-101","status_in":"VD","item_movements":[{"name":"Towel","category":"Linen","in":2,"out":2}]}`, http.StatusCreated},
		{"GET", "/approvals", "", http.StatusOK},
		{"GET", "/area-checklist/areas", "", http.StatusOK},
		{"PUT", "/area-checklist/entries", `{"area_id":"lift","check_date":"2026-12-29","status":"done"}`, http.StatusOK},
		{"GET", "/area-checklist?date=2026-12-29", "", http.StatusOK},
		{"POST", "/lost-and-found", `{"item_name":"Charger","found_date":"2026-12-29","location_found":"LOBBY CENTER"}`, http.StatusCreated},
		{"GET", "/lost-and-found", "", http.StatusOK},
	}

	for _, tc := range checks {
		w := execHKReq(r, tc.method, tc.path, tc.body, "")
		if w.Code != tc.want {
			t.Errorf("%s %s expected %d, got %d: %s", tc.method, tc.path, tc.want, w.Code, w.Body.String())
		}
	}

	// Verify SeedDefaultHousekeepingData against stub DB
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	state.SetResult([]string{"count"}, [][]driver.Value{{int64(0)}})
	SeedDefaultHousekeepingData(db)
}
