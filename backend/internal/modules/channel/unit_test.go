package channel

import (
	"bytes"
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// mockChannelRepo implements ChannelRepository for service and handler unit tests.
type mockChannelRepo struct {
	findAllFn        func() ([]Channel, error)
	findFn           func(page int) ([]Channel, int, error)
	createFn         func(c *Channel) error
	findByIdFn       func(id string) (*Channel, error)
	findByNameFn     func(name string) (*Channel, error)
	updateFn         func(c *Channel, id string) error
	deleteFn         func(id string) error
	getLastChannelFn func() (*Channel, error)
}

func (m *mockChannelRepo) FindAll() ([]Channel, error)          { return m.findAllFn() }
func (m *mockChannelRepo) Find(page int) ([]Channel, int, error) { return m.findFn(page) }
func (m *mockChannelRepo) Create(c *Channel) error               { return m.createFn(c) }
func (m *mockChannelRepo) FindById(id string) (*Channel, error)  { return m.findByIdFn(id) }
func (m *mockChannelRepo) FindByName(name string) (*Channel, error) {
	return m.findByNameFn(name)
}
func (m *mockChannelRepo) Update(c *Channel, id string) error { return m.updateFn(c, id) }
func (m *mockChannelRepo) Delete(id string) error             { return m.deleteFn(id) }
func (m *mockChannelRepo) GetLastChannel() (*Channel, error)  { return m.getLastChannelFn() }

func TestChannelService(t *testing.T) {
	var lastCreated *Channel
	repo := &mockChannelRepo{
		findAllFn:    func() ([]Channel, error) { return []Channel{{Id: "1", Code: "C-1", Name: "Walk-in"}}, nil },
		findFn:       func(page int) ([]Channel, int, error) { return []Channel{{Id: "1"}}, 1, nil },
		findByIdFn:   func(id string) (*Channel, error) { return &Channel{Id: id, Name: "Walk-in"}, nil },
		findByNameFn: func(name string) (*Channel, error) { return &Channel{Id: "1", Name: name}, nil },
		createFn:     func(c *Channel) error { lastCreated = c; return nil },
		updateFn:     func(c *Channel, id string) error { return nil },
		deleteFn:     func(id string) error { return nil },
		getLastChannelFn: func() (*Channel, error) {
			return &Channel{Id: "1", Code: "C-3"}, nil
		},
	}
	svc := NewChannelService(repo)

	if list, err := svc.FindAll(); err != nil || len(list) != 1 {
		t.Fatalf("FindAll: %v %v", list, err)
	}
	if list, total, err := svc.Find(1); err != nil || total != 1 || len(list) != 1 {
		t.Fatalf("Find: %v %d %v", list, total, err)
	}
	if ch, err := svc.FindById("1"); err != nil || ch.Id != "1" {
		t.Fatalf("FindById: %v %v", ch, err)
	}
	if ch, err := svc.FindByName("OTA"); err != nil || ch.Name != "OTA" {
		t.Fatalf("FindByName: %v %v", ch, err)
	}
	if err := svc.Create(&dto.CreateChannelRequest{Name: "Booking"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if lastCreated.Code != "C-4" {
		t.Fatalf("expected C-4, got %q", lastCreated.Code)
	}
	// First channel (no last channel) -> C-1
	repo.getLastChannelFn = func() (*Channel, error) { return nil, nil }
	if err := svc.Create(&dto.CreateChannelRequest{Name: "Direct"}); err != nil {
		t.Fatalf("Create first: %v", err)
	}
	if lastCreated.Code != "C-1" {
		t.Fatalf("expected C-1, got %q", lastCreated.Code)
	}
	if err := svc.Update("1", &dto.UpdateChannelRequest{Name: "Updated"}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := svc.Delete("1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.GetLastChannel(); err != nil {
		t.Fatalf("GetLastChannel: %v", err)
	}
}

func TestChannelHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockChannelRepo{
		findAllFn: func() ([]Channel, error) { return []Channel{{Id: "1"}}, nil },
		findFn:    func(page int) ([]Channel, int, error) { return []Channel{{Id: "1"}}, 1, nil },
		findByIdFn: func(id string) (*Channel, error) {
			if id == "err" {
				return nil, errors.New("boom")
			}
			return &Channel{Id: id}, nil
		},
		findByNameFn: func(name string) (*Channel, error) {
			if name == "dup" {
				return &Channel{Id: "1", Name: "dup"}, nil
			}
			return nil, nil
		},
		createFn:         func(c *Channel) error { return nil },
		updateFn:         func(c *Channel, id string) error { return nil },
		deleteFn:         func(id string) error { return nil },
		getLastChannelFn: func() (*Channel, error) { return &Channel{Id: "1"}, nil },
	}
	h := NewChannelHandler(NewChannelService(repo))
	r := gin.New()
	r.GET("/channels/all", h.GetAll)
	r.GET("/channels", h.Get)
	r.POST("/channels", h.Store)
	r.PUT("/channels/:id", h.Update)
	r.DELETE("/channels/:id", h.Delete)
	r.GET("/channels/last", h.GetLastChannel)
	r.GET("/channels/:id", h.GetById)
	r.GET("/channels/by-name", h.GetByName)

	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/channels/all", "", http.StatusOK},
		{http.MethodGet, "/channels?page=0", "", http.StatusOK},
		{http.MethodPost, "/channels", `{"name":"OTA"}`, http.StatusOK},
		{http.MethodPost, "/channels", `{"name":"dup"}`, http.StatusBadRequest},
		{http.MethodPost, "/channels", `{`, http.StatusBadRequest},
		{http.MethodPut, "/channels/1", `{"name":"New"}`, http.StatusOK},
		{http.MethodPut, "/channels/err", `{"name":"New"}`, http.StatusBadRequest},
		{http.MethodDelete, "/channels/1", "", http.StatusOK},
		{http.MethodGet, "/channels/last", "", http.StatusOK},
		{http.MethodGet, "/channels/1", "", http.StatusOK},
		{http.MethodGet, "/channels/err", "", http.StatusBadRequest},
		{http.MethodGet, "/channels/by-name?name=OTA", "", http.StatusOK},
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

func TestChannelRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatal(err)
	}
	repo := NewChannelRepository(db)

	state.QueueResult([]string{"id", "code", "name"}, [][]driver.Value{{"1", "C-1", "Direct"}})
	if list, err := repo.FindAll(); err != nil || len(list) != 1 {
		t.Fatalf("FindAll: %v %v", list, err)
	}
	state.QueueResult([]string{"count"}, [][]driver.Value{{int64(1)}})
	state.QueueResult([]string{"id", "code", "name"}, [][]driver.Value{{"1", "C-1", "Direct"}})
	if list, total, err := repo.Find(1); err != nil || total != 1 || len(list) != 1 {
		t.Fatalf("Find: %v %d %v", list, total, err)
	}
	state.QueueResult([]string{"id", "code", "name"}, nil)
	if ch, err := repo.FindById("missing"); err != nil || ch != nil {
		t.Fatalf("FindById missing: %v %v", ch, err)
	}
	state.QueueResult([]string{"id", "code", "name"}, [][]driver.Value{{"1", "C-1", "Direct"}})
	if ch, err := repo.FindByName("Direct"); err != nil || ch == nil {
		t.Fatalf("FindByName: %v %v", ch, err)
	}
	if err := repo.Create(&Channel{Id: "1", Code: "C-1", Name: "Direct"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := repo.Update(&Channel{Name: "Walk-in"}, "1"); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := repo.Delete("1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	state.QueueResult([]string{"id", "code", "name"}, nil)
	if ch, err := repo.GetLastChannel(); err != nil || ch != nil {
		t.Fatalf("GetLastChannel empty: %v %v", ch, err)
	}

	state.SetError(errors.New("db error"))
	if _, err := repo.FindAll(); err == nil {
		t.Fatal("expected db error")
	}
	if _, _, err := repo.Find(1); err == nil {
		t.Fatal("expected db error")
	}
	if _, err := repo.FindById("1"); err == nil {
		t.Fatal("expected db error")
	}
}
