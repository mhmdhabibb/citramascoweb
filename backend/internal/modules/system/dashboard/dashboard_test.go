package dashboard

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/testutil"

	"github.com/gin-gonic/gin"
)

type mockDashboardRepo struct {
	totalRooms    int64
	occupiedRooms int64
	revenue       int64
	cardErr       error

	breakdown    *dto.BookingBreakdown
	breakdownErr error

	chart    []dto.RevenueMonthly
	chartErr error

	capturedStart time.Time
	capturedEnd   time.Time
}

func (m *mockDashboardRepo) GetCardStats(startDate, endDate time.Time) (int64, int64, int64, error) {
	m.capturedStart = startDate
	m.capturedEnd = endDate
	return m.totalRooms, m.occupiedRooms, m.revenue, m.cardErr
}

func (m *mockDashboardRepo) GetBookingBreakdown(startDate, endDate time.Time) (*dto.BookingBreakdown, error) {
	return m.breakdown, m.breakdownErr
}

func (m *mockDashboardRepo) GetMonthlyRevenueChart(startDate, endDate time.Time) ([]dto.RevenueMonthly, error) {
	return m.chart, m.chartErr
}

func TestDashboardService(t *testing.T) {
	ranges := []string{"today", "weekly", "monthly", ""}
	for _, rng := range ranges {
		t.Run("range_"+rng, func(t *testing.T) {
			repo := &mockDashboardRepo{
				totalRooms:    10,
				occupiedRooms: 4,
				revenue:       5000000,
				breakdown: &dto.BookingBreakdown{
					TotalBookings:       10,
					Booked:              7,
					Canceled:            2,
					PendingConfirmation: 1,
				},
				chart: []dto.RevenueMonthly{{Month: "Jan", Income: 5000000}},
			}
			svc := NewDashboardService(repo)
			res, err := svc.GetDashboardData(dto.DashboardParam{Range: rng})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.TotalRooms != 10 || res.AvailableRooms != 6 || res.OccupancyRate != 40 {
				t.Fatalf("unexpected card stats: %+v", res)
			}
			if res.BookingBreakdown.TotalBookings != 10 {
				t.Fatalf("unexpected breakdown: %+v", res.BookingBreakdown)
			}
			if len(res.RevenueChart) != 1 || res.RevenueChart[0].Month != "Jan" {
				t.Fatalf("unexpected chart: %+v", res.RevenueChart)
			}
		})
	}

	t.Run("zero total rooms avoids divide by zero", func(t *testing.T) {
		repo := &mockDashboardRepo{totalRooms: 0, occupiedRooms: 0}
		svc := NewDashboardService(repo)
		res, err := svc.GetDashboardData(dto.DashboardParam{Range: "today"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.OccupancyRate != 0 {
			t.Fatalf("expected 0 occupancy rate, got %f", res.OccupancyRate)
		}
	})

	t.Run("propagates repository error", func(t *testing.T) {
		repo := &mockDashboardRepo{cardErr: errors.New("db down")}
		svc := NewDashboardService(repo)
		if _, err := svc.GetDashboardData(dto.DashboardParam{Range: "weekly"}); err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("propagates breakdown error", func(t *testing.T) {
		repo := &mockDashboardRepo{breakdownErr: errors.New("breakdown failed")}
		svc := NewDashboardService(repo)
		if _, err := svc.GetDashboardData(dto.DashboardParam{Range: "monthly"}); err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("propagates chart error", func(t *testing.T) {
		repo := &mockDashboardRepo{chartErr: errors.New("chart failed")}
		svc := NewDashboardService(repo)
		if _, err := svc.GetDashboardData(dto.DashboardParam{Range: "today"}); err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestDashboardHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("returns 200 with dashboard payload", func(t *testing.T) {
		repo := &mockDashboardRepo{
			totalRooms:    5,
			occupiedRooms: 2,
			revenue:       2000000,
			breakdown:     &dto.BookingBreakdown{TotalBookings: 5, Booked: 5},
			chart:         []dto.RevenueMonthly{{Month: "Feb", Income: 2000000}},
		}
		h := NewDashboardHandler(NewDashboardService(repo))
		r := gin.New()
		r.GET("/dashboard/summary", h.GetDashboardData)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/dashboard/summary?range=today", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		var body struct {
			Message string                `json:"message"`
			Data    dto.DashboardResponse `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if body.Data.TotalRooms != 5 || body.Data.AvailableRooms != 3 {
			t.Fatalf("unexpected data: %+v", body.Data)
		}
	})

	t.Run("returns 500 when service fails", func(t *testing.T) {
		repo := &mockDashboardRepo{cardErr: errors.New("service error")}
		h := NewDashboardHandler(NewDashboardService(repo))
		r := gin.New()
		r.GET("/dashboard/summary", h.GetDashboardData)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/dashboard/summary", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", w.Code)
		}
	})
}

func TestDashboardRepository(t *testing.T) {
	now := time.Now()
	start := now.AddDate(0, 0, -7)

	t.Run("GetCardStats happy path", func(t *testing.T) {
		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatalf("NewStubDB failed: %v", err)
		}
		state.QueueResult([]string{"count"}, [][]driver.Value{{int64(10)}})
		state.QueueResult([]string{"count"}, [][]driver.Value{{int64(3)}})
		state.QueueResult([]string{"coalesce"}, [][]driver.Value{{int64(1500000)}})

		repo := NewDashboardRepository(db)
		total, occupied, rev, err := repo.GetCardStats(start, now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if total != 10 || occupied != 3 || rev != 1500000 {
			t.Fatalf("unexpected stats: total=%d occupied=%d rev=%d", total, occupied, rev)
		}
	})

	t.Run("GetCardStats error on rooms count", func(t *testing.T) {
		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatalf("NewStubDB failed: %v", err)
		}
		state.SetError(errors.New("rooms error"))

		_, _, _, err = NewDashboardRepository(db).GetCardStats(start, now)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("GetCardStats error on occupied count", func(t *testing.T) {
		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatalf("NewStubDB failed: %v", err)
		}
		state.QueueResult([]string{"count"}, [][]driver.Value{{int64(5)}})
		state.QueueError(nil, errors.New("occupied error"))

		_, _, _, err = NewDashboardRepository(db).GetCardStats(start, now)
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("GetBookingBreakdown calculates percentages", func(t *testing.T) {
		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatalf("NewStubDB failed: %v", err)
		}
		state.QueueResult([]string{"count"}, [][]driver.Value{{int64(6)}}) // booked
		state.QueueResult([]string{"count"}, [][]driver.Value{{int64(1)}}) // cancel
		state.QueueResult([]string{"count"}, [][]driver.Value{{int64(1)}}) // rejected
		state.QueueResult([]string{"count"}, [][]driver.Value{{int64(2)}}) // pending

		bd, err := NewDashboardRepository(db).GetBookingBreakdown(start, now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if bd.TotalBookings != 10 || bd.Booked != 6 || bd.Canceled != 2 || bd.PendingConfirmation != 2 {
			t.Fatalf("unexpected breakdown: %+v", bd)
		}
		if bd.BookedPercentage != 60 || bd.CanceledPercentage != 20 || bd.PendingPercentage != 20 {
			t.Fatalf("unexpected percentages: %+v", bd)
		}
	})

	t.Run("GetBookingBreakdown error propagation", func(t *testing.T) {
		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatalf("NewStubDB failed: %v", err)
		}
		state.SetError(errors.New("breakdown db error"))

		if _, err := NewDashboardRepository(db).GetBookingBreakdown(start, now); err == nil {
			t.Fatal("expected error, got nil")
		}
	})

	t.Run("GetMonthlyRevenueChart happy path and error", func(t *testing.T) {
		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatalf("NewStubDB failed: %v", err)
		}
		state.SetResult([]string{"month", "income"}, [][]driver.Value{
			{"Jan", int64(1000000)},
			{"Feb", int64(2000000)},
		})

		repo := NewDashboardRepository(db)
		chart, err := repo.GetMonthlyRevenueChart(start, now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(chart) != 2 || chart[1].Month != "Feb" {
			t.Fatalf("unexpected chart: %+v", chart)
		}

		state.SetError(errors.New("chart db error"))
		if _, err := repo.GetMonthlyRevenueChart(start, now); err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestDashboardInitModule(t *testing.T) {
	db, _, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	mod := InitModule(db)
	if mod == nil || mod.Handler == nil {
		t.Fatal("expected initialized DashboardModule")
	}
}
