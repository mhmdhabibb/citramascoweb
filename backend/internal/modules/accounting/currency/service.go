package currency

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

type Service interface {
	GetLiveRates(base string, forceRefresh bool) (*RateSnapshot, error)
	GetLivePairRate(from, to string, forceRefresh bool) (*LivePairRate, error)
	List(filter CurrencyFilter) ([]Currency, error)
	GetByIdOrCode(idOrCode string) (*Currency, error)
	Create(req *CreateCurrencyRequest) (*Currency, error)
	Update(idOrCode string, req *UpdateCurrencyRequest) (*Currency, error)
	Delete(idOrCode string) error
	SyncAllRates(baseOverride string, forceRefresh bool) (*SyncRatesResult, error)
	SyncCurrencyRate(idOrCode string, forceRefresh bool) (*Currency, error)
}

type service struct {
	repo     Repository
	provider RateProvider
}

func NewService(repo Repository, provider RateProvider) Service {
	if provider == nil {
		provider = NewLiveRateProvider()
	}
	return &service{repo: repo, provider: provider}
}

func normalizeCode(raw string) (string, error) {
	code := strings.ToUpper(strings.TrimSpace(raw))
	if len(code) < 3 || len(code) > 10 {
		return "", errors.New("currency code must be between 3 and 10 characters (e.g. IDR, USD, SGD)")
	}
	for _, r := range code {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return "", errors.New("currency code must contain only letters or digits")
		}
	}
	return code, nil
}

func (s *service) resolveBaseCode(override string) string {
	if b := strings.ToUpper(strings.TrimSpace(override)); b != "" {
		return b
	}
	if base, err := s.repo.GetBaseCurrency(); err == nil && base != nil && strings.TrimSpace(base.Code) != "" {
		return strings.ToUpper(strings.TrimSpace(base.Code))
	}
	return DefaultBaseCurrency
}

func (s *service) GetLiveRates(base string, forceRefresh bool) (*RateSnapshot, error) {
	baseCode := s.resolveBaseCode(base)
	return s.provider.GetRates(baseCode, forceRefresh)
}

func (s *service) GetLivePairRate(from, to string, forceRefresh bool) (*LivePairRate, error) {
	fromCode, err := normalizeCode(from)
	if err != nil {
		return nil, fmt.Errorf("invalid 'from' currency: %w", err)
	}
	toCode := s.resolveBaseCode(to)
	if _, err := normalizeCode(toCode); err != nil {
		return nil, fmt.Errorf("invalid 'to' currency: %w", err)
	}
	return s.provider.GetPairRate(fromCode, toCode, forceRefresh)
}

func (s *service) List(filter CurrencyFilter) ([]Currency, error) {
	return s.repo.List(filter)
}

func (s *service) GetByIdOrCode(idOrCode string) (*Currency, error) {
	key := strings.TrimSpace(idOrCode)
	if key == "" {
		return nil, errors.New("currency not found")
	}
	if c, err := s.repo.GetById(key); err == nil {
		return c, nil
	}
	if c, err := s.repo.GetByCode(key); err == nil && c != nil {
		return c, nil
	}
	return nil, errors.New("currency not found")
}

func (s *service) Create(req *CreateCurrencyRequest) (*Currency, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	code, err := normalizeCode(req.Code)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("name is required")
	}
	if existing, err := s.repo.GetByCode(code); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, fmt.Errorf("currency code '%s' is already in use", code)
	}

	now := time.Now()
	rate := 1.0
	source := RateSourceManual
	var updatedAt *time.Time

	if req.IsBase {
		rate = 1
		source = RateSourceBase
		updatedAt = &now
	} else if req.ExchangeRate != nil && *req.ExchangeRate > 0 {
		rate = roundRate(*req.ExchangeRate)
		source = RateSourceManual
		updatedAt = &now
	} else if req.AutoFetch {
		baseCode := s.resolveBaseCode("")
		pair, err := s.provider.GetPairRate(code, baseCode, false)
		if err != nil {
			return nil, fmt.Errorf("failed to auto-fetch exchange rate for %s/%s: %w", code, baseCode, err)
		}
		rate = pair.Rate
		source = pair.Source
		ts := pair.FetchedAt
		updatedAt = &ts
	} else {
		return nil, errors.New("exchange_rate must be > 0 (or set auto_fetch=true)")
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	c := &Currency{
		Id:            uuid.NewString(),
		Code:          code,
		Name:          name,
		Symbol:        strings.TrimSpace(req.Symbol),
		ExchangeRate:  rate,
		IsBase:        req.IsBase,
		IsActive:      isActive,
		RateSource:    source,
		RateUpdatedAt: updatedAt,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.repo.Create(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *service) Update(idOrCode string, req *UpdateCurrencyRequest) (*Currency, error) {
	c, err := s.GetByIdOrCode(idOrCode)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}

	now := time.Now()
	if req.Code != nil {
		code, err := normalizeCode(*req.Code)
		if err != nil {
			return nil, err
		}
		if !strings.EqualFold(code, c.Code) {
			if existing, err := s.repo.GetByCode(code); err != nil {
				return nil, err
			} else if existing != nil && existing.Id != c.Id {
				return nil, fmt.Errorf("currency code '%s' is already in use", code)
			}
			c.Code = code
		}
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("name cannot be empty")
		}
		c.Name = name
	}
	if req.Symbol != nil {
		c.Symbol = strings.TrimSpace(*req.Symbol)
	}
	if req.IsActive != nil {
		c.IsActive = *req.IsActive
	}
	if req.IsBase != nil {
		c.IsBase = *req.IsBase
		if c.IsBase {
			c.ExchangeRate = 1
			c.RateSource = RateSourceBase
			c.RateUpdatedAt = &now
		}
	}
	if req.ExchangeRate != nil && !c.IsBase {
		if *req.ExchangeRate <= 0 {
			return nil, errors.New("exchange_rate must be > 0")
		}
		c.ExchangeRate = roundRate(*req.ExchangeRate)
		c.RateSource = RateSourceManual
		c.RateUpdatedAt = &now
	}
	c.UpdatedAt = now
	if err := s.repo.Update(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *service) Delete(idOrCode string) error {
	c, err := s.GetByIdOrCode(idOrCode)
	if err != nil {
		return err
	}
	if c.IsBase {
		return errors.New("cannot delete base currency")
	}
	return s.repo.Delete(c.Id)
}

func (s *service) SyncAllRates(baseOverride string, forceRefresh bool) (*SyncRatesResult, error) {
	baseCode := s.resolveBaseCode(baseOverride)
	snap, err := s.provider.GetRates(baseCode, forceRefresh)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.List(CurrencyFilter{ActiveOnly: true})
	if err != nil {
		return nil, err
	}

	now := time.Now()
	result := &SyncRatesResult{
		Base:       baseCode,
		Source:     snap.Source,
		FetchedAt:  snap.FetchedAt,
		Cached:     snap.Cached,
		IsStale:    snap.IsStale,
		Currencies: make([]Currency, 0, len(list)),
	}

	for i := range list {
		cur := list[i]
		if cur.IsBase || strings.EqualFold(cur.Code, baseCode) {
			cur.ExchangeRate = 1
			cur.RateSource = RateSourceBase
			cur.RateUpdatedAt = &now
			cur.UpdatedAt = now
			if err := s.repo.Update(&cur); err != nil {
				return nil, err
			}
			result.Currencies = append(result.Currencies, cur)
			continue
		}

		// snap.Rates[code] = how many units of `code` equal 1 unit of `baseCode`.
		// Stored ExchangeRate = how many units of `baseCode` equal 1 unit of `code` (e.g. USD = 16200 IDR).
		r, ok := snap.Rates[strings.ToUpper(cur.Code)]
		if !ok || r <= 0 {
			result.SkippedCodes = append(result.SkippedCodes, cur.Code)
			result.Currencies = append(result.Currencies, cur)
			continue
		}
		cur.ExchangeRate = roundRate(1 / r)
		cur.RateSource = snap.Source
		ts := snap.FetchedAt
		cur.RateUpdatedAt = &ts
		cur.UpdatedAt = now
		if err := s.repo.Update(&cur); err != nil {
			return nil, err
		}
		result.UpdatedCount++
		result.Currencies = append(result.Currencies, cur)
	}
	return result, nil
}

func (s *service) SyncCurrencyRate(idOrCode string, forceRefresh bool) (*Currency, error) {
	c, err := s.GetByIdOrCode(idOrCode)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	baseCode := s.resolveBaseCode("")
	if c.IsBase || strings.EqualFold(c.Code, baseCode) {
		c.ExchangeRate = 1
		c.RateSource = RateSourceBase
		c.RateUpdatedAt = &now
		c.UpdatedAt = now
		if err := s.repo.Update(c); err != nil {
			return nil, err
		}
		return c, nil
	}

	pair, err := s.provider.GetPairRate(c.Code, baseCode, forceRefresh)
	if err != nil {
		return nil, err
	}
	c.ExchangeRate = pair.Rate
	c.RateSource = pair.Source
	ts := pair.FetchedAt
	c.RateUpdatedAt = &ts
	c.UpdatedAt = now
	if err := s.repo.Update(c); err != nil {
		return nil, err
	}
	return c, nil
}
