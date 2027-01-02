package pricing

import (
	"time"

	"gorm.io/gorm"
)

type PricingRepository interface {
	// Seasons
	FindSeasons() ([]CalendarSeason, error)
	FindSeasonById(id string) (*CalendarSeason, error)
	CreateSeason(s *CalendarSeason) error
	UpdateSeason(s *CalendarSeason) error
	DeleteSeason(id string) error

	// Daily Rates
	FindRatesByRange(roomTypeId string, startDate, endDate time.Time) ([]DailyRoomRate, error)
	SaveDailyRate(rate *DailyRoomRate) error

	// Market Snapshots
	FindSnapshots(startDate, endDate time.Time) ([]DailyMarketSnapshot, error)
	SaveSnapshot(snap *DailyMarketSnapshot) error

	// Competitor Rates
	FindCompetitorRates(checkInDate time.Time) ([]CompetitorRate, error)
	CreateCompetitorRate(cr *CompetitorRate) error

	// Market Events
	FindMarketEvents(startDate, endDate time.Time) ([]MarketEvent, error)
	CreateMarketEvent(me *MarketEvent) error
	DeleteMarketEvent(id string) error

	// KPI
	FindKPISummaries(year int) ([]MonthlyKPISummary, error)
	SaveKPISummary(kpi *MonthlyKPISummary) error
}

type pricingRepository struct {
	db *gorm.DB
}

// NewPricingRepository constructs a PricingRepository backed by the provided GORM database.
func NewPricingRepository(db *gorm.DB) PricingRepository {
	return &pricingRepository{db: db}
}

// FindSeasons returns all calendar seasons ordered ascending by start_date.
func (r *pricingRepository) FindSeasons() ([]CalendarSeason, error) {
	var list []CalendarSeason
	err := r.db.Order("start_date ASC").Find(&list).Error
	return list, err
}

// FindSeasonById fetches a single calendar season matching id, returning an error if not found.
func (r *pricingRepository) FindSeasonById(id string) (*CalendarSeason, error) {
	var s CalendarSeason
	err := r.db.Where("id = ?", id).First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// CreateSeason inserts a new calendar season record into the database.
func (r *pricingRepository) CreateSeason(s *CalendarSeason) error {
	return r.db.Create(s).Error
}

// UpdateSeason saves changes to an existing calendar season record.
func (r *pricingRepository) UpdateSeason(s *CalendarSeason) error {
	return r.db.Save(s).Error
}

// DeleteSeason deletes the calendar season matching id from the database.
func (r *pricingRepository) DeleteSeason(id string) error {
	return r.db.Where("id = ?", id).Delete(&CalendarSeason{}).Error
}

// FindRatesByRange returns daily room rates between startDate and endDate inclusive,
// optionally filtered by roomTypeId and ordered ascending by date.
func (r *pricingRepository) FindRatesByRange(roomTypeId string, startDate, endDate time.Time) ([]DailyRoomRate, error) {
	var rates []DailyRoomRate
	q := r.db.Where("date >= ? AND date <= ?", startDate, endDate)
	if roomTypeId != "" {
		q = q.Where("room_type_id = ?", roomTypeId)
	}
	err := q.Order("date ASC").Find(&rates).Error
	return rates, err
}

// SaveDailyRate upserts a daily room rate keyed by room_type_id and date, reusing the
// existing record ID when updating or inserting a new record otherwise.
func (r *pricingRepository) SaveDailyRate(rate *DailyRoomRate) error {
	var existing DailyRoomRate
	err := r.db.Where("room_type_id = ? AND date = ?", rate.RoomTypeId, rate.Date).First(&existing).Error
	if err == nil {
		rate.Id = existing.Id
		return r.db.Save(rate).Error
	}
	return r.db.Create(rate).Error
}

// FindSnapshots returns daily market snapshots between startDate and endDate inclusive,
// ordered ascending by snapshot_date.
func (r *pricingRepository) FindSnapshots(startDate, endDate time.Time) ([]DailyMarketSnapshot, error) {
	var list []DailyMarketSnapshot
	err := r.db.Where("snapshot_date >= ? AND snapshot_date <= ?", startDate, endDate).Order("snapshot_date ASC").Find(&list).Error
	return list, err
}

// SaveSnapshot inserts or updates the provided daily market snapshot record.
func (r *pricingRepository) SaveSnapshot(snap *DailyMarketSnapshot) error {
	return r.db.Save(snap).Error
}

// FindCompetitorRates returns competitor rates ordered by check_in_date and competitor_name,
// filtered to checkInDate when non-zero.
func (r *pricingRepository) FindCompetitorRates(checkInDate time.Time) ([]CompetitorRate, error) {
	var list []CompetitorRate
	q := r.db.Model(&CompetitorRate{})
	if !checkInDate.IsZero() {
		q = q.Where("check_in_date = ?", checkInDate)
	}
	err := q.Order("check_in_date ASC, competitor_name ASC").Find(&list).Error
	return list, err
}

// CreateCompetitorRate inserts a new competitor rate record into the database.
func (r *pricingRepository) CreateCompetitorRate(cr *CompetitorRate) error {
	return r.db.Create(cr).Error
}

// FindMarketEvents returns market events ordered ascending by event_date, filtered to
// [startDate, endDate] when both dates are non-zero.
func (r *pricingRepository) FindMarketEvents(startDate, endDate time.Time) ([]MarketEvent, error) {
	var list []MarketEvent
	q := r.db.Model(&MarketEvent{})
	if !startDate.IsZero() && !endDate.IsZero() {
		q = q.Where("event_date >= ? AND event_date <= ?", startDate, endDate)
	}
	err := q.Order("event_date ASC").Find(&list).Error
	return list, err
}

// CreateMarketEvent inserts a new market event record into the database.
func (r *pricingRepository) CreateMarketEvent(me *MarketEvent) error {
	return r.db.Create(me).Error
}

// DeleteMarketEvent deletes the market event matching id from the database.
func (r *pricingRepository) DeleteMarketEvent(id string) error {
	return r.db.Where("id = ?", id).Delete(&MarketEvent{}).Error
}

// FindKPISummaries returns monthly KPI summaries ordered by year desc and month asc,
// filtered to year when year > 0.
func (r *pricingRepository) FindKPISummaries(year int) ([]MonthlyKPISummary, error) {
	var list []MonthlyKPISummary
	q := r.db.Model(&MonthlyKPISummary{})
	if year > 0 {
		q = q.Where("year = ?", year)
	}
	err := q.Order("year DESC, month ASC").Find(&list).Error
	return list, err
}

// SaveKPISummary inserts or updates the provided monthly KPI summary record.
func (r *pricingRepository) SaveKPISummary(kpi *MonthlyKPISummary) error {
	return r.db.Save(kpi).Error
}
