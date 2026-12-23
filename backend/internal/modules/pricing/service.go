package pricing

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type PricingService interface {
	GetSeasons() ([]CalendarSeason, error)
	GetSeasonById(id string) (*CalendarSeason, error)
	CreateSeason(req *CreateSeasonRequest) (*CalendarSeason, error)
	UpdateSeason(id string, req *UpdateSeasonRequest) (*CalendarSeason, error)
	DeleteSeason(id string) error

	GetRates(roomTypeId string, startDate, endDate time.Time) ([]DailyRoomRate, error)
	SetDailyRate(userId string, req *SetDailyRateRequest) (*DailyRoomRate, error)

	GetSnapshots(startDate, endDate time.Time) ([]DailyMarketSnapshot, error)
	GetCompetitorRates(checkInDate time.Time) ([]CompetitorRate, error)

	GetMarketEvents(startDate, endDate time.Time) ([]MarketEvent, error)
	CreateMarketEvent(req *CreateMarketEventRequest) (*MarketEvent, error)
	DeleteMarketEvent(id string) error

	GetKPISummaries(year int) ([]MonthlyKPISummary, error)
}

type pricingService struct {
	repo PricingRepository
}

// NewPricingService constructs a PricingService backed by the given PricingRepository.
func NewPricingService(repo PricingRepository) PricingService {
	return &pricingService{repo: repo}
}

// GetSeasons returns all calendar seasons from the repository.
func (s *pricingService) GetSeasons() ([]CalendarSeason, error) {
	return s.repo.FindSeasons()
}

// GetSeasonById returns the calendar season matching id.
func (s *pricingService) GetSeasonById(id string) (*CalendarSeason, error) {
	return s.repo.FindSeasonById(id)
}

// CreateSeason validates that req.Name is non-empty and persists a new CalendarSeason.
func (s *pricingService) CreateSeason(req *CreateSeasonRequest) (*CalendarSeason, error) {
	if req.Name == "" {
		return nil, errors.New("name is required")
	}
	season := &CalendarSeason{
		Id:               uuid.New().String(),
		Name:             req.Name,
		SeasonType:       req.SeasonType,
		StartDate:        req.StartDate,
		EndDate:          req.EndDate,
		DemandMultiplier: req.DemandMultiplier,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if err := s.repo.CreateSeason(season); err != nil {
		return nil, err
	}
	return season, nil
}

// UpdateSeason fetches the season by id, applies non-empty/positive fields from req, and saves it.
func (s *pricingService) UpdateSeason(id string, req *UpdateSeasonRequest) (*CalendarSeason, error) {
	season, err := s.repo.FindSeasonById(id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		season.Name = req.Name
	}
	if req.SeasonType != "" {
		season.SeasonType = req.SeasonType
	}
	if !req.StartDate.IsZero() {
		season.StartDate = req.StartDate
	}
	if !req.EndDate.IsZero() {
		season.EndDate = req.EndDate
	}
	if req.DemandMultiplier > 0 {
		season.DemandMultiplier = req.DemandMultiplier
	}
	season.UpdatedAt = time.Now()
	if err := s.repo.UpdateSeason(season); err != nil {
		return nil, err
	}
	return season, nil
}

// DeleteSeason removes the calendar season matching id.
func (s *pricingService) DeleteSeason(id string) error {
	return s.repo.DeleteSeason(id)
}

// GetRates returns daily room rates for roomTypeId between startDate and endDate.
func (s *pricingService) GetRates(roomTypeId string, startDate, endDate time.Time) ([]DailyRoomRate, error) {
	return s.repo.FindRatesByRange(roomTypeId, startDate, endDate)
}

// SetDailyRate creates or updates a daily room rate, recording userId as LockedByUserId when req.IsLocked is true.
func (s *pricingService) SetDailyRate(userId string, req *SetDailyRateRequest) (*DailyRoomRate, error) {
	rate := &DailyRoomRate{
		Id:               uuid.New().String(),
		RoomTypeId:       req.RoomTypeId,
		Date:             req.Date,
		BasePrice:        req.BasePrice,
		RecommendedPrice: req.RecommendedPrice,
		FinalPrice:       req.FinalPrice,
		IsLocked:         req.IsLocked,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if req.IsLocked {
		rate.LockedByUserId = &userId
	}
	if err := s.repo.SaveDailyRate(rate); err != nil {
		return nil, err
	}
	return rate, nil
}

// GetSnapshots returns daily market snapshots between startDate and endDate.
func (s *pricingService) GetSnapshots(startDate, endDate time.Time) ([]DailyMarketSnapshot, error) {
	return s.repo.FindSnapshots(startDate, endDate)
}

// GetCompetitorRates returns competitor rates optionally filtered by checkInDate.
func (s *pricingService) GetCompetitorRates(checkInDate time.Time) ([]CompetitorRate, error) {
	return s.repo.FindCompetitorRates(checkInDate)
}

// GetMarketEvents returns market events optionally bounded by startDate and endDate.
func (s *pricingService) GetMarketEvents(startDate, endDate time.Time) ([]MarketEvent, error) {
	return s.repo.FindMarketEvents(startDate, endDate)
}

// CreateMarketEvent constructs and persists a new MarketEvent from req.
func (s *pricingService) CreateMarketEvent(req *CreateMarketEventRequest) (*MarketEvent, error) {
	me := &MarketEvent{
		Id:                   uuid.New().String(),
		Name:                 req.Name,
		EventDate:            req.EventDate,
		ImpactLevel:          req.ImpactLevel,
		EstimatedDemandBoost: req.EstimatedDemandBoost,
		Notes:                req.Notes,
		CreatedAt:            time.Now(),
	}
	if err := s.repo.CreateMarketEvent(me); err != nil {
		return nil, err
	}
	return me, nil
}

// DeleteMarketEvent removes the market event matching id.
func (s *pricingService) DeleteMarketEvent(id string) error {
	return s.repo.DeleteMarketEvent(id)
}

// GetKPISummaries returns monthly KPI summaries for year, defaulting to the current year when year is 0.
func (s *pricingService) GetKPISummaries(year int) ([]MonthlyKPISummary, error) {
	if year == 0 {
		year = time.Now().Year()
	}
	return s.repo.FindKPISummaries(year)
}
