package member

import (
	"bytes"
	"citramascoweb-backend/internal/modules/crm/guest"
	"citramascoweb-backend/internal/modules/rooms/room"
	"citramascoweb-backend/internal/modules/rooms/reservation"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type mockMemberRepo struct {
	members map[string]*Member
	guests  map[string]*guest.Guest
	stays   []reservation.Reservation
}

func newMockMemberRepo() *mockMemberRepo {
	return &mockMemberRepo{
		members: make(map[string]*Member),
		guests:  make(map[string]*guest.Guest),
	}
}

func (m *mockMemberRepo) FindByEmail(email string) (*Member, error) {
	key := strings.ToLower(strings.TrimSpace(email))
	for _, mem := range m.members {
		if strings.ToLower(mem.Email) == key {
			cp := *mem
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *mockMemberRepo) FindById(id string) (*Member, error) {
	mem, ok := m.members[id]
	if !ok {
		return nil, errors.New("member not found")
	}
	cp := *mem
	return &cp, nil
}

func (m *mockMemberRepo) FindAll() ([]Member, error) {
	out := make([]Member, 0, len(m.members))
	for _, mem := range m.members {
		out = append(out, *mem)
	}
	return out, nil
}

func (m *mockMemberRepo) FindGuestByEmail(email string) (*guest.Guest, error) {
	key := strings.ToLower(strings.TrimSpace(email))
	for _, g := range m.guests {
		if strings.ToLower(g.Email) == key {
			cp := *g
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *mockMemberRepo) CreateGuest(g *guest.Guest) error {
	cp := *g
	m.guests[g.Id] = &cp
	return nil
}

func (m *mockMemberRepo) Create(mem *Member) error {
	cp := *mem
	m.members[mem.Id] = &cp
	return nil
}

func (m *mockMemberRepo) UpdateProfile(id, fullName, phone string) error {
	mem, ok := m.members[id]
	if !ok {
		return errors.New("member not found")
	}
	if fullName != "" {
		mem.FullName = fullName
	}
	if phone != "" {
		mem.Phone = phone
	}
	return nil
}

func (m *mockMemberRepo) UpdateLastLogin(id string, at time.Time) error {
	if mem, ok := m.members[id]; ok {
		mem.LastLoginAt = &at
	}
	return nil
}

func (m *mockMemberRepo) FindStays(memberId string, guestId *string, email string) ([]reservation.Reservation, error) {
	var out []reservation.Reservation
	for _, s := range m.stays {
		if (s.MemberId != nil && *s.MemberId == memberId) ||
			(guestId != nil && s.GuestId != nil && *guestId == *s.GuestId) ||
			strings.EqualFold(s.Email, email) {
			out = append(out, s)
		}
	}
	return out, nil
}

func TestMemberRegisterLoginProfileAndStays(t *testing.T) {
	SetJWTSecret([]byte("test-member-secret-123"))
	defer SetJWTSecret(nil)

	repo := newMockMemberRepo()
	existingGuestId := "guest-existing-1"
	repo.guests[existingGuestId] = &guest.Guest{
		Id:        existingGuestId,
		FirstName: "Nadiya",
		LastName:  "Pratama",
		Email:     "nadiya@example.com",
	}
	repo.stays = []reservation.Reservation{
		{
			Id:          "res-1",
			BookingCode: "CML-2026-7104",
			GuestId:     &existingGuestId,
			Email:       "nadiya@example.com",
			Room:        rooms.Room{Id: "room-1", Name: "Superior", Image: "room_123.webp"},
			Status:      reservation.ReservationStatusCheckedOut,
		},
	}

	svc := NewMemberService(repo)
	h := NewMemberHandler(svc)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	members := r.Group("/api/members")
	members.POST("/register", h.Register)
	members.POST("/login", h.Login)
	authed := members.Group("", MemberAuthMiddleware())
	authed.GET("/me", h.Me)
	authed.PATCH("/me", h.UpdateMe)
	authed.GET("/me/stays", h.MyStays)

	// Register links existing guest by email and returns token without password hash
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/members/register", bytes.NewBufferString(`{"full_name":"Nadiya Pratama","email":"Nadiya@Example.com","phone":"08123456789","password":"secretpassword"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("Register got %d: %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "password") {
		t.Fatalf("response must never leak password hash: %s", w.Body.String())
	}
	var regResp struct {
		Success bool               `json:"success"`
		Data    MemberAuthResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &regResp); err != nil {
		t.Fatalf("unmarshal register response: %v", err)
	}
	if regResp.Data.Token == "" || regResp.Data.Member == nil {
		t.Fatalf("expected token and member in register response: %+v", regResp)
	}
	if regResp.Data.Member.Email != "nadiya@example.com" || regResp.Data.Member.GuestId == nil || *regResp.Data.Member.GuestId != existingGuestId {
		t.Errorf("expected normalized email & linked guest_id %q, got %+v", existingGuestId, regResp.Data.Member)
	}
	if !strings.HasPrefix(regResp.Data.Member.MemberCode, "CML-") {
		t.Errorf("expected member code prefix CML-, got %q", regResp.Data.Member.MemberCode)
	}

	// Duplicate email rejected with 409
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/members/register", bytes.NewBufferString(`{"full_name":"Dup","email":"nadiya@example.com","password":"secretpassword"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate email, got %d", w.Code)
	}

	// Wrong password rejected with 401
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/members/login", bytes.NewBufferString(`{"email":"nadiya@example.com","password":"wrongpassword"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", w.Code)
	}

	// Valid login succeeds
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/members/login", bytes.NewBufferString(`{"email":"nadiya@example.com","password":"secretpassword"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("Login got %d: %s", w.Code, w.Body.String())
	}
	var loginResp struct {
		Data MemberAuthResponse `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("unmarshal login response: %v", err)
	}
	token := loginResp.Data.Token

	// Unauthorized without token
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/members/me", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", w.Code)
	}

	// Authenticated profile fetch & update
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/api/members/me", bytes.NewBufferString(`{"full_name":"Nadiya P.","phone":"089999999"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Nadiya P.") {
		t.Fatalf("UpdateMe got (%d): %s", w.Code, w.Body.String())
	}

	// Authenticated stays list resolves room image URL
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/members/me/stays", nil)
	req.Host = "api-cm.lnginternasional.com"
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "https://api-cm.lnginternasional.com/uploads/rooms/room_123.webp") {
		t.Fatalf("MyStays got (%d): %s", w.Code, w.Body.String())
	}

	// Register new email without existing guest creates a fresh guest record
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/members/register", bytes.NewBufferString(`{"full_name":"Budi Santoso","email":"budi@example.com","password":"secretpassword"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("Register new guest got %d: %s", w.Code, w.Body.String())
	}
	if len(repo.guests) != 2 {
		t.Errorf("expected new guest record created, got %d guests", len(repo.guests))
	}

	// Inactive member cannot log in
	for _, mem := range repo.members {
		if mem.Email == "budi@example.com" {
			mem.Status = MemberStatusInactive
		}
	}
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/members/login", bytes.NewBufferString(`{"email":"budi@example.com","password":"secretpassword"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for inactive member, got %d", w.Code)
	}
}
