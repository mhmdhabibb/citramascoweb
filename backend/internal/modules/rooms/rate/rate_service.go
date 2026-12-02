package rate

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"time"

	"github.com/google/uuid"
)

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

func NewRateService(roomRateRepo RateRepositoryInterface) RateServiceInterface {
	return &rateService{roomRateRepository: roomRateRepo}
}

func (s *rateService) FindAll() ([]RoomRate, error) {
	roomrates, err := s.roomRateRepository.GetAll()
	if err != nil {
		return nil, err
	}

	return roomrates, nil
}

func (s *rateService) Create(req *dto.CreateRoomRateRequest) error {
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
		BaseRate:          req.BaseRate,
		WeekendRate:       req.WeekendRate,
		MinPredictionRate: req.MinPredictionRate,
		MaxPredictionRate: req.MaxPredictionRate,
		IsActive:          isActive,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	err := s.roomRateRepository.Create(roomrate)
	if err != nil {
		return err
	}

	return nil

}

func (s *rateService) GetById(id string) (*RoomRate, error) {
	roomrates, err := s.roomRateRepository.GetById(id)
	if err != nil {
		return nil, err
	}

	return roomrates, nil
}

func (s *rateService) Update(id string, req *dto.UpdateRoomRateRequest) error {
	rates, err := s.roomRateRepository.GetById(id)
	if err != nil {
		return err
	}
	if req.Name != "" {
		rates.Name = req.Name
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

func (s *rateService) GetByStatus(status bool) ([]RoomRate, error) {
	return s.roomRateRepository.GetByStatus(status)
}

func (s *rateService) UpdateStatus(id string, isActive bool) error {
	rates, err := s.roomRateRepository.GetById(id)
	if err != nil {
		return err
	}
	rates.IsActive = isActive
	rates.UpdatedAt = time.Now()
	return s.roomRateRepository.Update(rates, id)
}

func (s *rateService) Delete(id string) error {
	if _, err := s.roomRateRepository.GetById(id); err != nil {
		return err
	}
	return s.roomRateRepository.Delete(id)
}
