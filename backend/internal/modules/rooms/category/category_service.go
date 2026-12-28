package category

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/pkg/utils"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
)

type categoryService struct {
	categoryRepo CategoryRepositoryInterface
}

// NewCategoryService creates a categoryService backed by categoryRepo.
func NewCategoryService(categoryRepo CategoryRepositoryInterface) *categoryService {
	return &categoryService{categoryRepo: categoryRepo}
}

func (s *categoryService) enrichWithReservationCounts(categories []Category) {
	counts, err := s.categoryRepo.GetReservationCountsByCategory()
	if err != nil || len(counts) == 0 {
		return
	}
	for i := range categories {
		categories[i].ReservationCount = counts[categories[i].Id]
	}
}

func (s *categoryService) enrichSingleCategory(cat *Category) {
	if cat == nil {
		return
	}
	counts, err := s.categoryRepo.GetReservationCountsByCategory()
	if err != nil || len(counts) == 0 {
		return
	}
	cat.ReservationCount = counts[cat.Id]
}

// FindById returns the category matching id, or an error if not found.
func (s *categoryService) FindById(id string) (*Category, error) {
	category, err := s.categoryRepo.GetById(id)

	if err != nil {
		return nil, err
	}

	s.enrichSingleCategory(category)
	return category, nil
}

// FindAll returns all categories enriched with reservation_count.
func (s *categoryService) FindAll() ([]Category, error) {
	categories, err := s.categoryRepo.GetAll()

	if err != nil {
		return nil, err
	}

	s.enrichWithReservationCounts(categories)
	return categories, nil
}

// FindPopular returns all categories sorted by reservation_count descending.
func (s *categoryService) FindPopular() ([]Category, error) {
	categories, err := s.FindAll()
	if err != nil {
		return nil, err
	}
	sort.SliceStable(categories, func(i, j int) bool {
		if categories[i].ReservationCount != categories[j].ReservationCount {
			return categories[i].ReservationCount > categories[j].ReservationCount
		}
		return categories[i].Name < categories[j].Name
	})
	return categories, nil
}

// FindBySlug returns the category matching slug, or an error if not found.
func (s *categoryService) FindBySlug(slug string) (*Category, error) {
	category, err := s.categoryRepo.GetBySlug(slug)

	if err != nil {
		return nil, err
	}

	s.enrichSingleCategory(category)
	return category, nil
}

// Create constructs a new Category with a generated UUID, slug derived from
// req.Name, and room size (m²), then persists it via the repository.
func (s *categoryService) Create(req *dto.CreateCategoryRequest) error {
	if req.Size < 0 {
		return errors.New("size cannot be negative")
	}

	now := time.Now()
	category := &Category{
		Id:        uuid.New().String(),
		Name:      req.Name,
		Slug:      utils.Slugify(req.Name),
		Size:      req.Size,
		CreatedAt: now,
		IsDeleted: false,
	}

	err := s.categoryRepo.Store(category)
	if err != nil {
		return err
	}

	return nil
}

// Update loads the category matching id, updates its name, slug, and room size (m²)
// from req, and saves the changes via the repository.
func (s *categoryService) Update(id string, req *dto.UpdateCategoryRequest) error {
	if req.Size < 0 {
		return errors.New("size cannot be negative")
	}

	category, err := s.categoryRepo.GetById(id)
	if err != nil {
		return err
	}

	category.Name = req.Name
	category.Slug = utils.Slugify(req.Name)
	category.Size = req.Size
	category.UpdatedAt = time.Now()

	err = s.categoryRepo.Update(id, category)
	if err != nil {
		return err
	}

	return nil

}

// Delete removes the category matching id via the repository.
func (s *categoryService) Delete(id string) error {
	err := s.categoryRepo.Delete(id)

	if err != nil {
		return err
	}

	return nil
}
