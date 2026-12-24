package rate

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// normalizeWindowType validates and normalizes window_type to "window" or "no_window".
func normalizeWindowType(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "window", "window room", "with window", "yes":
		return "window", nil
	case "no_window", "no window", "no-window", "non_window", "non-window", "non-window room", "without window", "no":
		return "no_window", nil
	case "":
		return "", errors.New("window_type is required ('window' or 'no_window')")
	default:
		return "", errors.New("window_type must be 'window' or 'no_window'")
	}
}

type rateService struct {
	roomRateRepository RateRepositoryInterface
}

type RateServiceInterface interface {
	FindAll() ([]RoomRate, error)
	Create(req *dto.CreateRoomRateRequest) error
	GetById(id string) (*RoomRate, error)
	Update(id string, req *dto.UpdateRoomRateRequest) error
	GetByStatus(status bool) ([]RoomRate, error)
	UpdateStatus(id string, isActive bool) error
	Delete(id string) error
}

// NewRateService creates a RateServiceInterface backed by roomRateRepo.
func NewRateService(roomRateRepo RateRepositoryInterface) RateServiceInterface {
	return &rateService{roomRateRepository: roomRateRepo}
}

// FindAll returns all room rates from the repository.
func (s *rateService) FindAll() ([]RoomRate, error) {
	roomrates, err := s.roomRateRepository.GetAll()
	if err != nil {
		return nil, err
	}

	return roomrates, nil
}

// Create validates required room options (category_id, type_id, window_type),
// checks that base, weekend, and prediction rates are non-negative and min <= max,
// constructs a RoomRate with a new UUID, and persists it.
func (s *rateService) Create(req *dto.CreateRoomRateRequest) error {
	categoryId := strings.TrimSpace(req.CategoryId)
	if categoryId == "" {
		return errors.New("category_id is required")
	}
	typeId := strings.TrimSpace(req.TypeId)
	if typeId == "" {
		return errors.New("type_id is required")
	}
	windowType, err := normalizeWindowType(req.WindowType)
	if err != nil {
		return err
	}
	if req.BaseRate < 0 || req.WeekendRate < 0 {
		return errors.New("base and weekend rates must not be negative")
	}
	if req.MinPredictionRate != nil && *req.MinPredictionRate < 0 {
		return errors.New("minimum prediction rate must not be negative")
	}
	if req.MaxPredictionRate != nil && *req.MaxPredictionRate < 0 {
		return errors.New("maximum prediction rate must not be negative")
	}
	if req.MinPredictionRate != nil && req.MaxPredictionRate != nil && *req.MinPredictionRate > *req.MaxPredictionRate {
		return errors.New("minimum prediction rate cannot exceed maximum prediction rate")
	}

	now := time.Now()
	isActive := false
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	roomrate := &RoomRate{
		Id:                uuid.New().String(),
		Name:              req.Name,
		CategoryId:        categoryId,
		TypeId:            typeId,
		WindowType:        windowType,
		BaseRate:          req.BaseRate,
		WeekendRate:       req.WeekendRate,
		MinPredictionRate: req.MinPredictionRate,
		MaxPredictionRate: req.MaxPredictionRate,
		IsActive:          isActive,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	err = s.roomRateRepository.Create(roomrate)
	if err != nil {
		return err
	}

	return nil

}

// GetById returns a single room rate matching id.
func (s *rateService) GetById(id string) (*RoomRate, error) {
	roomrates, err := s.roomRateRepository.GetById(id)
	if err != nil {
		return nil, err
	}

	return roomrates, nil
}

// Update loads the room rate by id, applies updates from req, validates
// rate bounds (non-negative and min <= max), and saves the updated record.
func (s *rateService) Update(id string, req *dto.UpdateRoomRateRequest) error {
	rates, err := s.roomRateRepository.GetById(id)
	if err != nil {
		return err
	}
	if req.Name != "" {
		rates.Name = req.Name
	}
	if strings.TrimSpace(req.CategoryId) != "" {
		rates.CategoryId = strings.TrimSpace(req.CategoryId)
	}
	if strings.TrimSpace(req.TypeId) != "" {
		rates.TypeId = strings.TrimSpace(req.TypeId)
	}
	if strings.TrimSpace(req.WindowType) != "" {
		windowType, err := normalizeWindowType(req.WindowType)
		if err != nil {
			return err
		}
		rates.WindowType = windowType
	}
	if req.BaseRate >= 0 {
		rates.BaseRate = req.BaseRate
	}
	if req.WeekendRate >= 0 {
		rates.WeekendRate = req.WeekendRate
	}
	if req.MinPredictionRate != nil {
		rates.MinPredictionRate = req.MinPredictionRate
	}
	if req.MaxPredictionRate != nil {
		rates.MaxPredictionRate = req.MaxPredictionRate
	}
	if req.IsActive != nil {
		rates.IsActive = *req.IsActive
	}
	if rates.BaseRate < 0 || rates.WeekendRate < 0 {
		return errors.New("base and weekend rates must not be negative")
	}
	if rates.MinPredictionRate != nil && *rates.MinPredictionRate < 0 {
		return errors.New("minimum prediction rate must not be negative")
	}
	if rates.MaxPredictionRate != nil && *rates.MaxPredictionRate < 0 {
		return errors.New("maximum prediction rate must not be negative")
	}
	if rates.MinPredictionRate != nil && rates.MaxPredictionRate != nil && *rates.MinPredictionRate > *rates.MaxPredictionRate {
		return errors.New("minimum prediction rate cannot exceed maximum prediction rate")
	}
	rates.UpdatedAt = time.Now()

	err = s.roomRateRepository.Update(rates, id)
	if err != nil {
		return err
	}

	return nil
}

// GetByStatus returns all room rates whose is_active flag matches status.
func (s *rateService) GetByStatus(status bool) ([]RoomRate, error) {
	return s.roomRateRepository.GetByStatus(status)
}

// UpdateStatus loads the room rate by id, sets IsActive and UpdatedAt, and persists it.
func (s *rateService) UpdateStatus(id string, isActive bool) error {
	rates, err := s.roomRateRepository.GetById(id)
	if err != nil {
		return err
	}
	rates.IsActive = isActive
	rates.UpdatedAt = time.Now()
	return s.roomRateRepository.Update(rates, id)
}

// Delete verifies the room rate matching id exists before deleting it.
func (s *rateService) Delete(id string) error {
	if _, err := s.roomRateRepository.GetById(id); err != nil {
		return err
	}
	return s.roomRateRepository.Delete(id)
}
