package review

import (
	"bytes"
	"citramascoweb-backend/internal/modules/rooms/room"
	"citramascoweb-backend/internal/modules/rooms/reservation"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type mockReviewRepo struct {
	reservations map[string]*reservation.Reservation
	reviews      map[string]*RoomReview
}

func newMockReviewRepo() *mockReviewRepo {
	return &mockReviewRepo{
		reservations: make(map[string]*reservation.Reservation),
		reviews:      make(map[string]*RoomReview),
	}
}

func (m *mockReviewRepo) FindReservation(idOrCode string) (*reservation.Reservation, error) {
	for _, r := range m.reservations {
		if r.Id == idOrCode || r.BookingCode == idOrCode || r.Code == idOrCode {
			return r, nil
		}
	}
	return nil, errors.New("reservation not found")
}

func (m *mockReviewRepo) ExistsByReservationAndRoom(reservationId, roomId string) (bool, error) {
	for _, rev := range m.reviews {
		if rev.ReservationId == reservationId && rev.RoomId == roomId {
			return true, nil
		}
	}
	return false, nil
}

func (m *mockReviewRepo) Create(rev *RoomReview) error {
	cp := *rev
	m.reviews[rev.Id] = &cp
	return nil
}

func (m *mockReviewRepo) FindById(id string) (*RoomReview, error) {
	rev, ok := m.reviews[id]
	if !ok {
		return nil, errors.New("review not found")
	}
	cp := *rev
	return &cp, nil
}

func (m *mockReviewRepo) FindByReservation(reservationId string) ([]RoomReview, error) {
	var out []RoomReview
	for _, rev := range m.reviews {
		if rev.ReservationId == reservationId {
			out = append(out, *rev)
		}
	}
	return out, nil
}

func (m *mockReviewRepo) FindAll(filter ReviewFilter) ([]RoomReview, int64, error) {
	var out []RoomReview
	for _, rev := range m.reviews {
		if filter.Status != "" && string(rev.Status) != filter.Status {
			continue
		}
		if filter.CategoryId != "" && rev.CategoryId != filter.CategoryId {
			continue
		}
		if filter.RoomId != "" && rev.RoomId != filter.RoomId {
			continue
		}
		if filter.Rating >= 1 && filter.Rating <= 5 && rev.Rating != filter.Rating {
			continue
		}
		out = append(out, *rev)
	}
	return out, int64(len(out)), nil
}

func (m *mockReviewRepo) GetSummary(categoryId, roomId string) (*RatingSummary, error) {
	breakdown := map[int]int64{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	var total, weighted int64
	for _, rev := range m.reviews {
		if rev.Status != ReviewStatusPublished {
			continue
		}
		if categoryId != "" && rev.CategoryId != categoryId {
			continue
		}
		if roomId != "" && rev.RoomId != roomId {
			continue
		}
		breakdown[rev.Rating]++
		total++
		weighted += int64(rev.Rating)
	}
	avg := 0.0
	if total > 0 {
		avg = float64(weighted) / float64(total)
	}
	return &RatingSummary{
		CategoryId:    categoryId,
		RoomId:        roomId,
		AverageRating: avg,
		TotalReviews:  total,
		Breakdown:     breakdown,
	}, nil
}

func (m *mockReviewRepo) UpdateStatus(id string, status ReviewStatus) error {
	rev, ok := m.reviews[id]
	if !ok {
		return errors.New("review not found")
	}
	rev.Status = status
	return nil
}

func (m *mockReviewRepo) Delete(id string) error {
	if _, ok := m.reviews[id]; !ok {
		return errors.New("review not found")
	}
	delete(m.reviews, id)
	return nil
}

func TestReviewServiceAndHandlers(t *testing.T) {
	repo := newMockReviewRepo()
	unitId := "unit-305"
	guestId := "guest-1"
	repo.reservations["res-checkedout"] = &reservation.Reservation{
		Id:          "res-checkedout",
		BookingCode: "CML-2026-7104",
		GuestId:     &guestId,
		FullName:    "Nadiya Pratama",
		RoomId:      "room-sup-cv",
		Room:        rooms.Room{Id: "room-sup-cv", CategoryId: "cat-superior", Image: "room_123.webp"},
		RoomUnitId:  &unitId,
		Status:      reservation.ReservationStatusCheckedOut,
	}
	repo.reservations["res-upcoming"] = &reservation.Reservation{
		Id:          "res-upcoming",
		BookingCode: "CML-2026-8412",
		FullName:    "Nadiya Pratama",
		RoomId:      "room-sup-cv",
		Room:        rooms.Room{Id: "room-sup-cv", CategoryId: "cat-superior"},
		Status:      reservation.ReservationStatusConfirmed,
	}

	svc := NewReviewService(repo)
	h := NewReviewHandler(svc)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/reviews", h.ListPublic)
	r.GET("/reviews/summary", h.GetSummary)
	r.GET("/reviews/categories/:categoryId", h.ListByCategory)
	r.GET("/reviews/rooms/:roomId", h.ListByRoom)
	r.GET("/reviews/reservation/:reservationId", h.GetByReservation)
	r.POST("/reviews", h.Create)
	r.GET("/reviews/admin", h.ListAdmin)
	r.GET("/reviews/:id", h.GetById)
	r.PATCH("/reviews/:id/status", h.UpdateStatus)
	r.DELETE("/reviews/:id", h.Delete)

	// Reject non-checked-out reservation
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/reviews", bytes.NewBufferString(`{"reservation_id":"CML-2026-8412","rating":5,"comment":"Great stay"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for upcoming reservation, got %d: %s", w.Code, w.Body.String())
	}

	// Accept checked-out reservation using booking code and auto-publish
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/reviews", bytes.NewBufferString(`{"reservation_id":"CML-2026-7104","rating":5,"headline":"Quiet room, spotless linens","comment":"Friendly check-in and great view."}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", w.Code, w.Body.String())
	}
	var createResp struct {
		Success bool       `json:"success"`
		Data    RoomReview `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &createResp); err != nil {
		t.Fatalf("unmarshal createResp: %v", err)
	}
	if createResp.Data.Status != ReviewStatusPublished || !createResp.Data.IsVerified {
		t.Errorf("expected auto-published verified review, got status=%q verified=%v", createResp.Data.Status, createResp.Data.IsVerified)
	}
	if createResp.Data.CategoryId != "cat-superior" || createResp.Data.RoomId != "room-sup-cv" {
		t.Errorf("expected room/category derived from reservation, got room=%q cat=%q", createResp.Data.RoomId, createResp.Data.CategoryId)
	}
	if createResp.Data.GuestName != "Nadiya Pratama" || createResp.Data.BookingCode != "CML-2026-7104" {
		t.Errorf("unexpected guest/booking metadata: %+v", createResp.Data)
	}
	reviewId := createResp.Data.Id

	// Reject duplicate review for same reservation + room
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/reviews", bytes.NewBufferString(`{"reservation_id":"res-checkedout","rating":4,"comment":"Second try"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for duplicate review, got %d: %s", w.Code, w.Body.String())
	}

	// Category endpoint returns summary + review
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/reviews/categories/cat-superior", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"average_rating":5`) || !strings.Contains(w.Body.String(), `"total_reviews":1`) {
		t.Fatalf("unexpected category reviews response (%d): %s", w.Code, w.Body.String())
	}

	// Reservation lookup by booking code
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/reviews/reservation/CML-2026-7104", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), reviewId) {
		t.Fatalf("expected review for booking code, got (%d): %s", w.Code, w.Body.String())
	}

	// Hide review -> excluded from public list & summary
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/reviews/"+reviewId+"/status", bytes.NewBufferString(`{"status":"hidden"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 updating status, got %d: %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/reviews/summary?category_id=cat-superior", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"total_reviews":0`) {
		t.Fatalf("expected hidden review excluded from summary, got (%d): %s", w.Code, w.Body.String())
	}

	// Invalid status rejected
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/reviews/"+reviewId+"/status", bytes.NewBufferString(`{"status":"bogus"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status, got %d", w.Code)
	}

	// Delete review
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/reviews/"+reviewId, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete, got %d: %s", w.Code, w.Body.String())
	}
}

func TestReviewRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewReviewRepository(db)

	state.QueueResult([]string{"count"}, [][]driver.Value{{int64(1)}})
	exists, err := repo.ExistsByReservationAndRoom("res-1", "room-1")
	if err != nil || !exists {
		t.Fatalf("ExistsByReservationAndRoom got (%v, %v)", exists, err)
	}

	state.QueueResult([]string{"rating", "count"}, [][]driver.Value{{int64(5), int64(2)}, {int64(4), int64(1)}})
	summary, err := repo.GetSummary("cat-1", "")
	if err != nil {
		t.Fatalf("GetSummary failed: %v", err)
	}
	if summary.TotalReviews != 3 || summary.AverageRating != 4.7 || summary.Breakdown[5] != 2 || summary.Breakdown[4] != 1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}

	state.SetRowsAffected(1)
	if err := repo.UpdateStatus("rev-1", ReviewStatusHidden); err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}
	if err := repo.Delete("rev-1"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
}
