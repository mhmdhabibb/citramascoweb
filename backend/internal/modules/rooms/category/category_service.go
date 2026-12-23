package category

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/pkg/utils"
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

// FindById returns the category matching id, or an error if not found.
func (s *categoryService) FindById(id string) (*Category, error) {
	category, err := s.categoryRepo.GetById(id)

	if err != nil {
		return nil, err
	}

	return category, nil
}

// FindAll returns all categories from the repository.
func (s *categoryService) FindAll() ([]Category, error) {
	categories, err := s.categoryRepo.GetAll()

	if err != nil {
		return nil, err
	}

	return categories, nil
}

// FindBySlug returns the category matching slug, or an error if not found.
func (s *categoryService) FindBySlug(slug string) (*Category, error) {
	category, err := s.categoryRepo.GetBySlug(slug)

	if err != nil {
		return nil, err
	}

	return category, nil
}

// Create constructs a new Category with a generated UUID and slug derived from
// req.Name, then persists it via the repository.
func (s *categoryService) Create(req *dto.CreateCategoryRequest) error {

	now := time.Now()
	category := &Category{
		Id:        uuid.New().String(),
		Name:      req.Name,
		Slug:      utils.Slugify(req.Name),
		CreatedAt: now,
		IsDeleted: false,
	}

	err := s.categoryRepo.Store(category)
	if err != nil {
		return err
	}

	return nil
}

// Update loads the category matching id, updates its name and slug from req,
// and saves the changes via the repository.
func (s *categoryService) Update(id string, req *dto.UpdateCategoryRequest) error {

	category, err := s.categoryRepo.GetById(id)
	if err != nil {
		return err
	}

	category.Name = req.Name
	category.Slug = utils.Slugify(req.Name)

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
