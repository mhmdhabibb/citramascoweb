package product

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

const (
	MaxInitialLength = 20
)

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

type Service interface {
	// Product Categories
	ListCategories(filter CategoryFilter) ([]ProductCategory, error)
	GetCategoryById(id string) (*ProductCategory, error)
	CreateCategory(req *CreateCategoryRequest) (*ProductCategory, error)
	UpdateCategory(id string, req *UpdateCategoryRequest) (*ProductCategory, error)
	DeleteCategory(id string) error

	// Product Units (Satuan)
	ListUnits(filter UnitFilter) ([]ProductUnit, error)
	GetUnitById(id string) (*ProductUnit, error)
	CreateUnit(req *CreateUnitRequest) (*ProductUnit, error)
	UpdateUnit(id string, req *UpdateUnitRequest) (*ProductUnit, error)
	DeleteUnit(id string) error

	// Products
	ListProducts(filter ProductFilter) (*ProductListResponse, error)
	GetProductById(id string) (*Product, error)
	CreateProduct(req *CreateProductRequest) (*Product, error)
	UpdateProduct(id string, req *UpdateProductRequest) (*Product, error)
	DeleteProduct(id string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func slugify(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = nonSlugChars.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// normalizeInitial keeps uppercase letters, digits, and hyphens (max 20 chars).
func normalizeInitial(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(raw)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' {
			b.WriteRune(r)
		}
		if b.Len() >= MaxInitialLength {
			break
		}
	}
	return strings.Trim(b.String(), "-")
}

// generateInitialFromName derives a short initial (e.g. "Guest Supplies" -> "GS", "Linen" -> "LIN").
func generateInitialFromName(name string) string {
	words := strings.Fields(strings.ToUpper(strings.TrimSpace(name)))
	if len(words) == 0 {
		return "CAT"
	}
	var b strings.Builder
	if len(words) == 1 {
		for _, r := range words[0] {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			}
			if b.Len() >= 3 {
				break
			}
		}
	} else {
		for _, w := range words {
			for _, r := range w {
				if unicode.IsLetter(r) || unicode.IsDigit(r) {
					b.WriteRune(r)
					break
				}
			}
			if b.Len() >= 6 {
				break
			}
		}
	}
	res := b.String()
	if res == "" {
		return "CAT"
	}
	return res
}

// --- Product Categories ---

func (s *service) ListCategories(filter CategoryFilter) ([]ProductCategory, error) {
	list, err := s.repo.ListCategories(filter)
	if err != nil {
		return nil, err
	}
	counts, err := s.repo.GetProductCountsByCategory()
	if err == nil {
		for i := range list {
			list[i].ProductCount = counts[list[i].Id]
		}
	}
	return list, nil
}

func (s *service) GetCategoryById(id string) (*ProductCategory, error) {
	cat, err := s.repo.GetCategoryById(id)
	if err != nil {
		return nil, err
	}
	if cnt, err := s.repo.CountProductsByCategory(cat.Id); err == nil {
		cat.ProductCount = cnt
	}
	return cat, nil
}

func (s *service) CreateCategory(req *CreateCategoryRequest) (*ProductCategory, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("name is required")
	}

	initial := normalizeInitial(req.Initial)
	if initial == "" {
		initial = generateInitialFromName(name)
	}
	if existing, err := s.repo.GetCategoryByInitial(initial); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, fmt.Errorf("category initial '%s' is already used by '%s'", initial, existing.Name)
	}

	slug := slugify(name)
	if slug == "" {
		slug = strings.ToLower(initial)
	}
	if existingSlug, err := s.repo.GetCategoryBySlug(slug); err == nil && existingSlug != nil {
		slug = slug + "-" + strings.ToLower(initial)
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	now := time.Now()
	cat := &ProductCategory{
		Id:          uuid.NewString(),
		Name:        name,
		Initial:     initial,
		Slug:        slug,
		Description: strings.TrimSpace(req.Description),
		IsActive:    isActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateCategory(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *service) UpdateCategory(id string, req *UpdateCategoryRequest) (*ProductCategory, error) {
	cat, err := s.repo.GetCategoryById(id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("name cannot be empty")
		}
		cat.Name = name
		nextSlug := slugify(name)
		if nextSlug != "" && nextSlug != cat.Slug {
			if existing, err := s.repo.GetCategoryBySlug(nextSlug); err == nil && existing != nil && existing.Id != cat.Id {
				nextSlug = nextSlug + "-" + strings.ToLower(cat.Initial)
			}
			cat.Slug = nextSlug
		}
	}

	if req.Initial != nil {
		initial := normalizeInitial(*req.Initial)
		if initial == "" {
			return nil, errors.New("initial cannot be empty")
		}
		if !strings.EqualFold(initial, cat.Initial) {
			if existing, err := s.repo.GetCategoryByInitial(initial); err != nil {
				return nil, err
			} else if existing != nil && existing.Id != cat.Id {
				return nil, fmt.Errorf("category initial '%s' is already used by '%s'", initial, existing.Name)
			}
			cat.Initial = initial
		}
	}

	if req.Description != nil {
		cat.Description = strings.TrimSpace(*req.Description)
	}
	if req.IsActive != nil {
		cat.IsActive = *req.IsActive
	}
	cat.UpdatedAt = time.Now()
	if err := s.repo.UpdateCategory(cat); err != nil {
		return nil, err
	}
	return s.GetCategoryById(cat.Id)
}

func (s *service) DeleteCategory(id string) error {
	if _, err := s.repo.GetCategoryById(id); err != nil {
		return err
	}
	count, err := s.repo.CountProductsByCategory(id)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("cannot delete category: still used by %d product(s)", count)
	}
	return s.repo.DeleteCategory(id)
}

// --- Product Units (Satuan) ---

func (s *service) ListUnits(filter UnitFilter) ([]ProductUnit, error) {
	list, err := s.repo.ListUnits(filter)
	if err != nil {
		return nil, err
	}
	if counts, err := s.repo.GetProductCountsByUnit(); err == nil {
		for i := range list {
			list[i].ProductCount = counts[list[i].Id]
		}
	}
	return list, nil
}

func (s *service) GetUnitById(id string) (*ProductUnit, error) {
	u, err := s.repo.GetUnitById(id)
	if err != nil {
		return nil, err
	}
	if cnt, err := s.repo.CountProductsByUnit(u.Id); err == nil {
		u.ProductCount = cnt
	}
	return u, nil
}

func (s *service) CreateUnit(req *CreateUnitRequest) (*ProductUnit, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("name is required")
	}
	code := normalizeInitial(req.Code)
	if code == "" {
		code = generateInitialFromName(name)
	}
	if existing, err := s.repo.GetUnitByCode(code); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, fmt.Errorf("unit code '%s' is already used by '%s'", code, existing.Name)
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	now := time.Now()
	u := &ProductUnit{
		Id:          uuid.NewString(),
		Name:        name,
		Code:        code,
		Description: strings.TrimSpace(req.Description),
		IsActive:    isActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateUnit(u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *service) UpdateUnit(id string, req *UpdateUnitRequest) (*ProductUnit, error) {
	u, err := s.repo.GetUnitById(id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("name cannot be empty")
		}
		u.Name = name
	}
	if req.Code != nil {
		code := normalizeInitial(*req.Code)
		if code == "" {
			return nil, errors.New("code cannot be empty")
		}
		if !strings.EqualFold(code, u.Code) {
			if existing, err := s.repo.GetUnitByCode(code); err != nil {
				return nil, err
			} else if existing != nil && existing.Id != u.Id {
				return nil, fmt.Errorf("unit code '%s' is already used by '%s'", code, existing.Name)
			}
			u.Code = code
		}
	}
	if req.Description != nil {
		u.Description = strings.TrimSpace(*req.Description)
	}
	if req.IsActive != nil {
		u.IsActive = *req.IsActive
	}
	u.UpdatedAt = time.Now()
	if err := s.repo.UpdateUnit(u); err != nil {
		return nil, err
	}
	return s.GetUnitById(u.Id)
}

func (s *service) DeleteUnit(id string) error {
	if _, err := s.repo.GetUnitById(id); err != nil {
		return err
	}
	count, err := s.repo.CountProductsByUnit(id)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("cannot delete unit: still used by %d product(s)", count)
	}
	return s.repo.DeleteUnit(id)
}

// --- Products ---

func (s *service) generateProductCode(categoryInitial string) string {
	prefix := normalizeInitial(categoryInitial)
	if prefix == "" {
		prefix = "PRD"
	}
	count, err := s.repo.CountProductsByCodePrefix(prefix)
	if err != nil {
		short := strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", ""))[:4]
		return fmt.Sprintf("%s-%s", prefix, short)
	}
	return fmt.Sprintf("%s-%03d", prefix, count+1)
}

func (s *service) ListProducts(filter ProductFilter) (*ProductListResponse, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 || filter.Limit > 200 {
		filter.Limit = 50
	}
	items, total, err := s.repo.ListProducts(filter)
	if err != nil {
		return nil, err
	}
	return &ProductListResponse{
		Items: items,
		Total: total,
		Page:  filter.Page,
		Limit: filter.Limit,
	}, nil
}

func (s *service) GetProductById(id string) (*Product, error) {
	return s.repo.GetProductById(id)
}

func (s *service) CreateProduct(req *CreateProductRequest) (*Product, error) {
	if req == nil {
		return nil, errors.New("request body is required")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("name is required")
	}
	categoryId := strings.TrimSpace(req.CategoryId)
	if categoryId == "" {
		return nil, errors.New("category_id is required")
	}
	cat, err := s.repo.GetCategoryById(categoryId)
	if err != nil {
		return nil, err
	}

	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if code == "" {
		code = s.generateProductCode(cat.Initial)
	}
	if existing, err := s.repo.GetProductByCode(code); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, fmt.Errorf("product code '%s' is already in use", code)
	}

	var unitId *string
	unitText := strings.TrimSpace(req.Unit)
	if req.UnitId != nil && strings.TrimSpace(*req.UnitId) != "" {
		uid := strings.TrimSpace(*req.UnitId)
		u, err := s.repo.GetUnitById(uid)
		if err != nil {
			return nil, err
		}
		unitId = &uid
		if unitText == "" {
			unitText = strings.ToLower(u.Code)
		}
	}
	if unitText == "" {
		unitText = "pcs"
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	now := time.Now()
	prod := &Product{
		Id:          uuid.NewString(),
		Code:        code,
		Name:        name,
		CategoryId:  cat.Id,
		UnitId:      unitId,
		Unit:        unitText,
		Description: strings.TrimSpace(req.Description),
		Image:       strings.TrimSpace(req.Image),
		IsActive:    isActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateProduct(prod); err != nil {
		return nil, err
	}
	return s.repo.GetProductById(prod.Id)
}

func (s *service) UpdateProduct(id string, req *UpdateProductRequest) (*Product, error) {
	prod, err := s.repo.GetProductById(id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, errors.New("request body is required")
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("name cannot be empty")
		}
		prod.Name = name
	}
	if req.CategoryId != nil {
		cid := strings.TrimSpace(*req.CategoryId)
		if cid == "" {
			return nil, errors.New("category_id cannot be empty")
		}
		if _, err := s.repo.GetCategoryById(cid); err != nil {
			return nil, err
		}
		prod.CategoryId = cid
	}
	if req.Code != nil {
		code := strings.ToUpper(strings.TrimSpace(*req.Code))
		if code == "" {
			return nil, errors.New("code cannot be empty")
		}
		if !strings.EqualFold(code, prod.Code) {
			if existing, err := s.repo.GetProductByCode(code); err != nil {
				return nil, err
			} else if existing != nil && existing.Id != prod.Id {
				return nil, fmt.Errorf("product code '%s' is already in use", code)
			}
			prod.Code = code
		}
	}
	if req.UnitId != nil {
		uid := strings.TrimSpace(*req.UnitId)
		if uid == "" {
			prod.UnitId = nil
		} else {
			u, err := s.repo.GetUnitById(uid)
			if err != nil {
				return nil, err
			}
			prod.UnitId = &uid
			if req.Unit == nil || strings.TrimSpace(*req.Unit) == "" {
				prod.Unit = strings.ToLower(u.Code)
			}
		}
	}
	if req.Unit != nil && strings.TrimSpace(*req.Unit) != "" {
		prod.Unit = strings.TrimSpace(*req.Unit)
	}
	if req.Description != nil {
		prod.Description = strings.TrimSpace(*req.Description)
	}
	if req.Image != nil {
		prod.Image = strings.TrimSpace(*req.Image)
	}
	if req.IsActive != nil {
		prod.IsActive = *req.IsActive
	}
	prod.UpdatedAt = time.Now()
	if err := s.repo.UpdateProduct(prod); err != nil {
		return nil, err
	}
	return s.repo.GetProductById(prod.Id)
}

func (s *service) DeleteProduct(id string) error {
	if _, err := s.repo.GetProductById(id); err != nil {
		return err
	}
	return s.repo.DeleteProduct(id)
}
