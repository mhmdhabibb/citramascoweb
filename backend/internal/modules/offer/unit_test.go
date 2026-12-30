package offer

import (
	"bytes"
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// mockOfferRepo implements OfferRepositoryInterface for service and handler unit tests.
type mockOfferRepo struct {
	getAllFn           func() ([]Offer, error)
	getAllsFn          func() ([]Offer, error)
	getByIdFn          func(id string) (*Offer, error)
	createFn           func(o *Offer) error
	updateFn           func(id string, o *Offer) error
	deleteFn           func(id string) error
	getOfferUsagesFn   func(offerId, reservationId, guestId string) ([]OfferUsage, error)
	getOfferUsageByIdFn func(id string) (*OfferUsage, error)
	createOfferUsageFn func(u *OfferUsage) error
}

func (m *mockOfferRepo) GetAll() ([]Offer, error)            { return m.getAllFn() }
func (m *mockOfferRepo) GetAlls() ([]Offer, error)           { return m.getAllsFn() }
func (m *mockOfferRepo) GetById(id string) (*Offer, error)   { return m.getByIdFn(id) }
func (m *mockOfferRepo) Create(o *Offer) error               { return m.createFn(o) }
func (m *mockOfferRepo) Update(id string, o *Offer) error    { return m.updateFn(id, o) }
func (m *mockOfferRepo) Delete(id string) error              { return m.deleteFn(id) }
func (m *mockOfferRepo) GetOfferUsages(o, r, g string) ([]OfferUsage, error) {
	return m.getOfferUsagesFn(o, r, g)
}
func (m *mockOfferRepo) GetOfferUsageById(id string) (*OfferUsage, error) {
	return m.getOfferUsageByIdFn(id)
}
func (m *mockOfferRepo) CreateOfferUsage(u *OfferUsage) error { return m.createOfferUsageFn(u) }

func TestOfferService(t *testing.T) {
	var created *Offer
	price := 1000
	discount := 20
	status := "active"
	sub := "Promo"
	repo := &mockOfferRepo{
		getAllFn:  func() ([]Offer, error) { return []Offer{{Id: "o1", Status: OfferStatusActive}}, nil },
		getAllsFn: func() ([]Offer, error) { return []Offer{{Id: "o1"}, {Id: "o2"}}, nil },
		getByIdFn: func(id string) (*Offer, error) {
			if id == "missing" {
				return nil, errors.New("not found")
			}
			return &Offer{Id: id, Title: "Summer"}, nil
		},
		createFn:            func(o *Offer) error { created = o; return nil },
		updateFn:            func(id string, o *Offer) error { return nil },
		deleteFn:            func(id string) error { return nil },
		getOfferUsagesFn:    func(o, r, g string) ([]OfferUsage, error) { return []OfferUsage{{Id: "u1"}}, nil },
		getOfferUsageByIdFn: func(id string) (*OfferUsage, error) {
			if id == "missing" {
				return nil, errors.New("nf")
			}
			return &OfferUsage{Id: id}, nil
		},
		createOfferUsageFn: func(u *OfferUsage) error { return nil },
	}
	svc := NewOfferService(repo)

	if list, err := svc.GetAll(); err != nil || len(list) != 1 {
		t.Fatalf("GetAll: %v %v", list, err)
	}
	if list, err := svc.GetAlls(); err != nil || len(list) != 2 {
		t.Fatalf("GetAlls: %v %v", list, err)
	}
	if _, err := svc.GetById("o1"); err != nil {
		t.Fatalf("GetById: %v", err)
	}
	if _, err := svc.GetById("missing"); err == nil {
		t.Fatal("expected not found")
	}
	if err := svc.Create(&dto.CreateOfferRequest{}); err == nil {
		t.Fatal("expected title required")
	}
	if err := svc.Create(&dto.CreateOfferRequest{Title: "X", ValidStart: "bad"}); err == nil {
		t.Fatal("expected invalid valid_start")
	}
	if err := svc.Create(&dto.CreateOfferRequest{Title: "X", ValidStart: "2026-01-01", ValidEnd: "bad"}); err == nil {
		t.Fatal("expected invalid valid_end")
	}
	if err := svc.Create(&dto.CreateOfferRequest{
		Title:      "Summer",
		SubTitle:   &sub,
		Price:      &price,
		Discount:   &discount,
		Status:     &status,
		ValidStart: "2026-01-01",
		ValidEnd:   "2026-02-01",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Discounted == nil || *created.Discounted != 800 || created.Status != OfferStatusActive {
		t.Fatalf("unexpected created offer: %+v", created)
	}
	if err := svc.Update("missing", &dto.UpdateOfferRequest{}); err == nil {
		t.Fatal("expected not found")
	}
	if err := svc.Update("o1", &dto.UpdateOfferRequest{
		Title:      "Updated",
		Price:      &price,
		Discount:   &discount,
		Status:     &status,
		ValidStart: "2026-01-01",
		ValidEnd:   "2026-02-01",
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := svc.Delete("missing"); err == nil {
		t.Fatal("expected not found")
	}
	if err := svc.Delete("o1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if list, err := svc.GetOfferUsages("o1", "", ""); err != nil || len(list) != 1 {
		t.Fatalf("GetOfferUsages: %v %v", list, err)
	}
	if _, err := svc.GetOfferUsageById("u1"); err != nil {
		t.Fatalf("GetOfferUsageById: %v", err)
	}
	if _, err := svc.GetOfferUsageById("missing"); err == nil {
		t.Fatal("expected not found")
	}
	if _, err := svc.CreateOfferUsage(&dto.CreateOfferUsageRequest{}); err == nil {
		t.Fatal("expected required error")
	}
	if u, err := svc.CreateOfferUsage(&dto.CreateOfferUsageRequest{OfferId: "o1", ReservationId: "r1", DiscountApplied: 100}); err != nil || u.OfferId != "o1" {
		t.Fatalf("CreateOfferUsage: %v %v", u, err)
	}
}

func TestOfferHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer storage.Close()

	repo := &mockOfferRepo{
		getAllFn:  func() ([]Offer, error) { return []Offer{{Id: "o1"}}, nil },
		getAllsFn: func() ([]Offer, error) { return []Offer{{Id: "o1"}}, nil },
		getByIdFn: func(id string) (*Offer, error) {
			if id == "missing" {
				return nil, errors.New("nf")
			}
			return &Offer{Id: id}, nil
		},
		createFn:            func(o *Offer) error { return nil },
		updateFn:            func(id string, o *Offer) error { return nil },
		deleteFn:            func(id string) error { return nil },
		getOfferUsagesFn:    func(o, r, g string) ([]OfferUsage, error) { return []OfferUsage{}, nil },
		getOfferUsageByIdFn: func(id string) (*OfferUsage, error) {
			if id == "missing" {
				return nil, errors.New("nf")
			}
			return &OfferUsage{Id: id}, nil
		},
		createOfferUsageFn: func(u *OfferUsage) error { return nil },
	}
	h := NewOfferHandler(NewOfferService(repo))
	h.supabaseURL = storage.URL
	h.anonKey = "test-key"

	r := gin.New()
	r.GET("/offers", h.GetAll)
	r.GET("/offers/all", h.GetAlls)
	r.GET("/offers/:id", h.GetById)
	r.POST("/offers", h.Create)
	r.PUT("/offers/:id", h.Update)
	r.DELETE("/offers/:id", h.Delete)
	r.GET("/offer-usages", h.GetOfferUsages)
	r.GET("/offer-usages/:id", h.GetOfferUsageById)
	r.POST("/offer-usages", h.CreateOfferUsage)

	// Simple requests
	cases := []struct {
		method, path, body, ctype string
		want                      int
	}{
		{http.MethodGet, "/offers", "", "", http.StatusOK},
		{http.MethodGet, "/offers/all", "", "", http.StatusOK},
		{http.MethodGet, "/offers/o1", "", "", http.StatusOK},
		{http.MethodGet, "/offers/missing", "", "", http.StatusInternalServerError},
		{http.MethodPost, "/offers", `{"title":"Deal","valid_start":"2026-01-01","valid_end":"2026-02-01"}`, "application/json", http.StatusCreated},
		{http.MethodPut, "/offers/o1", `{"title":"Deal2","valid_start":"2026-01-01","valid_end":"2026-02-01"}`, "application/json", http.StatusOK},
		{http.MethodDelete, "/offers/o1", "", "", http.StatusOK},
		{http.MethodDelete, "/offers/missing", "", "", http.StatusInternalServerError},
		{http.MethodGet, "/offer-usages?offer_id=o1", "", "", http.StatusOK},
		{http.MethodGet, "/offer-usages/u1", "", "", http.StatusOK},
		{http.MethodGet, "/offer-usages/missing", "", "", http.StatusNotFound},
		{http.MethodPost, "/offer-usages", `{"offer_id":"o1","reservation_id":"r1","discount_applied":50}`, "application/json", http.StatusCreated},
		{http.MethodPost, "/offer-usages", `{`, "application/json", http.StatusBadRequest},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
		if tc.ctype != "" {
			req.Header.Set("Content-Type", tc.ctype)
		}
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s %s: got %d, want %d (%s)", tc.method, tc.path, w.Code, tc.want, w.Body.String())
		}
	}

	// Multipart create with image upload (covers uploadToSupabase)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("title", "Upload Deal")
	_ = mw.WriteField("valid_start", "2026-01-01")
	_ = mw.WriteField("valid_end", "2026-02-01")
	fw, _ := mw.CreateFormFile("image", "photo.jpg")
	_, _ = fw.Write([]byte("fake-image"))
	_ = mw.Close()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/offers", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("multipart create expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestOfferRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatal(err)
	}
	repo := NewOfferRepository(db)

	state.QueueResult([]string{"id", "title", "status"}, [][]driver.Value{{"o1", "Deal", "active"}})
	if list, err := repo.GetAll(); err != nil || len(list) != 1 {
		t.Fatalf("GetAll: %v %v", list, err)
	}
	state.QueueResult([]string{"id", "title", "status"}, [][]driver.Value{{"o1", "Deal", "draft"}})
	if list, err := repo.GetAlls(); err != nil || len(list) != 1 {
		t.Fatalf("GetAlls: %v %v", list, err)
	}
	state.QueueResult([]string{"id", "title"}, [][]driver.Value{{"o1", "Deal"}})
	if o, err := repo.GetById("o1"); err != nil || o.Id != "o1" {
		t.Fatalf("GetById: %v %v", o, err)
	}
	if err := repo.Create(&Offer{Id: "o1", Title: "Deal"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := repo.Update("o1", &Offer{Title: "Deal2"}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := repo.Delete("o1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	state.QueueResult([]string{"id", "offer_id", "reservation_id"}, [][]driver.Value{{"u1", "o1", "r1"}})
	if list, err := repo.GetOfferUsages("o1", "r1", "g1"); err != nil || len(list) != 1 {
		t.Fatalf("GetOfferUsages: %v %v", list, err)
	}
	state.QueueResult([]string{"id", "offer_id"}, [][]driver.Value{{"u1", "o1"}})
	if u, err := repo.GetOfferUsageById("u1"); err != nil || u.Id != "u1" {
		t.Fatalf("GetOfferUsageById: %v %v", u, err)
	}
	if err := repo.CreateOfferUsage(&OfferUsage{Id: "u1", OfferId: "o1", ReservationId: "r1"}); err != nil {
		t.Fatalf("CreateOfferUsage: %v", err)
	}

	state.SetError(errors.New("db error"))
	if _, err := repo.GetAll(); err == nil {
		t.Fatal("expected db error")
	}
	if _, err := repo.GetOfferUsageById("u1"); err == nil {
		t.Fatal("expected db error")
	}
}

func TestOfferTimeWindowAndUnlimitedQuota(t *testing.T) {
	var saved *Offer
	repo := &mockOfferRepo{
		createFn: func(o *Offer) error {
			saved = o
			return nil
		},
		getByIdFn: func(id string) (*Offer, error) {
			if saved == nil || saved.Id != id {
				return nil, errors.New("not found")
			}
			return saved, nil
		},
		updateFn: func(id string, o *Offer) error {
			saved = o
			return nil
		},
	}
	svc := NewOfferService(repo)

	// 1. Optional/omitted quota -> unlimited (MaxQuota == nil) with valid start/end times
	if err := svc.Create(&dto.CreateOfferRequest{
		Title:      "Flash Sale",
		Code:       "FLASH10",
		ValidStart: "2026-12-23",
		ValidEnd:   "2026-12-23",
		StartTime:  "09:00",
		EndTime:    "17:30",
	}); err != nil {
		t.Fatalf("Create with start/end time & unlimited quota failed: %v", err)
	}
	if saved == nil || saved.StartTime != "09:00" || saved.EndTime != "17:30" || saved.MaxQuota != nil {
		t.Fatalf("unexpected saved offer: %+v", saved)
	}

	// 2. Zero quota treated as unlimited (nil)
	zero := 0
	if err := svc.Update(saved.Id, &dto.UpdateOfferRequest{
		Title:      "Flash Sale",
		Code:       "FLASH10",
		ValidStart: "2026-12-23",
		ValidEnd:   "2026-12-23",
		StartTime:  "10:00:00",
		EndTime:    "18:00:00",
		MaxQuota:   &zero,
	}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if saved.StartTime != "10:00" || saved.EndTime != "18:00" || saved.MaxQuota != nil {
		t.Fatalf("expected normalized HH:MM and nil quota, got %+v", saved)
	}

	// 3. Invalid time formats rejected
	if err := svc.Create(&dto.CreateOfferRequest{Title: "Bad", StartTime: "25:99"}); err == nil {
		t.Fatal("expected invalid start_time error")
	}
	if err := svc.Create(&dto.CreateOfferRequest{Title: "Bad", EndTime: "not-a-time"}); err == nil {
		t.Fatal("expected invalid end_time error")
	}

	// 4. Same-day end_time <= start_time rejected
	if err := svc.Create(&dto.CreateOfferRequest{
		Title:      "Bad Window",
		ValidStart: "2026-12-23",
		ValidEnd:   "2026-12-23",
		StartTime:  "18:00",
		EndTime:    "10:00",
	}); err == nil {
		t.Fatal("expected end_time before start_time error")
	}

	// 5. valid_end before valid_start rejected
	if err := svc.Create(&dto.CreateOfferRequest{
		Title:      "Bad Dates",
		ValidStart: "2026-12-25",
		ValidEnd:   "2026-12-20",
	}); err == nil {
		t.Fatal("expected valid_end before valid_start error")
	}

	// 6. Negative quota rejected
	neg := -5
	if err := svc.Create(&dto.CreateOfferRequest{Title: "Neg Quota", MaxQuota: &neg}); err == nil {
		t.Fatal("expected negative quota error")
	}

	// 7. HTML datetime-local and naive ISO datetime formats accepted & extract HH:MM
	for _, tc := range []struct {
		start, end, wantStartTime, wantEndTime string
	}{
		{"2026-12-30T09:30", "2026-12-30T18:45", "09:30", "18:45"},
		{"2026-12-30T08:00:00", "2026-12-31T12:00:00", "08:00", "12:00"},
		{"2026-12-30 10:15", "2026-12-31 14:30", "10:15", "14:30"},
		{"30-12-2026 07:00", "31-12-2026 23:59", "07:00", "23:59"},
	} {
		if err := svc.Create(&dto.CreateOfferRequest{
			Title:      "DateTime Deal",
			ValidStart: tc.start,
			ValidEnd:   tc.end,
		}); err != nil {
			t.Fatalf("Create failed for %q..%q: %v", tc.start, tc.end, err)
		}
		if saved.StartTime != tc.wantStartTime || saved.EndTime != tc.wantEndTime {
			t.Fatalf("for %q..%q expected times %s..%s, got %s..%s",
				tc.start, tc.end, tc.wantStartTime, tc.wantEndTime, saved.StartTime, saved.EndTime)
		}
	}
}

func TestOfferRepositoryPopulatesUsedFromReservations(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB: %v", err)
	}
	repo := NewOfferRepository(db)

	state.QueueResult([]string{"id", "title", "code"}, [][]driver.Value{
		{"o1", "Christmas", "CHRISTMAS2026"},
		{"o2", "Summer", "SUMMER2026"},
	})
	state.QueueResult([]string{"code", "count"}, [][]driver.Value{
		{"christmas2026", int64(3)},
	})

	list, err := repo.GetAlls()
	if err != nil {
		t.Fatalf("GetAlls failed: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 offers, got %d", len(list))
	}
	if list[0].Used != 3 {
		t.Fatalf("expected CHRISTMAS2026 used=3, got %d", list[0].Used)
	}
	if list[1].Used != 0 {
		t.Fatalf("expected SUMMER2026 used=0, got %d", list[1].Used)
	}

	state.QueueResult([]string{"id", "title", "code"}, [][]driver.Value{{"o1", "Christmas", "CHRISTMAS2026"}})
	state.QueueResult([]string{"code", "count"}, [][]driver.Value{{"christmas2026", int64(4)}})
	one, err := repo.GetById("o1")
	if err != nil {
		t.Fatalf("GetById failed: %v", err)
	}
	if one.Used != 4 {
		t.Fatalf("expected GetById used=4, got %d", one.Used)
	}
}
