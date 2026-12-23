package types

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type typeService struct {
	typeRepository TypeRepositoryInterface
}

// Slugify converts text to lowercase and replaces spaces with hyphens.
func Slugify(text string) string {
	text = strings.ToLower(text)
	text = strings.ReplaceAll(text, " ", "-")
	return text
}

// NewTypeService creates a typeService backed by typeRepository.
func NewTypeService(typeRepository TypeRepositoryInterface) *typeService {
	return &typeService{typeRepository: typeRepository}
}

// GetAll returns all room types from the repository.
func (s *typeService) GetAll() ([]Types, error) {
	types, err := s.typeRepository.GetAll()
	if err != nil {
		return nil, err
	}

	return types, nil
}

// GetById returns a single room type matching id.
func (s *typeService) GetById(id string) (*Types, error) {
	types, err := s.typeRepository.GetById(id)
	if err != nil {
		return nil, err
	}

	return types, nil
}

// Create validates that req.Name is non-empty, builds a Types entity with a
// generated UUID and slug, and persists it via the repository.
func (s *typeService) Create(req *dto.CreateTypesRequest) error {
	if req.Name == "" {
		return errors.New("Name is required!")
	}

	now := time.Now()
	types := &Types{
		Id:        uuid.New().String(),
		Name:      req.Name,
		Slug:      Slugify(req.Name),
		CreatedAt: now,
	}

	err := s.typeRepository.Create(types)

	if err != nil {
		return err
	}

	return nil
}

// Update loads the room type matching id, updates its name and slug from req,
// and saves the changes via the repository.
func (s *typeService) Update(id string, req *dto.UpdateTypesRequest) error {

	types, err := s.typeRepository.GetById(id)
	if err != nil {
		return err
	}

	types.Name = req.Name
	types.Slug = Slugify(req.Name)

	err = s.typeRepository.Update(id, types)
	if err != nil {
		return err
	}

	return nil

}

// Delete removes the room type matching id via the repository.
func (s *typeService) Delete(id string) error {
	err := s.typeRepository.Delete(id)

	if err != nil {
		return err
	}

	return nil
}

// Search returns room types whose names match query.
func (s *typeService) Search(query string) ([]Types, error) {

	types, err := s.typeRepository.Search(query)

	if err != nil {
		return nil, err
	}

	return types, nil

}

// ---------------------------------------------------------------------------
// BedType Service
// ---------------------------------------------------------------------------

// GetAllBedTypes returns all bed types from the repository.
func (s *typeService) GetAllBedTypes() ([]BedType, error) {
	return s.typeRepository.GetAllBedTypes()
}

// GetBedTypeById returns a single bed type matching id.
func (s *typeService) GetBedTypeById(id string) (*BedType, error) {
	return s.typeRepository.GetBedTypeById(id)
}

// CreateBedType validates req.Name, derives a slug if omitted, checks for
// duplicate slugs, defaults IsActive to true, and persists the new BedType.
func (s *typeService) CreateBedType(req *dto.CreateBedTypeRequest) error {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("name is required")
	}

	slug := req.Slug
	if slug == "" {
		slug = Slugify(name)
	}

	existing, _ := s.typeRepository.GetBedTypeBySlug(slug)
	if existing != nil && existing.Id != "" {
		return errors.New("bed type with this slug already exists")
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	bedType := &BedType{
		Id:        uuid.New().String(),
		Name:      name,
		Slug:      slug,
		IsActive:  isActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return s.typeRepository.CreateBedType(bedType)
}

// UpdateBedType loads the bed type by id, updates non-empty Name/Slug and
// optional IsActive fields, and persists the updated record.
func (s *typeService) UpdateBedType(id string, req *dto.UpdateBedTypeRequest) error {
	existing, err := s.typeRepository.GetBedTypeById(id)
	if err != nil {
		return errors.New("bed type not found")
	}

	if req.Name != "" {
		existing.Name = strings.TrimSpace(req.Name)
		if req.Slug == "" {
			existing.Slug = Slugify(existing.Name)
		}
	}

	if req.Slug != "" {
		existing.Slug = Slugify(req.Slug)
	}

	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}
	existing.UpdatedAt = time.Now()

	return s.typeRepository.UpdateBedType(id, existing)
}

// DeleteBedType verifies the bed type matching id exists before deleting it.
func (s *typeService) DeleteBedType(id string) error {
	_, err := s.typeRepository.GetBedTypeById(id)
	if err != nil {
		return errors.New("bed type not found")
	}
	return s.typeRepository.DeleteBedType(id)
}

// SeedDefaultBedTypes inserts the standard hotel bed types if they are not
// already present in the database.
func SeedDefaultBedTypes(db *gorm.DB) {
	defaults := []struct {
		Name string
		Slug string
	}{
		{Name: "Single Bed", Slug: "single-bed"},
		{Name: "Twin Bed", Slug: "twin-bed"},
		{Name: "Double Bed", Slug: "double-bed"},
		{Name: "Queen Bed", Slug: "queen-bed"},
		{Name: "King Bed", Slug: "king-bed"},
		{Name: "Super King Bed", Slug: "super-king-bed"},
	}

	for _, d := range defaults {
		var count int64
		db.Model(&BedType{}).Where("slug = ?", d.Slug).Count(&count)
		if count == 0 {
			db.Create(&BedType{
				Id:        uuid.New().String(),
				Name:      d.Name,
				Slug:      d.Slug,
				IsActive:  true,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			})
		}
	}
}
