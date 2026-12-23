package guest

import (
	"bytes"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// mockGuestRepo implements GuestRepository for service unit tests.
type mockGuestRepo struct {
	findIdentityTypesFn    func() ([]IdentityType, error)
	findIdentityTypeByIdFn func(id string) (*IdentityType, error)
	createIdentityTypeFn   func(e *IdentityType) error
	updateIdentityTypeFn   func(e *IdentityType) error
	deleteIdentityTypeFn   func(id string) error
	findGuestsFn           func(search string, limit, offset int) ([]Guest, int64, error)
	findGuestByIdFn        func(id string) (*Guest, error)
	createGuestFn          func(e *Guest) error
	updateGuestFn          func(e *Guest) error
	deleteGuestFn          func(id string) error
}

func (m *mockGuestRepo) FindIdentityTypes() ([]IdentityType, error) { return m.findIdentityTypesFn() }
func (m *mockGuestRepo) FindIdentityTypeById(id string) (*IdentityType, error) {
	return m.findIdentityTypeByIdFn(id)
}
func (m *mockGuestRepo) CreateIdentityType(e *IdentityType) error { return m.createIdentityTypeFn(e) }
func (m *mockGuestRepo) UpdateIdentityType(e *IdentityType) error { return m.updateIdentityTypeFn(e) }
func (m *mockGuestRepo) DeleteIdentityType(id string) error       { return m.deleteIdentityTypeFn(id) }
func (m *mockGuestRepo) FindGuests(s string, l, o int) ([]Guest, int64, error) {
	return m.findGuestsFn(s, l, o)
}
func (m *mockGuestRepo) FindGuestById(id string) (*Guest, error) { return m.findGuestByIdFn(id) }
func (m *mockGuestRepo) CreateGuest(e *Guest) error              { return m.createGuestFn(e) }
func (m *mockGuestRepo) UpdateGuest(e *Guest) error              { return m.updateGuestFn(e) }
func (m *mockGuestRepo) DeleteGuest(id string) error             { return m.deleteGuestFn(id) }

func TestGuestService(t *testing.T) {
	var createdGuest *Guest
	var updatedGuest *Guest
	repo := &mockGuestRepo{
		findIdentityTypesFn: func() ([]IdentityType, error) { return []IdentityType{{Id: "i1", Name: "KTP"}}, nil },
		findIdentityTypeByIdFn: func(id string) (*IdentityType, error) {
			if id == "missing" {
				return nil, errors.New("not found")
			}
			return &IdentityType{Id: id, Name: "KTP"}, nil
		},
		createIdentityTypeFn: func(e *IdentityType) error { return nil },
		updateIdentityTypeFn: func(e *IdentityType) error { return nil },
		deleteIdentityTypeFn: func(id string) error { return nil },
		findGuestsFn: func(s string, l, o int) ([]Guest, int64, error) {
			if l != 20 || o != 0 {
				t.Errorf("expected default limit=20 offset=0, got %d %d", l, o)
			}
			return []Guest{{Id: "g1", FirstName: "John"}}, 1, nil
		},
		findGuestByIdFn: func(id string) (*Guest, error) {
			if id == "missing" {
				return nil, errors.New("guest not found")
			}
			return &Guest{Id: id, FirstName: "John"}, nil
		},
		createGuestFn: func(e *Guest) error { createdGuest = e; return nil },
		updateGuestFn: func(e *Guest) error { updatedGuest = e; return nil },
		deleteGuestFn: func(id string) error { return nil },
	}
	svc := NewGuestService(repo)

	if list, err := svc.GetAllIdentityTypes(); err != nil || len(list) != 1 {
		t.Fatalf("GetAllIdentityTypes failed: %v %v", list, err)
	}
	if _, err := svc.GetIdentityTypeById("i1"); err != nil {
		t.Fatalf("GetIdentityTypeById failed: %v", err)
	}
	if item, err := svc.CreateIdentityType(&CreateIdentityTypeRequest{Name: "Passport"}); err != nil || item.Name != "Passport" {
		t.Fatalf("CreateIdentityType failed: %v %v", item, err)
	}
	if _, err := svc.UpdateIdentityType("missing", &UpdateIdentityTypeRequest{Name: "SIM"}); err == nil {
		t.Fatal("expected error")
	}
	if item, err := svc.UpdateIdentityType("i1", &UpdateIdentityTypeRequest{Name: "SIM"}); err != nil || item.Name != "SIM" {
		t.Fatalf("UpdateIdentityType failed: %v %v", item, err)
	}
	if err := svc.DeleteIdentityType("i1"); err != nil {
		t.Fatalf("DeleteIdentityType failed: %v", err)
	}
	if list, total, err := svc.GetAllGuests("john", 0, 0); err != nil || total != 1 || len(list) != 1 {
		t.Fatalf("GetAllGuests failed: %v %d %v", list, total, err)
	}
	if _, err := svc.GetGuestById("g1"); err != nil {
		t.Fatalf("GetGuestById failed: %v", err)
	}
	if _, err := svc.CreateGuest(&CreateGuestRequest{}); err == nil {
		t.Fatal("expected first_name required error")
	}
	if _, err := svc.CreateGuest(&CreateGuestRequest{FirstName: "A", DateOfBirth: "bad-date"}); err == nil {
		t.Fatal("expected invalid dob error")
	}
	if _, err := svc.CreateGuest(&CreateGuestRequest{
		FirstName:   "John",
		CompanyName: "Acme",
		Postal:      "12345",
		DateOfBirth: "1990-05-01",
	}); err != nil {
		t.Fatalf("CreateGuest failed: %v", err)
	}
	if createdGuest.Organization != "Acme" || createdGuest.PostalCode != "12345" || createdGuest.Country != "Indonesia" || createdGuest.GuestType != "regular" {
		t.Fatalf("unexpected guest defaults/aliases: %+v", createdGuest)
	}
	if _, err := svc.UpdateGuest("missing", &UpdateGuestRequest{}); err == nil {
		t.Fatal("expected not found")
	}
	if _, err := svc.UpdateGuest("g1", &UpdateGuestRequest{DateOfBirth: "bad"}); err == nil {
		t.Fatal("expected invalid dob")
	}
	if _, err := svc.UpdateGuest("g1", &UpdateGuestRequest{
		FirstName:   "Jane",
		Company:     "Corp",
		ZipCode:     "54321",
		DateOfBirth: "1992-01-02",
	}); err != nil {
		t.Fatalf("UpdateGuest failed: %v", err)
	}
	if updatedGuest.Organization != "Corp" || updatedGuest.PostalCode != "54321" {
		t.Fatalf("unexpected updated guest aliases: %+v", updatedGuest)
	}
	if err := svc.DeleteGuest("g1"); err != nil {
		t.Fatalf("DeleteGuest failed: %v", err)
	}
}

func TestGuestHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockGuestRepo{
		findIdentityTypesFn:    func() ([]IdentityType, error) { return []IdentityType{{Id: "i1"}}, nil },
		findIdentityTypeByIdFn: func(id string) (*IdentityType, error) { if id == "i1" { return &IdentityType{Id: "i1"}, nil }; return nil, errors.New("nf") },
		createIdentityTypeFn:   func(e *IdentityType) error { return nil },
		updateIdentityTypeFn:   func(e *IdentityType) error { return nil },
		deleteIdentityTypeFn:   func(id string) error { return nil },
		findGuestsFn:           func(s string, l, o int) ([]Guest, int64, error) { return []Guest{{Id: "g1"}}, 1, nil },
		findGuestByIdFn:        func(id string) (*Guest, error) { if id == "missing" { return nil, errors.New("nf") }; return &Guest{Id: id}, nil },
		createGuestFn:          func(e *Guest) error { return nil },
		updateGuestFn:          func(e *Guest) error { return nil },
		deleteGuestFn:          func(id string) error { return nil },
	}
	h := NewGuestHandler(NewGuestService(repo))
	r := gin.New()
	r.GET("/identity-types", h.GetIdentityTypes)
	r.POST("/identity-types", h.CreateIdentityType)
	r.PUT("/identity-types/:id", h.UpdateIdentityType)
	r.DELETE("/identity-types/:id", h.DeleteIdentityType)
	r.GET("/guests", h.GetGuests)
	r.GET("/guests/:id", h.GetGuestById)
	r.POST("/guests", h.CreateGuest)
	r.PUT("/guests/:id", h.UpdateGuest)
	r.DELETE("/guests/:id", h.DeleteGuest)

	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/identity-types", "", http.StatusOK},
		{http.MethodPost, "/identity-types", `{"name":"KTP"}`, http.StatusCreated},
		{http.MethodPost, "/identity-types", `{}`, http.StatusBadRequest},
		{http.MethodPut, "/identity-types/i1", `{"name":"SIM"}`, http.StatusOK},
		{http.MethodPut, "/identity-types/missing", `{"name":"SIM"}`, http.StatusBadRequest},
		{http.MethodDelete, "/identity-types/i1", "", http.StatusOK},
		{http.MethodGet, "/guests?search=a&page=1&limit=10", "", http.StatusOK},
		{http.MethodGet, "/guests/g1", "", http.StatusOK},
		{http.MethodGet, "/guests/missing", "", http.StatusNotFound},
		{http.MethodPost, "/guests", `{"first_name":"John"}`, http.StatusCreated},
		{http.MethodPost, "/guests", `{}`, http.StatusBadRequest},
		{http.MethodPut, "/guests/g1", `{"first_name":"Jane"}`, http.StatusOK},
		{http.MethodPut, "/guests/missing", `{"first_name":"Jane"}`, http.StatusBadRequest},
		{http.MethodDelete, "/guests/g1", "", http.StatusOK},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s %s: got %d, want %d (%s)", tc.method, tc.path, w.Code, tc.want, w.Body.String())
		}
	}
}

func TestGuestRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatal(err)
	}
	repo := NewGuestRepository(db)

	state.QueueResult([]string{"id", "name"}, [][]driver.Value{{"i1", "KTP"}})
	if list, err := repo.FindIdentityTypes(); err != nil || len(list) != 1 {
		t.Fatalf("FindIdentityTypes: %v %v", list, err)
	}
	state.QueueResult([]string{"id", "name"}, [][]driver.Value{{"i1", "KTP"}})
	if item, err := repo.FindIdentityTypeById("i1"); err != nil || item == nil {
		t.Fatalf("FindIdentityTypeById: %v %v", item, err)
	}
	if err := repo.CreateIdentityType(&IdentityType{Id: "i1", Name: "KTP"}); err != nil {
		t.Fatalf("CreateIdentityType: %v", err)
	}
	if err := repo.UpdateIdentityType(&IdentityType{Id: "i1", Name: "SIM"}); err != nil {
		t.Fatalf("UpdateIdentityType: %v", err)
	}
	if err := repo.DeleteIdentityType("i1"); err != nil {
		t.Fatalf("DeleteIdentityType: %v", err)
	}

	// FindGuests: count then select
	state.QueueResult([]string{"count"}, [][]driver.Value{{int64(1)}})
	state.QueueResult([]string{"id", "first_name"}, [][]driver.Value{{"g1", "John"}})
	if list, total, err := repo.FindGuests("john", 0, 0); err != nil || total != 1 || len(list) != 1 {
		t.Fatalf("FindGuests: %v %d %v", list, total, err)
	}
	// FindGuestById not found
	state.QueueResult([]string{"id", "first_name"}, nil)
	if _, err := repo.FindGuestById("missing"); err == nil || err.Error() != "guest not found" {
		t.Fatalf("expected guest not found, got %v", err)
	}
	// FindGuestById found
	state.QueueResult([]string{"id", "first_name"}, [][]driver.Value{{"g1", "John"}})
	if g, err := repo.FindGuestById("g1"); err != nil || g.Id != "g1" {
		t.Fatalf("FindGuestById: %v %v", g, err)
	}
	if err := repo.CreateGuest(&Guest{Id: "g1", FirstName: "John"}); err != nil {
		t.Fatalf("CreateGuest: %v", err)
	}
	if err := repo.UpdateGuest(&Guest{Id: "g1", FirstName: "Jane"}); err != nil {
		t.Fatalf("UpdateGuest: %v", err)
	}
	if err := repo.DeleteGuest("g1"); err != nil {
		t.Fatalf("DeleteGuest: %v", err)
	}

	// DB error path
	state.SetError(errors.New("db error"))
	if _, err := repo.FindIdentityTypeById("i1"); err == nil {
		t.Fatal("expected db error")
	}
	if _, _, err := repo.FindGuests("", 10, 0); err == nil {
		t.Fatal("expected db error")
	}
	if _, err := repo.FindGuestById("g1"); err == nil {
		t.Fatal("expected db error")
	}
}
