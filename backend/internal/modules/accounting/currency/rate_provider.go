package currency

import (
	"citramascoweb-backend/config"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	defaultOpenERAPIURL     = "https://open.er-api.com/v6/latest"
	defaultFrankfurterURL   = "https://api.frankfurter.app/latest"
	defaultRateCacheTTL     = 1 * time.Hour
	defaultRateFetchTimeout = 5 * time.Second
)

type RateProvider interface {
	GetRates(base string, forceRefresh bool) (*RateSnapshot, error)
	GetPairRate(from, to string, forceRefresh bool) (*LivePairRate, error)
}

type cachedSnapshot struct {
	snapshot  RateSnapshot
	expiresAt time.Time
}

type liveRateProvider struct {
	httpClient *http.Client
	ttl        time.Duration
	cache      sync.Map // map[string]cachedSnapshot
}

func NewLiveRateProvider() RateProvider {
	return &liveRateProvider{
		httpClient: &http.Client{Timeout: defaultRateFetchTimeout},
		ttl:        defaultRateCacheTTL,
	}
}

func roundRate(v float64) float64 {
	return math.Round(v*1e6) / 1e6
}

func (p *liveRateProvider) primaryURL() string {
	u := strings.TrimRight(strings.TrimSpace(config.Config("EXCHANGE_RATE_API_URL")), "/")
	if u == "" {
		return defaultOpenERAPIURL
	}
	return u
}

func (p *liveRateProvider) fallbackURL() string {
	u := strings.TrimRight(strings.TrimSpace(config.Config("EXCHANGE_RATE_FALLBACK_URL")), "/")
	if u == "" {
		return defaultFrankfurterURL
	}
	return u
}

func (p *liveRateProvider) GetRates(base string, forceRefresh bool) (*RateSnapshot, error) {
	base = strings.ToUpper(strings.TrimSpace(base))
	if base == "" {
		base = DefaultBaseCurrency
	}

	var stale *RateSnapshot
	if raw, ok := p.cache.Load(base); ok {
		if entry, ok := raw.(cachedSnapshot); ok {
			cp := cloneSnapshot(entry.snapshot)
			if !forceRefresh && time.Now().Before(entry.expiresAt) {
				cp.Cached = true
				cp.IsStale = false
				return &cp, nil
			}
			cp.Cached = true
			cp.IsStale = true
			stale = &cp
		}
	}

	snap, err := p.fetchFromOpenERAPI(base)
	if err != nil {
		var fbErr error
		snap, fbErr = p.fetchFromFrankfurter(base)
		if fbErr != nil {
			if stale != nil {
				return stale, nil
			}
			return nil, fmt.Errorf("failed to fetch live exchange rates (primary: %v; fallback: %v)", err, fbErr)
		}
	}

	p.cache.Store(base, cachedSnapshot{
		snapshot:  cloneSnapshot(*snap),
		expiresAt: time.Now().Add(p.ttl),
	})
	return snap, nil
}

func (p *liveRateProvider) GetPairRate(from, to string, forceRefresh bool) (*LivePairRate, error) {
	from = strings.ToUpper(strings.TrimSpace(from))
	to = strings.ToUpper(strings.TrimSpace(to))
	if from == "" || to == "" {
		return nil, errors.New("from and to currency codes are required")
	}
	if from == to {
		return &LivePairRate{
			From:      from,
			To:        to,
			Rate:      1,
			Source:    RateSourceBase,
			FetchedAt: time.Now(),
		}, nil
	}

	// Prefer querying with base=from for direct precision without inversion rounding.
	snap, err := p.GetRates(from, forceRefresh)
	if err == nil {
		if rate, ok := snap.Rates[to]; ok && rate > 0 {
			return &LivePairRate{
				From:      from,
				To:        to,
				Rate:      roundRate(rate),
				Source:    snap.Source,
				FetchedAt: snap.FetchedAt,
				Cached:    snap.Cached,
				IsStale:   snap.IsStale,
			}, nil
		}
	}

	// Fallback: query base=to and invert.
	invSnap, invErr := p.GetRates(to, forceRefresh)
	if invErr != nil {
		if err != nil {
			return nil, err
		}
		return nil, invErr
	}
	invRate, ok := invSnap.Rates[from]
	if !ok || invRate <= 0 {
		return nil, fmt.Errorf("exchange rate for pair %s/%s not available", from, to)
	}
	return &LivePairRate{
		From:      from,
		To:        to,
		Rate:      roundRate(1 / invRate),
		Source:    invSnap.Source,
		FetchedAt: invSnap.FetchedAt,
		Cached:    invSnap.Cached,
		IsStale:   invSnap.IsStale,
	}, nil
}

func (p *liveRateProvider) fetchFromOpenERAPI(base string) (*RateSnapshot, error) {
	url := fmt.Sprintf("%s/%s", p.primaryURL(), base)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("open.er-api returned HTTP %d", resp.StatusCode)
	}

	var payload struct {
		Result   string             `json:"result"`
		BaseCode string             `json:"base_code"`
		Rates    map[string]float64 `json:"rates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.Result != "" && !strings.EqualFold(payload.Result, "success") {
		return nil, fmt.Errorf("open.er-api result: %s", payload.Result)
	}
	if len(payload.Rates) == 0 {
		return nil, errors.New("open.er-api returned empty rates")
	}

	rates := make(map[string]float64, len(payload.Rates))
	for k, v := range payload.Rates {
		rates[strings.ToUpper(strings.TrimSpace(k))] = v
	}
	rates[base] = 1

	return &RateSnapshot{
		Base:      base,
		Rates:     rates,
		Source:    "open.er-api.com",
		FetchedAt: time.Now(),
	}, nil
}

func (p *liveRateProvider) fetchFromFrankfurter(base string) (*RateSnapshot, error) {
	url := fmt.Sprintf("%s?from=%s", p.fallbackURL(), base)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("frankfurter returned HTTP %d", resp.StatusCode)
	}

	var payload struct {
		Base  string             `json:"base"`
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if len(payload.Rates) == 0 {
		return nil, errors.New("frankfurter returned empty rates")
	}

	rates := make(map[string]float64, len(payload.Rates)+1)
	for k, v := range payload.Rates {
		rates[strings.ToUpper(strings.TrimSpace(k))] = v
	}
	rates[base] = 1

	return &RateSnapshot{
		Base:      base,
		Rates:     rates,
		Source:    "frankfurter.app",
		FetchedAt: time.Now(),
	}, nil
}

func cloneSnapshot(s RateSnapshot) RateSnapshot {
	cp := s
	if s.Rates != nil {
		cp.Rates = make(map[string]float64, len(s.Rates))
		for k, v := range s.Rates {
			cp.Rates[k] = v
		}
	}
	return cp
}
