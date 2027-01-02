package currency

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
)

type mockCurrencyRepo struct {
	items map[string]*Currency
}

func newMockCurrencyRepo() *mockCurrencyRepo {
	return &mockCurrencyRepo{items: make(map[string]*Currency)}
}

func (m *mockCurrencyRepo) List(filter CurrencyFilter) ([]Currency, error) {
	out := make([]Currency, 0, len(m.items))
	for _, c := range m.items {
		if filter.ActiveOnly && !c.IsActive {
			continue
		}
		if filter.Search != "" {
			s := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(c.Code), s) && !strings.Contains(strings.ToLower(c.Name), s) {
				continue
			}
		}
		out = append(out, *c)
	}
	return out, nil
}
func (m *mockCurrencyRepo) GetById(id string) (*Currency, error) {
	c, ok := m.items[id]
	if !ok {
		return nil, errors.New("currency not found")
	}
	cp := *c
	return &cp, nil
}
func (m *mockCurrencyRepo) GetByCode(code string) (*Currency, error) {
	for _, c := range m.items {
		if strings.EqualFold(c.Code, code) {
			cp := *c
			return &cp, nil
		}
	}
	return nil, nil
}
func (m *mockCurrencyRepo) GetBaseCurrency() (*Currency, error) {
	for _, c := range m.items {
		if c.IsBase {
			cp := *c
			return &cp, nil
		}
	}
	return nil, nil
}
func (m *mockCurrencyRepo) Create(c *Currency) error {
	if c.IsBase {
		for _, other := range m.items {
			other.IsBase = false
		}
	}
	cp := *c
	m.items[c.Id] = &cp
	return nil
}
func (m *mockCurrencyRepo) Update(c *Currency) error {
	if c.IsBase {
		for id, other := range m.items {
			if id != c.Id {
				other.IsBase = false
			}
		}
	}
	cp := *c
	m.items[c.Id] = &cp
	return nil
}
func (m *mockCurrencyRepo) Delete(id string) error {
	delete(m.items, id)
	return nil
}

func TestLiveRateProvider_CacheFallbackAndStale(t *testing.T) {
	var primaryCalls int32
	var primaryFail int32
	primary := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&primaryCalls, 1)
		if atomic.LoadInt32(&primaryFail) == 1 {
			http.Error(w, "down", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/USD") {
			_, _ = w.Write([]byte(`{"result":"success","base_code":"USD","rates":{"USD":1,"IDR":16250}}`))
			return
		}
		_, _ = w.Write([]byte(`{"result":"success","base_code":"IDR","rates":{"IDR":1,"USD":0.0000617284,"SGD":0.0000833333}}`))
	}))
	defer primary.Close()

	var fallbackCalls int32
	fallback := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&fallbackCalls, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"base":"IDR","rates":{"USD":0.0000625}}`))
	}))
	defer fallback.Close()

	t.Setenv("EXCHANGE_RATE_API_URL", primary.URL)
	t.Setenv("EXCHANGE_RATE_FALLBACK_URL", fallback.URL)

	p := NewLiveRateProvider()

	// First call hits primary; second call serves from cache.
	s1, err := p.GetRates("IDR", false)
	if err != nil || s1.Cached || s1.Source != "open.er-api.com" {
		t.Fatalf("unexpected first snapshot: %+v err=%v", s1, err)
	}
	s2, err := p.GetRates("IDR", false)
	if err != nil || !s2.Cached || atomic.LoadInt32(&primaryCalls) != 1 {
		t.Fatalf("expected cached snapshot with 1 primary call, got cached=%v calls=%d err=%v", s2.Cached, primaryCalls, err)
	}

	// Direct pair lookup queries base=USD without inversion rounding.
	pair, err := p.GetPairRate("USD", "IDR", false)
	if err != nil || math.Abs(pair.Rate-16250) > 0.001 {
		t.Fatalf("expected USD->IDR 16250, got %+v err=%v", pair, err)
	}

	// Force refresh with primary failing -> falls back to frankfurter.
	atomic.StoreInt32(&primaryFail, 1)
	s3, err := p.GetRates("IDR", true)
	if err != nil || s3.Source != "frankfurter.app" || atomic.LoadInt32(&fallbackCalls) != 1 {
		t.Fatalf("expected frankfurter fallback, got %+v err=%v calls=%d", s3, err, fallbackCalls)
	}
}

func TestCurrencyServiceAndHandlers(t *testing.T) {
	var failUpstream int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.LoadInt32(&failUpstream) == 1 {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/USD") {
			_, _ = w.Write([]byte(`{"result":"success","base_code":"USD","rates":{"USD":1,"IDR":16200}}`))
			return
		}
		_, _ = w.Write([]byte(`{"result":"success","base_code":"IDR","rates":{"IDR":1,"USD":0.0000617284,"SGD":0.0000833333}}`))
	}))
	defer srv.Close()
	t.Setenv("EXCHANGE_RATE_API_URL", srv.URL)
	t.Setenv("EXCHANGE_RATE_FALLBACK_URL", srv.URL)

	repo := newMockCurrencyRepo()
	svc := NewService(repo, NewLiveRateProvider())
	h := NewHandler(svc)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/currencies/rates", h.GetLiveRates)
	r.GET("/currencies/live-rate", h.GetLivePairRate)
	r.GET("/currencies", h.List)
	r.GET("/currencies/:id", h.GetById)
	r.POST("/currencies", h.Create)
	r.POST("/currencies/sync-rates", h.SyncAllRates)
	r.POST("/currencies/:id/sync-rate", h.SyncCurrencyRate)
	r.PUT("/currencies/:id", h.Update)
	r.DELETE("/currencies/:id", h.Delete)

	doReq := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	// Create base IDR
	if w := doReq("POST", "/currencies", `{"code":"idr","name":"Indonesian Rupiah","symbol":"Rp","is_base":true}`); w.Code != http.StatusCreated {
		t.Fatalf("create IDR expected 201, got %d: %s", w.Code, w.Body.String())
	}
	// Create USD with auto_fetch
	w := doReq("POST", "/currencies", `{"code":"usd","name":"US Dollar","symbol":"$","auto_fetch":true}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("create USD auto_fetch expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var usdResp struct {
		Data Currency `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &usdResp)
	if math.Abs(usdResp.Data.ExchangeRate-16200) > 0.01 || usdResp.Data.RateSource != "open.er-api.com" {
		t.Fatalf("unexpected auto-fetched USD: %+v", usdResp.Data)
	}
	// Create SGD manually
	if w := doReq("POST", "/currencies", `{"code":"SGD","name":"Singapore Dollar","symbol":"S$","exchange_rate":11950}`); w.Code != http.StatusCreated {
		t.Fatalf("create SGD expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// Sync all rates updates SGD from live feed (~12000) while keeping IDR=1
	w = doReq("POST", "/currencies/sync-rates?refresh=true", "")
	if w.Code != http.StatusOK {
		t.Fatalf("sync-rates expected 200, got %d: %s", w.Code, w.Body.String())
	}
	sgd, _ := repo.GetByCode("SGD")
	if math.Abs(sgd.ExchangeRate-12000) > 1 || sgd.RateSource != "open.er-api.com" {
		t.Fatalf("expected SGD synced near 12000, got %+v", sgd)
	}

	// Manual override switches source back to manual
	if w := doReq("PUT", "/currencies/SGD", `{"exchange_rate":12100}`); w.Code != http.StatusOK {
		t.Fatalf("override SGD expected 200, got %d", w.Code)
	}
	sgd, _ = repo.GetByCode("SGD")
	if sgd.ExchangeRate != 12100 || sgd.RateSource != RateSourceManual {
		t.Fatalf("expected manual override 12100, got %+v", sgd)
	}

	// Cannot delete base currency (409)
	if w := doReq("DELETE", "/currencies/IDR", ""); w.Code != http.StatusConflict {
		t.Fatalf("delete base expected 409, got %d", w.Code)
	}
	// Can delete non-base currency
	if w := doReq("DELETE", "/currencies/SGD", ""); w.Code != http.StatusOK {
		t.Fatalf("delete SGD expected 200, got %d", w.Code)
	}
}
