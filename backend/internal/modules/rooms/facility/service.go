package facility

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type FacilityService interface {
	GetAllFacilities() ([]Facility, error)
	GetFacilityById(id string) (*Facility, error)
	CreateFacility(req *CreateFacilityRequest) (*Facility, error)
	UpdateFacility(id string, req *UpdateFacilityRequest) (*Facility, error)
	DeleteFacility(id string) error

	GetFacilitiesByRoomType(roomTypeId string) ([]Facility, error)
	SyncRoomTypeFacilities(roomTypeId string, req *AssignFacilitiesRequest) error

	GetImagesByRoomType(roomTypeId string) ([]RoomTypeImage, error)
	CreateRoomTypeImage(roomTypeId string, req *CreateRoomTypeImageRequest) (*RoomTypeImage, error)
	DeleteRoomTypeImage(id string) error
	SetPrimaryImage(roomTypeId, imageId string) error
}

type facilityService struct {
	repo FacilityRepository
}

// NewFacilityService creates a new FacilityService backed by the provided FacilityRepository.
func NewFacilityService(repo FacilityRepository) FacilityService {
	return &facilityService{repo: repo}
}

// GetAllFacilities returns all facilities from the repository.
func (s *facilityService) GetAllFacilities() ([]Facility, error) {
	return s.repo.FindAllFacilities()
}

// GetFacilityById returns the facility with matching id from the repository.
func (s *facilityService) GetFacilityById(id string) (*Facility, error) {
	return s.repo.FindFacilityById(id)
}

// CreateFacility validates that req.Name is non-empty, generates a UUID, persists the
// new Facility, and returns it.
func (s *facilityService) CreateFacility(req *CreateFacilityRequest) (*Facility, error) {
	if req.Name == "" {
		return nil, errors.New("name is required")
	}
	entity := &Facility{
		Id:        uuid.New().String(),
		Name:      req.Name,
		Icon:      req.Icon,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repo.CreateFacility(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// UpdateFacility loads the facility by id, updates its non-empty name/icon fields
// and updated_at timestamp, saves it, and returns the updated entity.
func (s *facilityService) UpdateFacility(id string, req *UpdateFacilityRequest) (*Facility, error) {
	entity, err := s.repo.FindFacilityById(id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		entity.Name = req.Name
	}
	if req.Icon != "" {
		entity.Icon = req.Icon
	}
	entity.UpdatedAt = time.Now()
	if err := s.repo.UpdateFacility(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

// DeleteFacility deletes the facility identified by id.
func (s *facilityService) DeleteFacility(id string) error {
	return s.repo.DeleteFacility(id)
}

// GetFacilitiesByRoomType returns all facilities assigned to roomTypeId.
func (s *facilityService) GetFacilitiesByRoomType(roomTypeId string) ([]Facility, error) {
	return s.repo.GetFacilitiesByRoomTypeId(roomTypeId)
}

// SyncRoomTypeFacilities replaces the facilities assigned to roomTypeId with req.FacilityIds.
func (s *facilityService) SyncRoomTypeFacilities(roomTypeId string, req *AssignFacilitiesRequest) error {
	return s.repo.SyncRoomTypeFacilities(roomTypeId, req.FacilityIds)
}

// GetImagesByRoomType returns all images associated with roomTypeId.
func (s *facilityService) GetImagesByRoomType(roomTypeId string) ([]RoomTypeImage, error) {
	return s.repo.GetImagesByRoomTypeId(roomTypeId)
}

// CreateRoomTypeImage validates that req.ImageUrl is non-empty, generates a UUID, persists
// the new RoomTypeImage for roomTypeId, and returns it.
func (s *facilityService) CreateRoomTypeImage(roomTypeId string, req *CreateRoomTypeImageRequest) (*RoomTypeImage, error) {
	if req.ImageUrl == "" {
		return nil, errors.New("image_url is required")
	}
	img := &RoomTypeImage{
		Id:         uuid.New().String(),
		RoomTypeId: roomTypeId,
		ImageUrl:   req.ImageUrl,
		IsPrimary:  req.IsPrimary,
		SortOrder:  req.SortOrder,
		CreatedAt:  time.Now(),
	}
	if err := s.repo.CreateRoomTypeImage(img); err != nil {
		return nil, err
	}
	return img, nil
}

// DeleteRoomTypeImage deletes the room type image identified by id.
func (s *facilityService) DeleteRoomTypeImage(id string) error {
	return s.repo.DeleteRoomTypeImage(id)
}

// SetPrimaryImage marks imageId as the primary image for roomTypeId.
func (s *facilityService) SetPrimaryImage(roomTypeId, imageId string) error {
	return s.repo.SetPrimaryImage(roomTypeId, imageId)
}
