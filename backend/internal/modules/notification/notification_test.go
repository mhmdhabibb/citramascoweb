package notification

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

type mockNotificationRepo struct {
	items           []Notification
	unreadCount     int64
	financeIds      []string
	hkIds           []string
	receptionIds    []string
	deviceTokens    []string
	created         []Notification
	markedId        string
	markedUserId    string
	savedTokenUser  string
	savedToken      string
	savedDeviceType string
	err             error
}

func (m *mockNotificationRepo) GetByUser(userId string) ([]Notification, error) {
	return m.items, m.err
}
func (m *mockNotificationRepo) GetUnreadCount(userId string) (int64, error) {
	return m.unreadCount, m.err
}
func (m *mockNotificationRepo) MarkRead(id, userId string) error {
	m.markedId = id
	m.markedUserId = userId
	return m.err
}
func (m *mockNotificationRepo) GetFinanceUserIds() ([]string, error) {
	return m.financeIds, m.err
}
func (m *mockNotificationRepo) GetHousekeepingUserIds() ([]string, error) {
	return m.hkIds, m.err
}
func (m *mockNotificationRepo) GetReceptionAndAdminUserIds() ([]string, error) {
	return m.receptionIds, m.err
}
func (m *mockNotificationRepo) CreateMany(items []Notification) error {
	if m.err != nil {
		return m.err
	}
	m.created = append(m.created, items...)
	return nil
}
func (m *mockNotificationRepo) SaveDeviceToken(userId, token, deviceType string) error {
	m.savedTokenUser = userId
	m.savedToken = token
	m.savedDeviceType = deviceType
	return m.err
}
func (m *mockNotificationRepo) GetDeviceTokensByUserIds(userIds []string) ([]string, error) {
	return m.deviceTokens, m.err
}

func TestNotificationService(t *testing.T) {
	t.Run("NotifyFinanceDeposit", func(t *testing.T) {
		repo := &mockNotificationRepo{financeIds: []string{"fin-1", "fin-2"}}
		svc := NewNotificationService(repo)
		if err := svc.NotifyFinanceDeposit(500000, "Budi", "BK-1", "res-1"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.created) != 2 || repo.created[0].Type != "deposit" {
			t.Fatalf("unexpected created notifications: %+v", repo.created)
		}

		// No recipients is no-op
		repoEmpty := &mockNotificationRepo{}
		if err := NewNotificationService(repoEmpty).NotifyFinanceDeposit(100, "A", "B", "C"); err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if len(repoEmpty.created) != 0 {
			t.Fatalf("expected 0 created notifications")
		}

		// Error propagation
		repoErr := &mockNotificationRepo{err: errors.New("boom")}
		if err := NewNotificationService(repoErr).NotifyFinanceDeposit(100, "A", "B", "C"); err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("NotifyDirtyRoom", func(t *testing.T) {
		repo := &mockNotificationRepo{hkIds: []string{"hk-1"}}
		if err := NewNotificationService(repo).NotifyDirtyRoom("101", "R101", "room-1"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.created) != 1 || repo.created[0].Type != "cleaning_task" {
			t.Fatalf("unexpected created: %+v", repo.created)
		}
		if err := NewNotificationService(&mockNotificationRepo{err: errors.New("db")}).NotifyDirtyRoom("101", "R101", "room-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("NotifyRoomCleaned", func(t *testing.T) {
		repo := &mockNotificationRepo{receptionIds: []string{"rec-1", "adm-1"}}
		if err := NewNotificationService(repo).NotifyRoomCleaned("101", "R101", "room-1"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.created) != 2 || repo.created[0].Type != "room_cleaned" {
			t.Fatalf("unexpected created: %+v", repo.created)
		}
		if err := NewNotificationService(&mockNotificationRepo{err: errors.New("db")}).NotifyRoomCleaned("101", "R101", "room-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("NotifyHousekeepingAssigned deduplicates and handles empty", func(t *testing.T) {
		repo := &mockNotificationRepo{}
		svc := NewNotificationService(repo)
		if err := svc.NotifyHousekeepingAssigned(nil, "101", "ru-1", "t-1", "Morning"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.created) != 0 {
			t.Fatal("expected no notifications for empty userIds")
		}

		if err := svc.NotifyHousekeepingAssigned([]string{"hk-1", "hk-1", "", "hk-2"}, "102", "ru-2", "", "Evening"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.created) != 2 || repo.created[0].ReferenceId != "ru-2" {
			t.Fatalf("unexpected created: %+v", repo.created)
		}
	})

	t.Run("GetMine, GetUnreadCount, MarkRead, SaveDeviceToken", func(t *testing.T) {
		repo := &mockNotificationRepo{
			items:       []Notification{{Id: "n1", UserId: "u1"}},
			unreadCount: 3,
		}
		svc := NewNotificationService(repo)

		items, err := svc.GetMine("u1")
		if err != nil || len(items) != 1 {
			t.Fatalf("unexpected GetMine result: %+v, err=%v", items, err)
		}
		cnt, err := svc.GetUnreadCount("u1")
		if err != nil || cnt != 3 {
			t.Fatalf("unexpected GetUnreadCount: %d, err=%v", cnt, err)
		}
		if err := svc.MarkRead("n1", "u1"); err != nil || repo.markedId != "n1" || repo.markedUserId != "u1" {
			t.Fatalf("unexpected MarkRead: err=%v id=%s uid=%s", err, repo.markedId, repo.markedUserId)
		}
		if err := svc.SaveDeviceToken("u1", "tok-123", "android"); err != nil || repo.savedToken != "tok-123" || repo.savedDeviceType != "android" {
			t.Fatalf("unexpected SaveDeviceToken: err=%v", err)
		}
	})
}

func TestNotificationHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	makeRouter := func(repo *mockNotificationRepo) *gin.Engine {
		h := NewNotificationHandler(NewNotificationService(repo))
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Set("user_id", "u1")
			c.Next()
		})
		r.GET("/notifications/", h.List)
		r.GET("/notifications/unread-count", h.UnreadCount)
		r.PATCH("/notifications/:id/read", h.MarkRead)
		r.POST("/notifications/device-token", h.SaveDeviceToken)
		return r
	}

	t.Run("happy paths", func(t *testing.T) {
		repo := &mockNotificationRepo{
			items:       []Notification{{Id: "n1", UserId: "u1", Title: "Hello"}},
			unreadCount: 2,
		}
		r := makeRouter(repo)

		// List
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/notifications/", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("List expected 200, got %d", w.Code)
		}

		// UnreadCount
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/notifications/unread-count", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("UnreadCount expected 200, got %d", w.Code)
		}

		// MarkRead
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/notifications/n1/read", nil))
		if w.Code != http.StatusOK || repo.markedId != "n1" {
			t.Fatalf("MarkRead expected 200, got %d", w.Code)
		}

		// SaveDeviceToken defaults device_type to web
		body, _ := json.Marshal(SaveDeviceTokenRequest{Token: "fcm-token-1"})
		w = httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/notifications/device-token", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK || repo.savedDeviceType != "web" {
			t.Fatalf("SaveDeviceToken expected 200 and web default, got %d (%s)", w.Code, repo.savedDeviceType)
		}
	})

	t.Run("error paths", func(t *testing.T) {
		r := makeRouter(&mockNotificationRepo{err: errors.New("repo fail")})

		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/notifications/", nil))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("List expected 400, got %d", w.Code)
		}

		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/notifications/unread-count", nil))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("UnreadCount expected 400, got %d", w.Code)
		}

		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/notifications/n1/read", nil))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("MarkRead expected 400, got %d", w.Code)
		}

		// Invalid JSON body
		w = httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/notifications/device-token", bytes.NewBufferString(`{}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("SaveDeviceToken invalid expected 400, got %d", w.Code)
		}

		// Repo error on SaveDeviceToken returns 500
		body, _ := json.Marshal(SaveDeviceTokenRequest{Token: "tok", DeviceType: "ios"})
		w = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPost, "/notifications/device-token", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("SaveDeviceToken error expected 500, got %d", w.Code)
		}
	})
}

func TestNotificationRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := &notificationRepository{db: db}
	now := time.Now()

	t.Run("GetByUser", func(t *testing.T) {
		state.Reset()
		state.SetResult(
			[]string{"id", "user_id", "type", "title", "message", "reference_id", "is_read", "created_at"},
			[][]driver.Value{{"n1", "u1", "deposit", "Title", "Msg", "r1", false, now}},
		)
		items, err := repo.GetByUser("u1")
		if err != nil || len(items) != 1 || items[0].Id != "n1" {
			t.Fatalf("unexpected GetByUser: %+v, err=%v", items, err)
		}
	})

	t.Run("GetUnreadCount", func(t *testing.T) {
		state.Reset()
		state.SetResult([]string{"count"}, [][]driver.Value{{int64(4)}})
		cnt, err := repo.GetUnreadCount("u1")
		if err != nil || cnt != 4 {
			t.Fatalf("unexpected GetUnreadCount: %d, err=%v", cnt, err)
		}
	})

	t.Run("MarkRead", func(t *testing.T) {
		state.Reset()
		if err := repo.MarkRead("n1", "u1"); err != nil {
			t.Fatalf("unexpected MarkRead error: %v", err)
		}
	})

	t.Run("GetFinanceUserIds", func(t *testing.T) {
		state.Reset()
		state.SetResult([]string{"user_id"}, [][]driver.Value{{"f1"}, {"f2"}})
		ids, err := repo.GetFinanceUserIds()
		if err != nil || len(ids) != 2 {
			t.Fatalf("unexpected GetFinanceUserIds: %+v, err=%v", ids, err)
		}
	})

	t.Run("GetHousekeepingUserIds with fallback", func(t *testing.T) {
		state.Reset()
		state.QueueResult([]string{"user_id"}, nil)
		state.QueueResult([]string{"user_id"}, [][]driver.Value{{"adm-1"}})
		ids, err := repo.GetHousekeepingUserIds()
		if err != nil || len(ids) != 1 || ids[0] != "adm-1" {
			t.Fatalf("unexpected GetHousekeepingUserIds fallback: %+v, err=%v", ids, err)
		}
	})

	t.Run("GetReceptionAndAdminUserIds", func(t *testing.T) {
		state.Reset()
		state.SetResult([]string{"user_id"}, [][]driver.Value{{"rec-1"}})
		ids, err := repo.GetReceptionAndAdminUserIds()
		if err != nil || len(ids) != 1 {
			t.Fatalf("unexpected GetReceptionAndAdminUserIds: %+v, err=%v", ids, err)
		}
	})

	t.Run("CreateMany empty and non-empty", func(t *testing.T) {
		state.Reset()
		if err := repo.CreateMany(nil); err != nil {
			t.Fatalf("unexpected empty CreateMany error: %v", err)
		}
		if err := repo.CreateMany([]Notification{{Id: "n1", UserId: "u1"}}); err != nil {
			t.Fatalf("unexpected CreateMany error: %v", err)
		}
	})

	t.Run("SaveDeviceToken empty, create, and update", func(t *testing.T) {
		state.Reset()
		if err := repo.SaveDeviceToken("u1", "", "web"); err != nil {
			t.Fatalf("expected nil for empty token: %v", err)
		}
		// Existing token -> update
		state.QueueResult([]string{"id", "user_id", "token", "device_type"}, [][]driver.Value{{"t1", "u1", "tok1", "web"}})
		if err := repo.SaveDeviceToken("u2", "tok1", "android"); err != nil {
			t.Fatalf("expected update success: %v", err)
		}
		// Missing token -> insert
		state.Reset()
		if err := repo.SaveDeviceToken("u2", "tok2", "ios"); err != nil {
			t.Fatalf("expected insert success: %v", err)
		}
	})

	t.Run("GetDeviceTokensByUserIds", func(t *testing.T) {
		state.Reset()
		res, err := repo.GetDeviceTokensByUserIds(nil)
		if err != nil || res != nil {
			t.Fatalf("expected nil for empty userIds: %v, %v", res, err)
		}
		state.SetResult(
			[]string{"id", "user_id", "token", "device_type"},
			[][]driver.Value{{"t1", "u1", "tok-a", "web"}, {"t2", "u1", "", "web"}},
		)
		res, err = repo.GetDeviceTokensByUserIds([]string{"u1"})
		if err != nil || len(res) != 1 || res[0] != "tok-a" {
			t.Fatalf("unexpected tokens: %+v, err=%v", res, err)
		}
	})
}
