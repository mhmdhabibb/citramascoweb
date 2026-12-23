package pricing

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

type mockPricingRepo struct {
	seasons    map[string]*CalendarSeason
	rates      []DailyRoomRate
	snapshots  []DailyMarketSnapshot
	compRates  []CompetitorRate
	events     map[string]*MarketEvent
	kpis       []MonthlyKPISummary
	err        error
}

func newMockPricingRepo() *mockPricingRepo {
	return &mockPricingRepo{
		seasons: make(map[string]*CalendarSeason),
		events:  make(map[string]*MarketEvent),
	}
}

func (m *mockPricingRepo) FindSeasons() ([]CalendarSeason, error) {
	if m.err != nil {
		return nil, m.err
	}
	out := make([]CalendarSeason, 0, len(m.seasons))
	for _, s := range m.seasons {
		out = append(out, *s)
	}
	return out, nil
}
func (m *mockPricingRepo) FindSeasonById(id string) (*CalendarSeason, error) {
	if m.err != nil {
		return nil, m.err
	}
	s, ok := m.seasons[id]
	if !ok {
		return nil, errors.New("season not found")
	}
	cp := *s
	return &cp, nil
}
func (m *mockPricingRepo) CreateSeason(s *CalendarSeason) error {
	if m.err != nil {
		return m.err
	}
	m.seasons[s.Id] = s
	return nil
}
func (m *mockPricingRepo) UpdateSeason(s *CalendarSeason) error {
	if m.err != nil {
		return m.err
	}
	m.seasons[s.Id] = s
	return nil
}
func (m *mockPricingRepo) DeleteSeason(id string) error {
	if m.err != nil {
		return m.err
	}
	delete(m.seasons, id)
	return nil
}
func (m *mockPricingRepo) FindRatesByRange(roomTypeId string, startDate, endDate time.Time) ([]DailyRoomRate, error) {
	return m.rates, m.err
}
func (m *mockPricingRepo) SaveDailyRate(rate *DailyRoomRate) error {
	if m.err != nil {
		return m.err
	}
	m.rates = append(m.rates, *rate)
	return nil
}
func (m *mockPricingRepo) FindSnapshots(startDate, endDate time.Time) ([]DailyMarketSnapshot, error) {
	return m.snapshots, m.err
}
func (m *mockPricingRepo) SaveSnapshot(snap *DailyMarketSnapshot) error {
	return m.err
}
func (m *mockPricingRepo) FindCompetitorRates(checkInDate time.Time) ([]CompetitorRate, error) {
	return m.compRates, m.err
}
func (m *mockPricingRepo) CreateCompetitorRate(cr *CompetitorRate) error {
	return m.err
}
func (m *mockPricingRepo) FindMarketEvents(startDate, endDate time.Time) ([]MarketEvent, error) {
	if m.err != nil {
		return nil, m.err
	}
	out := make([]MarketEvent, 0, len(m.events))
	for _, e := range m.events {
		out = append(out, *e)
	}
	return out, nil
}
func (m *mockPricingRepo) CreateMarketEvent(me *MarketEvent) error {
	if m.err != nil {
		return m.err
	}
	m.events[me.Id] = me
	return nil
}
func (m *mockPricingRepo) DeleteMarketEvent(id string) error {
	if m.err != nil {
		return m.err
	}
	delete(m.events, id)
	return nil
}
func (m *mockPricingRepo) FindKPISummaries(year int) ([]MonthlyKPISummary, error) {
	return m.kpis, m.err
}
func (m *mockPricingRepo) SaveKPISummary(kpi *MonthlyKPISummary) error {
	return m.err
}

func TestPricingServiceUnit(t *testing.T) {
	repo := newMockPricingRepo()
	svc := NewPricingService(repo)
	now := time.Now()

	// Seasons
	if _, err := svc.CreateSeason(&CreateSeasonRequest{Name: ""}); err == nil {
		t.Fatal("expected error for empty season name")
	}
	season, err := svc.CreateSeason(&CreateSeasonRequest{
		Name:             "Peak",
		SeasonType:       "peak_season",
		StartDate:        now,
		EndDate:          now.AddDate(0, 0, 10),
		DemandMultiplier: 1.5,
	})
	if err != nil {
		t.Fatalf("CreateSeason failed: %v", err)
	}
	if _, err := svc.GetSeasonById(season.Id); err != nil {
		t.Fatalf("GetSeasonById failed: %v", err)
	}
	if list, err := svc.GetSeasons(); err != nil || len(list) != 1 {
		t.Fatalf("GetSeasons unexpected: %+v, err=%v", list, err)
	}
	updated, err := svc.UpdateSeason(season.Id, &UpdateSeasonRequest{
		Name:             "Peak Updated",
		SeasonType:       "high_season",
		StartDate:        now.AddDate(0, 0, 1),
		EndDate:          now.AddDate(0, 0, 12),
		DemandMultiplier: 1.4,
	})
	if err != nil || updated.Name != "Peak Updated" {
		t.Fatalf("UpdateSeason unexpected: %+v, err=%v", updated, err)
	}
	if _, err := svc.UpdateSeason("missing", &UpdateSeasonRequest{Name: "X"}); err == nil {
		t.Fatal("expected error updating missing season")
	}
	if err := svc.DeleteSeason(season.Id); err != nil {
		t.Fatalf("DeleteSeason failed: %v", err)
	}

	// Daily rates
	rate, err := svc.SetDailyRate("u-1", &SetDailyRateRequest{
		RoomTypeId: "rt-1",
		Date:       now,
		BasePrice:  500000,
		FinalPrice: 600000,
		IsLocked:   true,
	})
	if err != nil || rate.LockedByUserId == nil || *rate.LockedByUserId != "u-1" {
		t.Fatalf("SetDailyRate unexpected: %+v, err=%v", rate, err)
	}
	if rates, err := svc.GetRates("rt-1", now, now); err != nil || len(rates) != 1 {
		t.Fatalf("GetRates unexpected: %+v, err=%v", rates, err)
	}

	// Snapshots & Competitor rates
	repo.snapshots = []DailyMarketSnapshot{{Id: "s1"}}
	repo.compRates = []CompetitorRate{{Id: "c1"}}
	if snaps, err := svc.GetSnapshots(now, now); err != nil || len(snaps) != 1 {
		t.Fatalf("GetSnapshots unexpected: %+v, err=%v", snaps, err)
	}
	if crs, err := svc.GetCompetitorRates(now); err != nil || len(crs) != 1 {
		t.Fatalf("GetCompetitorRates unexpected: %+v, err=%v", crs, err)
	}

	// Market events
	ev, err := svc.CreateMarketEvent(&CreateMarketEventRequest{
		Name:      "Concert",
		EventDate: now,
	})
	if err != nil {
		t.Fatalf("CreateMarketEvent failed: %v", err)
	}
	if evs, err := svc.GetMarketEvents(now, now); err != nil || len(evs) != 1 {
		t.Fatalf("GetMarketEvents unexpected: %+v, err=%v", evs, err)
	}
	if err := svc.DeleteMarketEvent(ev.Id); err != nil {
		t.Fatalf("DeleteMarketEvent failed: %v", err)
	}

	// KPI summaries (year=0 defaults to current year)
	repo.kpis = []MonthlyKPISummary{{Id: "k1", Year: now.Year()}}
	if kpis, err := svc.GetKPISummaries(0); err != nil || len(kpis) != 1 {
		t.Fatalf("GetKPISummaries unexpected: %+v, err=%v", kpis, err)
	}
}

func TestPricingHandlersUnit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newMockPricingRepo()
	h := NewPricingHandler(NewPricingService(repo))

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", "admin-1")
		c.Next()
	})
	r.GET("/seasons", h.GetSeasons)
	r.POST("/seasons", h.CreateSeason)
	r.PUT("/seasons/:id", h.UpdateSeason)
	r.DELETE("/seasons/:id", h.DeleteSeason)
	r.GET("/daily-rates", h.GetRates)
	r.POST("/daily-rates", h.SetRate)
	r.GET("/snapshots", h.GetSnapshots)
	r.GET("/competitor-rates", h.GetCompetitorRates)
	r.GET("/events", h.GetMarketEvents)
	r.POST("/events", h.CreateMarketEvent)
	r.DELETE("/events/:id", h.DeleteMarketEvent)
	r.GET("/kpi", h.GetKPI)

	now := time.Now().UTC().Truncate(time.Second)

	// CreateSeason
	sBody, _ := json.Marshal(CreateSeasonRequest{
		Name:             "Holiday",
		SeasonType:       "peak_season",
		StartDate:        now,
		EndDate:          now.AddDate(0, 0, 5),
		DemandMultiplier: 1.3,
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/seasons", bytes.NewReader(sBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateSeason expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var sResp struct {
		Data CalendarSeason `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &sResp)

	// GetSeasons, UpdateSeason, DeleteSeason
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/seasons", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GetSeasons expected 200, got %d", w.Code)
	}
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/seasons/"+sResp.Data.Id, bytes.NewBufferString(`{"name":"Holiday 2"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("UpdateSeason expected 200, got %d", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/seasons/"+sResp.Data.Id, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("DeleteSeason expected 200, got %d", w.Code)
	}

	// SetRate & GetRates
	rBody, _ := json.Marshal(SetDailyRateRequest{RoomTypeId: "rt-1", Date: now, BasePrice: 500000, FinalPrice: 550000, IsLocked: true})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/daily-rates", bytes.NewReader(rBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("SetRate expected 200, got %d: %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/daily-rates?room_type_id=rt-1&start_date=bad&end_date=bad", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GetRates expected 200, got %d", w.Code)
	}

	// Snapshots, CompetitorRates, Events, KPI
	for _, path := range []string{
		"/snapshots?start_date=2026-01-01&end_date=2026-01-31",
		"/competitor-rates?date=2026-01-15",
		"/events?start_date=2026-01-01&end_date=2026-12-31",
		"/kpi?year=2026",
	} {
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d", path, w.Code)
		}
	}

	// CreateMarketEvent & DeleteMarketEvent
	eBody, _ := json.Marshal(CreateMarketEventRequest{Name: "Expo", EventDate: now})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader(eBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateMarketEvent expected 201, got %d", w.Code)
	}
	var eResp struct {
		Data MarketEvent `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &eResp)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/events/"+eResp.Data.Id, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("DeleteMarketEvent expected 200, got %d", w.Code)
	}

	// Error paths
	repo.err = errors.New("repo boom")
	for _, path := range []string{"/seasons", "/daily-rates", "/snapshots", "/competitor-rates", "/events", "/kpi"} {
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("GET %s expected 500 on repo error, got %d", path, w.Code)
		}
	}
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/seasons", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("CreateSeason invalid expected 400, got %d", w.Code)
	}
}

func TestPricingRepositoryUnit(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewPricingRepository(db)
	now := time.Now()

	// Seasons
	state.SetResult([]string{"id", "name", "season_type"}, [][]driver.Value{{"s1", "Peak", "peak_season"}})
	if list, err := repo.FindSeasons(); err != nil || len(list) != 1 {
		t.Fatalf("FindSeasons unexpected: %+v, err=%v", list, err)
	}
	if s, err := repo.FindSeasonById("s1"); err != nil || s.Id != "s1" {
		t.Fatalf("FindSeasonById unexpected: %+v, err=%v", s, err)
	}
	if err := repo.CreateSeason(&CalendarSeason{Id: "s2", Name: "Low"}); err != nil {
		t.Fatalf("CreateSeason failed: %v", err)
	}
	if err := repo.UpdateSeason(&CalendarSeason{Id: "s2", Name: "Low 2"}); err != nil {
		t.Fatalf("UpdateSeason failed: %v", err)
	}
	if err := repo.DeleteSeason("s2"); err != nil {
		t.Fatalf("DeleteSeason failed: %v", err)
	}

	// Daily rates (find, update existing, insert new)
	state.SetResult([]string{"id", "room_type_id", "final_price"}, [][]driver.Value{{"r1", "rt1", float64(500000)}})
	if list, err := repo.FindRatesByRange("rt1", now, now); err != nil || len(list) != 1 {
		t.Fatalf("FindRatesByRange unexpected: %+v, err=%v", list, err)
	}
	if err := repo.SaveDailyRate(&DailyRoomRate{RoomTypeId: "rt1", Date: now, FinalPrice: 600000}); err != nil {
		t.Fatalf("SaveDailyRate update failed: %v", err)
	}
	state.Reset()
	if err := repo.SaveDailyRate(&DailyRoomRate{Id: "r2", RoomTypeId: "rt2", Date: now, FinalPrice: 700000}); err != nil {
		t.Fatalf("SaveDailyRate insert failed: %v", err)
	}

	// Snapshots
	state.SetResult([]string{"id", "total_rooms"}, [][]driver.Value{{"sn1", int64(20)}})
	if list, err := repo.FindSnapshots(now, now); err != nil || len(list) != 1 {
		t.Fatalf("FindSnapshots unexpected: %+v, err=%v", list, err)
	}
	if err := repo.SaveSnapshot(&DailyMarketSnapshot{Id: "sn1"}); err != nil {
		t.Fatalf("SaveSnapshot failed: %v", err)
	}

	// Competitor rates
	state.SetResult([]string{"id", "competitor_name"}, [][]driver.Value{{"c1", "Hotel B"}})
	if list, err := repo.FindCompetitorRates(now); err != nil || len(list) != 1 {
		t.Fatalf("FindCompetitorRates unexpected: %+v, err=%v", list, err)
	}
	if err := repo.CreateCompetitorRate(&CompetitorRate{Id: "c2"}); err != nil {
		t.Fatalf("CreateCompetitorRate failed: %v", err)
	}

	// Market events
	state.SetResult([]string{"id", "name"}, [][]driver.Value{{"e1", "Expo"}})
	if list, err := repo.FindMarketEvents(now, now); err != nil || len(list) != 1 {
		t.Fatalf("FindMarketEvents unexpected: %+v, err=%v", list, err)
	}
	if err := repo.CreateMarketEvent(&MarketEvent{Id: "e2"}); err != nil {
		t.Fatalf("CreateMarketEvent failed: %v", err)
	}
	if err := repo.DeleteMarketEvent("e2"); err != nil {
		t.Fatalf("DeleteMarketEvent failed: %v", err)
	}

	// KPI summaries
	state.SetResult([]string{"id", "year", "month"}, [][]driver.Value{{"k1", int64(2026), int64(1)}})
	if list, err := repo.FindKPISummaries(2026); err != nil || len(list) != 1 {
		t.Fatalf("FindKPISummaries unexpected: %+v, err=%v", list, err)
	}
	if err := repo.SaveKPISummary(&MonthlyKPISummary{Id: "k1"}); err != nil {
		t.Fatalf("SaveKPISummary failed: %v", err)
	}

	// Error check
	state.SetError(errors.New("db fail"))
	if _, err := repo.FindSeasonById("s1"); err == nil {
		t.Fatal("expected FindSeasonById error")
	}
}
