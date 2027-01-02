package lost_and_found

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
	items  map[string]*LostAndFoundReport
	owners []OwnerOption
}

func newMockRepo() *mockRepo {
	return &mockRepo{items: make(map[string]*LostAndFoundReport)}
}

func (m *mockRepo) FindOwner(guestId, memberId *string) (*OwnerOption, error) {
	for _, o := range m.owners {
		if memberId != nil && *memberId != "" && o.MemberId != nil && *o.MemberId == *memberId {
			cp := o
			return &cp, nil
		}
		if guestId != nil && *guestId != "" && o.GuestId != nil && *o.GuestId == *guestId {
			cp := o
			return &cp, nil
		}
	}
	if memberId != nil && *memberId != "" {
		return nil, errors.New("member not found")
	}
	if guestId != nil && *guestId != "" {
		return nil, errors.New("guest not found")
	}
	return nil, nil
}

func (m *mockRepo) SearchOwners(search string, limit int) ([]OwnerOption, error) {
	var out []OwnerOption
	q := strings.ToLower(strings.TrimSpace(search))
	for _, o := range m.owners {
		if q == "" || strings.Contains(strings.ToLower(o.Name+" "+o.Email+" "+o.Phone+" "+o.MemberCode), q) {
			out = append(out, o)
		}
	}
	return out, nil
}

func (m *mockRepo) List(filter ReportFilter) ([]LostAndFoundReport, int64, error) {
	var out []LostAndFoundReport
	for _, it := range m.items {
		if filter.Status != "" && !strings.EqualFold(filter.Status, "all") && !strings.EqualFold(it.Status, filter.Status) {
			continue
		}
		if filter.RoomNumber != "" && it.RoomNumber != filter.RoomNumber {
			continue
		}
		if filter.Date != "" && it.FoundDate != filter.Date {
			continue
		}
		if filter.Search != "" {
			hay := strings.ToLower(it.ReportNo + " " + it.ItemName + " " + it.LocationFound + " " + it.OwnerName)
			if !strings.Contains(hay, strings.ToLower(filter.Search)) {
				continue
			}
		}
		out = append(out, *it)
	}
	return out, int64(len(out)), nil
}

func (m *mockRepo) GetById(id string) (*LostAndFoundReport, error) {
	it, ok := m.items[id]
	if !ok {
		return nil, errors.New("lost & found report not found")
	}
	cp := *it
	return &cp, nil
}

func (m *mockRepo) GetByReportNo(reportNo string) (*LostAndFoundReport, error) {
	for _, it := range m.items {
		if it.ReportNo == reportNo {
			cp := *it
			return &cp, nil
		}
	}
	return nil, errors.New("lost & found report not found")
}

func (m *mockRepo) CountByDate(foundDate string) (int64, error) {
	var n int64
	for _, it := range m.items {
		if it.FoundDate == foundDate {
			n++
		}
	}
	return n, nil
}

func (m *mockRepo) GetSummary(todayISO string) (Summary, error) {
	var s Summary
	s.Total = len(m.items)
	for _, it := range m.items {
		if it.Status == StatusReturned {
			s.Returned++
		} else {
			s.Stored++
		}
		if it.FoundDate == todayISO || it.CreatedAt.Format("2006-01-02") == todayISO {
			s.LoggedToday++
		}
	}
	return s, nil
}

func (m *mockRepo) Create(report *LostAndFoundReport) error {
	cp := *report
	m.items[report.Id] = &cp
	return nil
}

func (m *mockRepo) Update(report *LostAndFoundReport) error {
	cp := *report
	m.items[report.Id] = &cp
	return nil
}

func (m *mockRepo) Delete(id string) error {
	delete(m.items, id)
	return nil
}

func setupRouter(h *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", "hk-1")
		c.Set("name", "HK GMN")
		c.Next()
	})
	r.POST("/lost-and-found", h.Create)
	r.GET("/lost-and-found", h.List)
	r.GET("/lost-and-found/summary", h.GetSummary)
	r.GET("/lost-and-found/owners", h.SearchOwners)
	r.GET("/lost-and-found/:id", h.GetById)
	r.PUT("/lost-and-found/:id", h.Update)
	r.PATCH("/lost-and-found/:id/return", h.ReturnItem)
	r.PATCH("/lost-and-found/:id/email-log", h.LogEmail)
	r.DELETE("/lost-and-found/:id", h.Delete)
	return r
}

func TestLostAndFoundServiceAndHandlers(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	h := NewHandler(svc)
	r := setupRouter(h)

	// 1. Validation: missing required fields
	if _, err := svc.Create("hk-1", "HK GMN", &CreateReportRequest{LocationFound: "LOBBY CENTER"}); err == nil {
		t.Fatal("expected error when item_name is missing")
	}
	if _, err := svc.Create("hk-1", "HK GMN", &CreateReportRequest{ItemName: "Dompet"}); err == nil {
		t.Fatal("expected error when location_found is missing")
	}

	// 2. Create Found Item Report (Image #1) via JSON
	body := `{
		"item_name": "Dompet",
		"found_date": "2026-12-29",
		"description": "Black leather wallet",
		"location_found": "Guest Room",
		"room_number": "201",
		"received_by_supervisor": "Spv Andi"
	}`
	req := httptest.NewRequest(http.MethodPost, "/lost-and-found", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("Create expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var createResp struct {
		Success bool               `json:"success"`
		Data    LostAndFoundReport `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("unmarshal create response: %v", err)
	}
	report := createResp.Data
	if report.ReportNo != "LF-20261229-001" {
		t.Errorf("expected report_no LF-20261229-001, got %s", report.ReportNo)
	}
	if report.FoundBy != "HK GMN" {
		t.Errorf("expected auto-filled found_by 'HK GMN', got %q", report.FoundBy)
	}
	if report.Status != StatusStored {
		t.Errorf("expected status 'stored', got %q", report.Status)
	}

	// 3. Create second report via multipart/form-data with PNG image upload
	db, _, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB: %v", err)
	}
	upload.SetDB(db)

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("item_name", "Sunglasses")
	_ = mw.WriteField("found_date", "2026-12-29")
	_ = mw.WriteField("location_found", "LOBBY CENTER")
	part, err := mw.CreateFormFile("photo", "glasses.png")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	// Minimal valid PNG header bytes
	_, _ = part.Write([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A})
	_ = mw.Close()

	mpReq := httptest.NewRequest(http.MethodPost, "/lost-and-found", &buf)
	mpReq.Header.Set("Content-Type", mw.FormDataContentType())
	mpW := httptest.NewRecorder()
	r.ServeHTTP(mpW, mpReq)
	if mpW.Code != http.StatusCreated {
		t.Fatalf("Multipart Create expected 201, got %d: %s", mpW.Code, mpW.Body.String())
	}
	var mpResp struct {
		Data LostAndFoundReport `json:"data"`
	}
	_ = json.Unmarshal(mpW.Body.Bytes(), &mpResp)
	if mpResp.Data.ReportNo != "LF-20261229-002" {
		t.Errorf("expected sequential report_no LF-20261229-002, got %s", mpResp.Data.ReportNo)
	}
	if !strings.Contains(mpResp.Data.PhotoURL, "/uploads/lost-and-found/") {
		t.Errorf("expected uploaded photo_url path, got %q", mpResp.Data.PhotoURL)
	}

	// 4. Reject oversized (>2MB) photo
	var bigBuf bytes.Buffer
	bigMW := multipart.NewWriter(&bigBuf)
	_ = bigMW.WriteField("item_name", "Phone")
	_ = bigMW.WriteField("location_found", "LIFT")
	bigPart, _ := bigMW.CreateFormFile("photo", "big.png")
	_, _ = bigPart.Write(make([]byte, MaxPhotoSizeBytes+10))
	_ = bigMW.Close()
	bigReq := httptest.NewRequest(http.MethodPost, "/lost-and-found", &bigBuf)
	bigReq.Header.Set("Content-Type", bigMW.FormDataContentType())
	bigW := httptest.NewRecorder()
	r.ServeHTTP(bigW, bigReq)
	if bigW.Code != http.StatusBadRequest {
		t.Errorf("oversized photo expected 400, got %d", bigW.Code)
	}

	// 5. Return item disposition (Image #2) pulled automatically from members/guests table
	gID := "guest-1"
	mID := "mem-1"
	repo.owners = []OwnerOption{
		{
			Source:     "member",
			GuestId:    &gID,
			MemberId:   &mID,
			MemberCode: "CML-123456",
			Name:       "Budi Santoso",
			Email:      "budi@example.com",
			Phone:      "081234567890",
			Address:    "Jl. Sudirman No. 10, Batam, 29432",
		},
	}

	// Owner search endpoint
	ownReq := httptest.NewRequest(http.MethodGet, "/lost-and-found/owners?search=Budi", nil)
	ownW := httptest.NewRecorder()
	r.ServeHTTP(ownW, ownReq)
	if ownW.Code != http.StatusOK || !strings.Contains(ownW.Body.String(), "CML-123456") {
		t.Fatalf("SearchOwners expected 200 with CML-123456, got %d: %s", ownW.Code, ownW.Body.String())
	}

	// Pass only owner_member_id -> backend auto-fills owner_name, owner_phone, owner_address & owner_guest_id
	retBody := `{
		"returned_date": "2026-12-30",
		"owner_member_id": "mem-1"
	}`
	retReq := httptest.NewRequest(http.MethodPatch, "/lost-and-found/"+report.Id+"/return", bytes.NewBufferString(retBody))
	retReq.Header.Set("Content-Type", "application/json")
	retW := httptest.NewRecorder()
	r.ServeHTTP(retW, retReq)
	if retW.Code != http.StatusOK {
		t.Fatalf("ReturnItem expected 200, got %d: %s", retW.Code, retW.Body.String())
	}
	var retResp struct {
		Data LostAndFoundReport `json:"data"`
	}
	_ = json.Unmarshal(retW.Body.Bytes(), &retResp)
	if retResp.Data.Status != StatusReturned ||
		retResp.Data.OwnerName != "Budi Santoso" ||
		retResp.Data.OwnerPhone != "081234567890" ||
		retResp.Data.OwnerAddress != "Jl. Sudirman No. 10, Batam, 29432" ||
		retResp.Data.OwnerGuestId == nil || *retResp.Data.OwnerGuestId != "guest-1" ||
		retResp.Data.OwnerMemberId == nil || *retResp.Data.OwnerMemberId != "mem-1" ||
		retResp.Data.ReturnedDate == nil || *retResp.Data.ReturnedDate != "2026-12-30" {
		t.Fatalf("unexpected returned report: %+v", retResp.Data)
	}

	// Unknown member ID must fail cleanly
	if _, err := svc.ReturnItem(mpResp.Data.Id, "fd-1", "Front Desk", &ReturnItemRequest{
		ReturnedDate:  "2026-12-30",
		OwnerMemberId: ptrStr("missing-mem"),
	}); err == nil {
		t.Errorf("expected error for unknown owner_member_id")
	}

	// 6. Log guest email notification
	emailReq := httptest.NewRequest(http.MethodPatch, "/lost-and-found/"+report.Id+"/email-log", bytes.NewBufferString(`{"email_sent_to":"budi@example.com"}`))
	emailReq.Header.Set("Content-Type", "application/json")
	emailW := httptest.NewRecorder()
	r.ServeHTTP(emailW, emailReq)
	if emailW.Code != http.StatusOK {
		t.Fatalf("LogEmail expected 200, got %d: %s", emailW.Code, emailW.Body.String())
	}

	// 7. List & filter + summary
	listReq := httptest.NewRequest(http.MethodGet, "/lost-and-found?status=returned&search=Budi", nil)
	listW := httptest.NewRecorder()
	r.ServeHTTP(listW, listReq)
	if listW.Code != http.StatusOK {
		t.Fatalf("List expected 200, got %d", listW.Code)
	}
	var listResp struct {
		Data ListResponse `json:"data"`
	}
	_ = json.Unmarshal(listW.Body.Bytes(), &listResp)
	if listResp.Data.Total != 1 || listResp.Data.Summary.Total != 2 || listResp.Data.Summary.Returned != 1 || listResp.Data.Summary.Stored != 1 {
		t.Fatalf("unexpected list/summary: %+v", listResp.Data)
	}

	// 8. Delete
	delReq := httptest.NewRequest(http.MethodDelete, "/lost-and-found/"+mpResp.Data.Id, nil)
	delW := httptest.NewRecorder()
	r.ServeHTTP(delW, delReq)
	if delW.Code != http.StatusOK {
		t.Fatalf("Delete expected 200, got %d", delW.Code)
	}
	if _, err := svc.GetById(mpResp.Data.Id); err == nil {
		t.Errorf("expected deleted report to return not found")
	}
}

func ptrStr(s string) *string { return &s }

func TestLostAndFoundRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB: %v", err)
	}
	repo := NewRepository(db)

	state.QueueResult([]string{"count"}, [][]driver.Value{{int64(1)}})
	state.QueueResult([]string{"id", "report_no", "item_name", "status"}, [][]driver.Value{{"lf-1", "LF-20261229-001", "Dompet", StatusStored}})
	items, total, err := repo.List(ReportFilter{Status: StatusStored, Search: "dompet", RoomNumber: "201", Date: "2026-12-29"})
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("List failed: total=%d len=%d err=%v", total, len(items), err)
	}

	state.QueueResult([]string{"id", "report_no", "item_name", "status"}, [][]driver.Value{{"lf-1", "LF-20261229-001", "Dompet", StatusStored}})
	if got, err := repo.GetById("lf-1"); err != nil || got.Id != "lf-1" {
		t.Fatalf("GetById failed: %v", err)
	}

	state.QueueResult([]string{"count"}, [][]driver.Value{{int64(3)}})
	if cnt, err := repo.CountByDate("2026-12-29"); err != nil || cnt != 3 {
		t.Fatalf("CountByDate failed: cnt=%d err=%v", cnt, err)
	}

	if err := repo.Create(&LostAndFoundReport{Id: "lf-2", ReportNo: "LF-20261229-002", ItemName: "Key", LocationFound: "LIFT", FoundDate: "2026-12-29", Status: StatusStored}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// FindOwner by member_id (loads member + linked guest address)
	state.Reset()
	state.QueueResult([]string{"id", "member_code", "guest_id", "full_name", "email", "phone"}, [][]driver.Value{
		{"mem-1", "CML-000101", "guest-1", "Budi Santoso", "budi@example.com", "08123"},
	})
	state.QueueResult([]string{"id", "first_name", "last_name", "email", "phone", "address", "city", "postal_code"}, [][]driver.Value{
		{"guest-1", "Budi", "Santoso", "budi@example.com", "08123", "Jl. Sudirman 10", "Batam", "29432"},
	})
	owner, err := repo.FindOwner(nil, ptrStr("mem-1"))
	if err != nil || owner == nil || owner.Name != "Budi Santoso" || owner.Address != "Jl. Sudirman 10, Batam, 29432" || owner.GuestId == nil || *owner.GuestId != "guest-1" {
		t.Fatalf("FindOwner by member failed: %+v err=%v", owner, err)
	}

	// SearchOwners merges members and guests
	state.Reset()
	state.QueueResult([]string{"id", "member_code", "guest_id", "full_name", "email", "phone"}, [][]driver.Value{
		{"mem-1", "CML-000101", "guest-1", "Budi Santoso", "budi@example.com", "08123"},
	})
	state.QueueResult([]string{"id", "first_name", "last_name", "email", "phone", "address", "city", "postal_code"}, [][]driver.Value{
		{"guest-1", "Budi", "Santoso", "budi@example.com", "08123", "Jl. Sudirman 10", "Batam", "29432"},
	})
	state.QueueResult([]string{"id", "first_name", "last_name", "email", "phone", "address", "city", "postal_code"}, [][]driver.Value{
		{"guest-1", "Budi", "Santoso", "budi@example.com", "08123", "Jl. Sudirman 10", "Batam", "29432"},
		{"guest-2", "Siti", "Aminah", "siti@example.com", "08999", "Jl. Nagoya", "Batam", "29444"},
	})
	owners, err := repo.SearchOwners("", 10)
	if err != nil || len(owners) != 2 || owners[0].Source != "member" || owners[1].Source != "guest" {
		t.Fatalf("SearchOwners failed: %+v err=%v", owners, err)
	}
}
