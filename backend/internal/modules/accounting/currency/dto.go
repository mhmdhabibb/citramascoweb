package currency

import "time"

type CreateCurrencyRequest struct {
	Code         string   `json:"code" binding:"required"`
	Name         string   `json:"name" binding:"required"`
	Symbol       string   `json:"symbol"`
	ExchangeRate *float64 `json:"exchange_rate"` // optional when auto_fetch=true or is_base=true
	IsBase       bool     `json:"is_base"`
	IsActive     *bool    `json:"is_active"`
	AutoFetch    bool     `json:"auto_fetch"` // when true and exchange_rate omitted/<=0, fetch live rate
}

type UpdateCurrencyRequest struct {
	Code         *string  `json:"code"`
	Name         *string  `json:"name"`
	Symbol       *string  `json:"symbol"`
	ExchangeRate *float64 `json:"exchange_rate"` // manual override sets rate_source='manual'
	IsBase       *bool    `json:"is_base"`
	IsActive     *bool    `json:"is_active"`
}

type CurrencyFilter struct {
	Search     string
	ActiveOnly bool
}

type RateSnapshot struct {
	Base      string             `json:"base"`
	Rates     map[string]float64 `json:"rates"`
	Source    string             `json:"source"`
	FetchedAt time.Time          `json:"fetched_at"`
	Cached    bool               `json:"cached"`
	IsStale   bool               `json:"is_stale"`
}

type LivePairRate struct {
	From      string    `json:"from"`
	To        string    `json:"to"`
	Rate      float64   `json:"rate"`
	Source    string    `json:"source"`
	FetchedAt time.Time `json:"fetched_at"`
	Cached    bool      `json:"cached"`
	IsStale   bool      `json:"is_stale"`
}

type SyncRatesResult struct {
	Base         string     `json:"base"`
	Source       string     `json:"source"`
	FetchedAt    time.Time  `json:"fetched_at"`
	Cached       bool       `json:"cached"`
	IsStale      bool       `json:"is_stale"`
	UpdatedCount int        `json:"updated_count"`
	SkippedCodes []string   `json:"skipped_codes,omitempty"`
	Currencies   []Currency `json:"currencies"`
}
