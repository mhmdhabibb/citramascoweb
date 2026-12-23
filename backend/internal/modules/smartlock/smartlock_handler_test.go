package smartlock

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type mockSmartLockRepo struct {
	creds map[string]*RoomAccessCredential
	logs  []RoomAccessLog
	err   error
}

func newMockSmartLockRepo() *mockSmartLockRepo {
	return &mockSmartLockRepo{creds: make(map[string]*RoomAccessCredential)}
}

func (m *mockSmartLockRepo) FindCredentialsByUnit(unitId string) ([]RoomAccessCredential, error) {
	if m.err != nil {
		return nil, m.err
	}
	var out []RoomAccessCredential
	for _, c := range m.creds {
		if c.RoomUnitId == unitId {
			out = append(out, *c)
		}
	}
	return out, nil
}
func (m *mockSmartLockRepo) FindCredentialsByReservation(resId string) ([]RoomAccessCredential, error) {
	if m.err != nil {
		return nil, m.err
	}
	var out []RoomAccessCredential
	for _, c := range m.creds {
		if c.ReservationId != nil && *c.ReservationId == resId {
			out = append(out, *c)
		}
	}
	return out, nil
}
func (m *mockSmartLockRepo) CreateCredential(cred *RoomAccessCredential) error {
	if m.err != nil {
		return m.err
	}
	cp := *cred
	m.creds[cred.Id] = &cp
	return nil
}
func (m *mockSmartLockRepo) UpdateCredential(cred *RoomAccessCredential) error {
	if m.err != nil {
		return m.err
	}
	cp := *cred
	m.creds[cred.Id] = &cp
	return nil
}
func (m *mockSmartLockRepo) FindCredentialById(id string) (*RoomAccessCredential, error) {
	if m.err != nil {
		return nil, m.err
	}
	c, ok := m.creds[id]
	if !ok {
		return nil, errors.New("credential not found")
	}
	cp := *c
	return &cp, nil
}
func (m *mockSmartLockRepo) FindLogs(unitId string, limit, offset int) ([]RoomAccessLog, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}
	return m.logs, int64(len(m.logs)), nil
}
func (m *mockSmartLockRepo) CreateLog(log *RoomAccessLog) error {
	if m.err != nil {
		return m.err
	}
	m.logs = append(m.logs, *log)
	return nil
}

func setupSLRouter(h *SmartLockHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/units/:unitId/credentials", h.GetUnitCredentials)
	r.GET("/reservations/:reservationId/credentials", h.GetReservationCredentials)
	r.POST("/credentials", h.GenerateCredential)
	r.POST("/credentials/:id/revoke", h.RevokeCredential)
	r.GET("/logs", h.GetAccessLogs)
	r.POST("/logs", h.RecordAccessLog)
	return r
}

func execSLReq(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestSmartLockService(t *testing.T) {
	repo := newMockSmartLockRepo()
	svc := NewSmartLockService(repo)

	resId := "res-1"
	now := time.Now()
	cred, err := svc.GenerateCredential(&CreateCredentialRequest{
		ReservationId: &resId, RoomUnitId: "u-1", CredentialType: "pin",
		ValidFrom: now, ValidUntil: now.Add(24 * time.Hour),
	})
	if err != nil || len(cred.CredentialValue) != 6 || cred.Status != "active" {
		t.Fatalf("GenerateCredential auto PIN failed: %+v err=%v", cred, err)
	}
	if list, err := svc.GetCredentialsByUnit("u-1"); err != nil || len(list) != 1 {
		t.Fatalf("GetCredentialsByUnit failed: %v", err)
	}
	if list, err := svc.GetCredentialsByReservation("res-1"); err != nil || len(list) != 1 {
		t.Fatalf("GetCredentialsByReservation failed: %v", err)
	}
	if err := svc.RevokeCredential(cred.Id); err != nil || repo.creds[cred.Id].Status != "revoked" {
		t.Fatalf("RevokeCredential failed: %v", err)
	}
	if err := svc.RevokeCredential("missing"); err == nil {
		t.Errorf("expected error revoking missing credential")
	}

	if _, err := svc.RecordLog(&RecordAccessLogRequest{RoomUnitId: "u-1", CredentialType: "pin", Success: true}); err != nil {
		t.Fatalf("RecordLog failed: %v", err)
	}
	if logs, total, err := svc.GetAccessLogs("u-1", 0, 0); err != nil || total != 1 || len(logs) != 1 {
		t.Fatalf("GetAccessLogs failed: total=%d err=%v", total, err)
	}

	repo.err = errors.New("db fail")
	if _, err := svc.GenerateCredential(&CreateCredentialRequest{RoomUnitId: "u-1"}); err == nil {
		t.Errorf("expected error from GenerateCredential")
	}
	if _, err := svc.RecordLog(&RecordAccessLogRequest{RoomUnitId: "u-1"}); err == nil {
		t.Errorf("expected error from RecordLog")
	}
}

func TestSmartLockHandler(t *testing.T) {
	repo := newMockSmartLockRepo()
	h := NewSmartLockHandler(NewSmartLockService(repo))
	r := setupSLRouter(h)

	credBody := `{"room_unit_id":"u-1","credential_type":"pin","valid_from":"2026-01-01T00:00:00Z","valid_until":"2026-01-02T00:00:00Z"}`
	if w := execSLReq(r, "POST", "/credentials", credBody); w.Code != http.StatusCreated {
		t.Fatalf("GenerateCredential expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var cId string
	for k := range repo.creds {
		cId = k
	}
	if w := execSLReq(r, "GET", "/units/u-1/credentials", ""); w.Code != http.StatusOK {
		t.Fatalf("GetUnitCredentials expected 200, got %d", w.Code)
	}
	if w := execSLReq(r, "GET", "/reservations/r-1/credentials", ""); w.Code != http.StatusOK {
		t.Fatalf("GetReservationCredentials expected 200, got %d", w.Code)
	}
	if w := execSLReq(r, "POST", "/credentials/"+cId+"/revoke", ""); w.Code != http.StatusOK {
		t.Fatalf("RevokeCredential expected 200, got %d", w.Code)
	}
	if w := execSLReq(r, "POST", "/logs", `{"room_unit_id":"u-1","credential_type":"pin","success":true}`); w.Code != http.StatusCreated {
		t.Fatalf("RecordAccessLog expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if w := execSLReq(r, "GET", "/logs?unit_id=u-1&page=1&limit=10", ""); w.Code != http.StatusOK {
		t.Fatalf("GetAccessLogs expected 200, got %d", w.Code)
	}

	// Bad JSON (400)
	if w := execSLReq(r, "POST", "/credentials", `{bad`); w.Code != http.StatusBadRequest {
		t.Errorf("GenerateCredential bad json expected 400, got %d", w.Code)
	}
	if w := execSLReq(r, "POST", "/logs", `{bad`); w.Code != http.StatusBadRequest {
		t.Errorf("RecordAccessLog bad json expected 400, got %d", w.Code)
	}

	// Error paths (500/400)
	repo.err = errors.New("db fail")
	for _, path := range []string{"/units/u-1/credentials", "/reservations/r-1/credentials", "/logs"} {
		if w := execSLReq(r, "GET", path, ""); w.Code != http.StatusInternalServerError {
			t.Errorf("GET %s db error expected 500, got %d", path, w.Code)
		}
	}
	if w := execSLReq(r, "POST", "/credentials/x/revoke", ""); w.Code != http.StatusBadRequest {
		t.Errorf("RevokeCredential db error expected 400, got %d", w.Code)
	}
}
