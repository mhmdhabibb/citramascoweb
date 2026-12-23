package auth

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"citramascoweb-backend/internal/testutil"

	"github.com/gin-gonic/gin"
)

// mockAuthService implements AuthService for handler unit tests.
type mockAuthService struct {
	signInFn     func(req *SignInRequest) (*SignInResponse, error)
	getProfileFn func(userId string, token string) (*SignInResponse, error)
}

func (m *mockAuthService) SignIn(req *SignInRequest) (*SignInResponse, error) {
	return m.signInFn(req)
}

func (m *mockAuthService) GetProfile(userId string, token string) (*SignInResponse, error) {
	return m.getProfileFn(userId, token)
}

func setupAuthRouter(h *authHandler, setUserCtx bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/sign-in", h.SignIn)
	r.GET("/me", func(c *gin.Context) {
		if setUserCtx {
			c.Set("user_id", "u-123")
			c.Set("role", "reception")
		}
		h.Profile(c)
	})
	return r
}

func TestAuthHandler_SignIn(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := &mockAuthService{
			signInFn: func(req *SignInRequest) (*SignInResponse, error) {
				if req.Username != "alice" || req.Password != "secret" {
					return nil, errors.New("bad creds")
				}
				return &SignInResponse{
					AccessToken:    "tok-1",
					CitramascoRole: "admin",
					Role:           "admin",
					FirstName:      "Alice",
				}, nil
			},
		}
		h := NewAuthHandler(svc)
		r := setupAuthRouter(h, false)

		body, _ := json.Marshal(SignInRequest{Username: "alice", Password: "secret"})
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/sign-in", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	})

	t.Run("bad request missing fields", func(t *testing.T) {
		h := NewAuthHandler(&mockAuthService{})
		r := setupAuthRouter(h, false)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/sign-in", bytes.NewBufferString(`{"username":"alice"}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
	})

	t.Run("unauthorized service error", func(t *testing.T) {
		svc := &mockAuthService{
			signInFn: func(req *SignInRequest) (*SignInResponse, error) {
				return nil, errors.New("invalid credentials")
			},
		}
		h := NewAuthHandler(svc)
		r := setupAuthRouter(h, false)

		body, _ := json.Marshal(SignInRequest{Username: "alice", Password: "wrong"})
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/sign-in", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", w.Code)
		}
	})
}

func TestAuthHandler_Profile(t *testing.T) {
	t.Run("success with bearer token", func(t *testing.T) {
		var gotUser, gotTok string
		svc := &mockAuthService{
			getProfileFn: func(userId, token string) (*SignInResponse, error) {
				gotUser = userId
				gotTok = token
				return &SignInResponse{AccessToken: token, Role: "admin"}, nil
			},
		}
		h := NewAuthHandler(svc)
		r := setupAuthRouter(h, true)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/me", nil)
		req.Header.Set("Authorization", "Bearer my-jwt")
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if gotUser != "u-123" || gotTok != "my-jwt" {
			t.Fatalf("unexpected args user=%q tok=%q", gotUser, gotTok)
		}
	})

	t.Run("fallback when service errors", func(t *testing.T) {
		svc := &mockAuthService{
			getProfileFn: func(userId, token string) (*SignInResponse, error) {
				return nil, errors.New("upstream down")
			},
		}
		h := NewAuthHandler(svc)
		r := setupAuthRouter(h, true)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/me", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 fallback, got %d", w.Code)
		}
		var resp map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		data, _ := resp["data"].(map[string]any)
		if data["user_id"] != "u-123" || data["role"] != "reception" {
			t.Fatalf("unexpected fallback data: %+v", data)
		}
	})
}

func TestAuthHelpers(t *testing.T) {
	t.Run("cleanStr", func(t *testing.T) {
		if got := cleanStr("Front-Desk_Staff. 1"); got != "frontdeskstaff1" {
			t.Fatalf("unexpected cleanStr result: %q", got)
		}
	})

	t.Run("extractDepartmentAndPosition", func(t *testing.T) {
		d, p := extractDepartmentAndPosition(nil)
		if d != "" || p != "" {
			t.Fatalf("expected empty for nil user, got %q %q", d, p)
		}
		u := &ExternalUser{
			Employee: &EmployeeInfo{
				Department: &DepartmentInfo{Name: "Front Office"},
				Position:   &PositionInfo{Name: "Receptionist"},
			},
		}
		d, p = extractDepartmentAndPosition(u)
		if d != "Front Office" || p != "Receptionist" {
			t.Fatalf("unexpected dept/pos: %q %q", d, p)
		}
	})

	t.Run("mapDepartmentAndPositionToRole", func(t *testing.T) {
		cases := []struct {
			name string
			user *ExternalUser
			want string
		}{
			{"admin role", &ExternalUser{Role: "Super Admin"}, "admin"},
			{"general manager", &ExternalUser{Employee: &EmployeeInfo{Position: &PositionInfo{Name: "General Manager"}}}, "manager"},
			{"housekeeping dept", &ExternalUser{Employee: &EmployeeInfo{Department: &DepartmentInfo{Name: "HK"}}}, "housekeeping"},
			{"reception pos", &ExternalUser{Employee: &EmployeeInfo{Position: &PositionInfo{Name: "Front Desk"}}}, "reception"},
			{"finance dept", &ExternalUser{Employee: &EmployeeInfo{Department: &DepartmentInfo{Name: "Keuangan"}}}, "finance"},
			{"inventory pos", &ExternalUser{Employee: &EmployeeInfo{Position: &PositionInfo{Name: "Warehouse"}}}, "inventory"},
			{"supervisor role", &ExternalUser{Employee: &EmployeeInfo{Position: &PositionInfo{Name: "SPV"}}}, "manager"},
			{"default reception", &ExternalUser{Username: "someone"}, "reception"},
		}
		for _, tc := range cases {
			if got := mapDepartmentAndPositionToRole(tc.user); got != tc.want {
				t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
			}
		}
	})
}

func TestAuthService_GetExternalBaseURL(t *testing.T) {
	db, _, err := testutil.NewStubDB()
	if err != nil {
		t.Fatal(err)
	}
	svc := NewAuthService(db).(*authService)

	t.Setenv("EXTERNAL_AUTH_URL", "")
	if got := svc.getExternalBaseURL(); got != "https://api-hr.lnginternasional.com" {
		t.Fatalf("expected default URL, got %q", got)
	}
	t.Setenv("EXTERNAL_AUTH_URL", "https://example.com/")
	if got := svc.getExternalBaseURL(); got != "https://example.com" {
		t.Fatalf("expected trimmed URL, got %q", got)
	}
}

func TestAuthService_SignIn(t *testing.T) {
	t.Setenv("BYPASS_SHIFT_CHECK", "true")

	t.Run("success with existing user role", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/auth/sign-in" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"access_token":"at","refresh_token":"rt","user":{"id":"u1","name":"Alice","username":"admin","role":"admin"}}}`))
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatal(err)
		}
		// 1st query: user_roles lookup
		state.QueueResult([]string{"user_id", "role_id", "assigned_at"}, [][]driver.Value{{"u1", "r1", time.Now()}})
		// 2nd query: preload roles
		state.QueueResult([]string{"id", "name", "slug"}, [][]driver.Value{{"r1", "Admin", "admin"}})
		// 3rd query: permissions pluck
		state.QueueResult([]string{"name"}, [][]driver.Value{{"users.read"}})

		svc := NewAuthService(db)
		res, err := svc.SignIn(&SignInRequest{Username: "admin", Password: "pw"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.AccessToken != "at" || res.Role != "admin" {
			t.Fatalf("unexpected response: %+v", res)
		}
	})

	t.Run("success auto-assign when user role missing", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"data":{"access_token":"at","refresh_token":"rt","user":{"id":"u2","name":"Bob","username":"bob","role":"staff"}}}`))
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatal(err)
		}
		// 1st query: user_roles not found (empty result triggers gorm.ErrRecordNotFound)
		state.QueueResult([]string{"user_id", "role_id"}, nil)
		// 2nd query: target role by slug
		state.QueueResult([]string{"id", "name", "slug"}, [][]driver.Value{{"r-rec", "Reception", "reception"}})
		// 3rd query: permissions pluck
		state.QueueResult([]string{"name"}, [][]driver.Value{{"guests.read"}})

		svc := NewAuthService(db)
		res, err := svc.SignIn(&SignInRequest{Username: "bob", Password: "pw"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.CitramascoRole != "reception" {
			t.Fatalf("expected auto-assigned role reception, got %q", res.CitramascoRole)
		}
	})

	t.Run("error html response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("<html>error</html>"))
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		db, _, _ := testutil.NewStubDB()
		svc := NewAuthService(db)
		if _, err := svc.SignIn(&SignInRequest{Username: "a", Password: "b"}); err == nil {
			t.Fatal("expected error for HTML response")
		}
	})

	t.Run("error invalid json", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("{not-json"))
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		db, _, _ := testutil.NewStubDB()
		svc := NewAuthService(db)
		if _, err := svc.SignIn(&SignInRequest{Username: "a", Password: "b"}); err == nil {
			t.Fatal("expected error for invalid JSON")
		}
	})

	t.Run("error unauthorized response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"wrong pass"}`))
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		db, _, _ := testutil.NewStubDB()
		svc := NewAuthService(db)
		if _, err := svc.SignIn(&SignInRequest{Username: "a", Password: "b"}); err == nil {
			t.Fatal("expected error for 401 response")
		}
	})
}

func TestAuthService_GetProfile(t *testing.T) {
	t.Setenv("BYPASS_SHIFT_CHECK", "true")

	t.Run("success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"data":{"id":"u1","name":"Alice","username":"admin","role":"admin"}}`))
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatal(err)
		}
		// roleSlug pluck
		state.QueueResult([]string{"slug"}, [][]driver.Value{{"admin"}})
		// permissions pluck
		state.QueueResult([]string{"name"}, [][]driver.Value{{"all.manage"}})

		svc := NewAuthService(db)
		res, err := svc.GetProfile("u1", "tok")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Role != "admin" || res.AccessToken != "tok" {
			t.Fatalf("unexpected profile: %+v", res)
		}
	})

	t.Run("error non-200 status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		db, _, _ := testutil.NewStubDB()
		svc := NewAuthService(db)
		if _, err := svc.GetProfile("u1", "bad"); err == nil {
			t.Fatal("expected error for 401")
		}
	})

	t.Run("error empty user id", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"data":{}}`))
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		db, _, _ := testutil.NewStubDB()
		svc := NewAuthService(db)
		if _, err := svc.GetProfile("u1", "tok"); err == nil {
			t.Fatal("expected error for empty user id")
		}
	})
}

func TestAuthService_CheckShiftAccess(t *testing.T) {
	db, _, _ := testutil.NewStubDB()
	svc := NewAuthService(db).(*authService)

	t.Run("bypass env var", func(t *testing.T) {
		t.Setenv("BYPASS_SHIFT_CHECK", "true")
		if err := svc.checkShiftAccess("tok", &ExternalUser{}, "reception"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("admin bypass", func(t *testing.T) {
		t.Setenv("BYPASS_SHIFT_CHECK", "false")
		if err := svc.checkShiftAccess("tok", &ExternalUser{}, "admin"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("no employee id allowed", func(t *testing.T) {
		t.Setenv("BYPASS_SHIFT_CHECK", "false")
		if err := svc.checkShiftAccess("tok", &ExternalUser{}, "reception"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("day off allowed", func(t *testing.T) {
		t.Setenv("BYPASS_SHIFT_CHECK", "false")
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"success":true,"data":{"data":[{"employee_id":"emp-1","is_day_off":true}]}}`))
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		empId := "emp-1"
		if err := svc.checkShiftAccess("tok", &ExternalUser{EmployeeId: &empId}, "reception"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("no roster entry allowed", func(t *testing.T) {
		t.Setenv("BYPASS_SHIFT_CHECK", "false")
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"success":true,"data":{"data":[]}}`))
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		empId := "emp-1"
		if err := svc.checkShiftAccess("tok", &ExternalUser{EmployeeId: &empId}, "reception"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("hris non-200 error", func(t *testing.T) {
		t.Setenv("BYPASS_SHIFT_CHECK", "false")
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		empId := "emp-1"
		if err := svc.checkShiftAccess("tok", &ExternalUser{EmployeeId: &empId}, "reception"); err == nil {
			t.Fatal("expected error for non-200 roster response")
		}
	})

	t.Run("outside shift window denied", func(t *testing.T) {
		t.Setenv("BYPASS_SHIFT_CHECK", "false")
		loc := time.FixedZone("WIB", 7*3600)
		now := time.Now().In(loc)
		// Construct a 1-hour shift guaranteed to be far away (12 hours ahead).
		startHour := (now.Hour() + 12) % 24
		endHour := (startHour + 1) % 24
		payload := map[string]any{
			"success": true,
			"data": map[string]any{
				"data": []map[string]any{
					{
						"employee_id": "emp-1",
						"is_day_off":  false,
						"shift_master": map[string]any{
							"name":         "Test",
							"start_time":   time.Date(2000, 1, 1, startHour, 0, 0, 0, loc).Format("15:04"),
							"end_time":     time.Date(2000, 1, 1, endHour, 0, 0, 0, loc).Format("15:04"),
							"is_overnight": endHour < startHour,
						},
					},
				},
			},
		}
		b, _ := json.Marshal(payload)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(b)
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		empId := "emp-1"
		if err := svc.checkShiftAccess("tok", &ExternalUser{EmployeeId: &empId}, "reception"); err == nil {
			t.Fatal("expected error when outside shift window")
		}
	})
}
