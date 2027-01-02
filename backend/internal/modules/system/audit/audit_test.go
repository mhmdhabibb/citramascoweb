package audit

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"citramascoweb-backend/internal/testutil"

	"github.com/gin-gonic/gin"
)

func TestStaffAuditLogTableName(t *testing.T) {
	if got := (StaffAuditLog{}).TableName(); got != "staff_audit_logs" {
		t.Fatalf("expected staff_audit_logs, got %q", got)
	}
}

func TestRecord(t *testing.T) {
	t.Run("nil db is no-op", func(t *testing.T) {
		Record(nil, "u1", "create", "rooms", "r1", "{}")
	})

	t.Run("inserts audit log row", func(t *testing.T) {
		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatalf("NewStubDB failed: %v", err)
		}

		Record(db, "user-1", "update", "reservations", "res-1", `{"status":"approved"}`)

		if len(state.Queries()) == 0 {
			t.Fatal("expected INSERT query to be executed")
		}
		if !strings.Contains(strings.ToUpper(state.LastQuery()), "INSERT") {
			t.Fatalf("expected INSERT query, got: %s", state.LastQuery())
		}
	})
}

func TestAuditModuleRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("list audit logs without filters", func(t *testing.T) {
		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatalf("NewStubDB failed: %v", err)
		}
		now := time.Now()
		state.SetResult(
			[]string{"id", "user_id", "action", "target_table", "target_id", "payload", "created_at"},
			[][]driver.Value{
				{"a1", "u1", "create", "rooms", "r1", "{}", now},
			},
		)

		r := gin.New()
		mod := NewAuditModule(db)
		mod.RegisterRoutes(r.Group("/api"))

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/audit-logs", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		var body struct {
			Success bool            `json:"success"`
			Data    []StaffAuditLog `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if !body.Success || len(body.Data) != 1 || body.Data[0].Id != "a1" {
			t.Fatalf("unexpected response: %+v", body)
		}
	})

	t.Run("list audit logs with table and user_id filters", func(t *testing.T) {
		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatalf("NewStubDB failed: %v", err)
		}
		state.SetResult(
			[]string{"id", "user_id", "action", "target_table", "target_id", "payload", "created_at"},
			nil,
		)

		r := gin.New()
		NewAuditModule(db).RegisterRoutes(r.Group("/api"))

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/audit-logs?table=rooms&user_id=u1", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		q := state.LastQuery()
		if !strings.Contains(q, "target_table") || !strings.Contains(q, "user_id") {
			t.Fatalf("expected table and user_id filters in query, got: %s", q)
		}
	})

	t.Run("db error returns 500", func(t *testing.T) {
		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatalf("NewStubDB failed: %v", err)
		}
		state.SetError(errors.New("db failure"))

		r := gin.New()
		NewAuditModule(db).RegisterRoutes(r.Group("/api"))

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/audit-logs", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d: %s", w.Code, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), "db failure") {
			t.Fatalf("expected error message in body, got: %s", w.Body.String())
		}
	})
}
