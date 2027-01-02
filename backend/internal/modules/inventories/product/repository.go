package product

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

type Repository interface {
	// Product Categories
	ListCategories(filter CategoryFilter) ([]ProductCategory, error)
	GetCategoryById(id string) (*ProductCategory, error)
	GetCategoryByInitial(initial string) (*ProductCategory, error)
	GetCategoryBySlug(slug string) (*ProductCategory, error)
	CreateCategory(cat *ProductCategory) error
	UpdateCategory(cat *ProductCategory) error
	DeleteCategory(id string) error
	CountProductsByCategory(categoryId string) (int64, error)
	GetProductCountsByCategory() (map[string]int64, error)

	// Product Units (Satuan)
	ListUnits(filter UnitFilter) ([]ProductUnit, error)
	GetUnitById(id string) (*ProductUnit, error)
	GetUnitByCode(code string) (*ProductUnit, error)
	CreateUnit(u *ProductUnit) error
	UpdateUnit(u *ProductUnit) error
	DeleteUnit(id string) error
	CountProductsByUnit(unitId string) (int64, error)
	GetProductCountsByUnit() (map[string]int64, error)

	// Products
	ListProducts(filter ProductFilter) ([]Product, int64, error)
	GetProductById(id string) (*Product, error)
	GetProductByCode(code string) (*Product, error)
	CountProductsByCodePrefix(prefix string) (int64, error)
	CreateProduct(prod *Product) error
	UpdateProduct(prod *Product) error
	DeleteProduct(id string) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

// --- Categories ---

func (r *repository) ListCategories(filter CategoryFilter) ([]ProductCategory, error) {
	var list []ProductCategory
	q := r.db.Model(&ProductCategory{})
	if filter.ActiveOnly {
		q = q.Where("is_active = ?", true)
	}
	if s := strings.TrimSpace(filter.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(initial) LIKE ? OR LOWER(description) LIKE ?", like, like, like)
	}
	err := q.Order("initial ASC, name ASC").Find(&list).Error
	return list, err
}

func (r *repository) GetCategoryById(id string) (*ProductCategory, error) {
	var cat ProductCategory
	if err := r.db.Where("id = ?", id).First(&cat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product category not found")
		}
		return nil, err
	}
	return &cat, nil
}

func (r *repository) GetCategoryByInitial(initial string) (*ProductCategory, error) {
	var cat ProductCategory
	if err := r.db.Where("UPPER(initial) = ?", strings.ToUpper(strings.TrimSpace(initial))).First(&cat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &cat, nil
}

func (r *repository) GetCategoryBySlug(slug string) (*ProductCategory, error) {
	var cat ProductCategory
	if err := r.db.Where("LOWER(slug) = ?", strings.ToLower(strings.TrimSpace(slug))).First(&cat).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &cat, nil
}

func (r *repository) CreateCategory(cat *ProductCategory) error {
	return r.db.Create(cat).Error
}

func (r *repository) UpdateCategory(cat *ProductCategory) error {
	return r.db.Save(cat).Error
}

func (r *repository) DeleteCategory(id string) error {
	return r.db.Where("id = ?", id).Delete(&ProductCategory{}).Error
}

func (r *repository) CountProductsByCategory(categoryId string) (int64, error) {
	var count int64
	err := r.db.Model(&Product{}).Where("category_id = ?", categoryId).Count(&count).Error
	return count, err
}

func (r *repository) GetProductCountsByCategory() (map[string]int64, error) {
	type countRow struct {
		CategoryId string `gorm:"column:category_id"`
		Total      int64  `gorm:"column:total"`
	}
	var rows []countRow
	err := r.db.Model(&Product{}).
		Select("category_id, COUNT(*) AS total").
		Group("category_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rows))
	for _, row := range rows {
		out[row.CategoryId] = row.Total
	}
	return out, nil
}

// --- Product Units (Satuan) ---

func (r *repository) ListUnits(filter UnitFilter) ([]ProductUnit, error) {
	var list []ProductUnit
	q := r.db.Model(&ProductUnit{})
	if filter.ActiveOnly {
		q = q.Where("is_active = ?", true)
	}
	if s := strings.TrimSpace(filter.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(code) LIKE ? OR LOWER(description) LIKE ?", like, like, like)
	}
	err := q.Order("code ASC, name ASC").Find(&list).Error
	return list, err
}

func (r *repository) GetUnitById(id string) (*ProductUnit, error) {
	var u ProductUnit
	if err := r.db.Where("id = ?", id).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product unit not found")
		}
		return nil, err
	}
	return &u, nil
}

func (r *repository) GetUnitByCode(code string) (*ProductUnit, error) {
	var u ProductUnit
	if err := r.db.Where("UPPER(code) = ?", strings.ToUpper(strings.TrimSpace(code))).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *repository) CreateUnit(u *ProductUnit) error {
	return r.db.Create(u).Error
}

func (r *repository) UpdateUnit(u *ProductUnit) error {
	return r.db.Save(u).Error
}

func (r *repository) DeleteUnit(id string) error {
	return r.db.Where("id = ?", id).Delete(&ProductUnit{}).Error
}

func (r *repository) CountProductsByUnit(unitId string) (int64, error) {
	var count int64
	err := r.db.Model(&Product{}).Where("unit_id = ?", unitId).Count(&count).Error
	return count, err
}

func (r *repository) GetProductCountsByUnit() (map[string]int64, error) {
	type countRow struct {
		UnitId string `gorm:"column:unit_id"`
		Total  int64  `gorm:"column:total"`
	}
	var rows []countRow
	err := r.db.Model(&Product{}).
		Select("unit_id, COUNT(*) AS total").
		Where("unit_id IS NOT NULL AND unit_id <> ''").
		Group("unit_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rows))
	for _, row := range rows {
		out[row.UnitId] = row.Total
	}
	return out, nil
}

// --- Products ---

func (r *repository) ListProducts(filter ProductFilter) ([]Product, int64, error) {
	q := r.db.Model(&Product{}).Preload("Category").Preload("UnitRef")
	if filter.ActiveOnly {
		q = q.Where("products.is_active = ?", true)
	}
	if cid := strings.TrimSpace(filter.CategoryId); cid != "" {
		q = q.Where("products.category_id = ?", cid)
	}
	if initCode := strings.ToUpper(strings.TrimSpace(filter.CategoryInitial)); initCode != "" {
		q = q.Joins("JOIN product_categories pc ON pc.id = products.category_id AND pc.deleted_at IS NULL").
			Where("UPPER(pc.initial) = ?", initCode)
	}
	if s := strings.TrimSpace(filter.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(products.name) LIKE ? OR LOWER(products.code) LIKE ? OR LOWER(products.description) LIKE ?", like, like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := (page - 1) * limit

	var items []Product
	if err := q.Order("products.name ASC").Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *repository) GetProductById(id string) (*Product, error) {
	var p Product
	if err := r.db.Preload("Category").Preload("UnitRef").Where("id = ?", id).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}
	return &p, nil
}

func (r *repository) GetProductByCode(code string) (*Product, error) {
	var p Product
	if err := r.db.Where("UPPER(code) = ?", strings.ToUpper(strings.TrimSpace(code))).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *repository) CountProductsByCodePrefix(prefix string) (int64, error) {
	var count int64
	err := r.db.Unscoped().Model(&Product{}).
		Where("UPPER(code) LIKE ?", strings.ToUpper(prefix)+"-%").
		Count(&count).Error
	return count, err
}

func (r *repository) CreateProduct(prod *Product) error {
	return r.db.Omit("Category", "UnitRef").Create(prod).Error
}

func (r *repository) UpdateProduct(prod *Product) error {
	return r.db.Omit("Category", "UnitRef").Save(prod).Error
}

func (r *repository) DeleteProduct(id string) error {
	return r.db.Where("id = ?", id).Delete(&Product{}).Error
}
