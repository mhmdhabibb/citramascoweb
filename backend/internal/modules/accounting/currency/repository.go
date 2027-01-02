package currency

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

type Repository interface {
	List(filter CurrencyFilter) ([]Currency, error)
	GetById(id string) (*Currency, error)
	GetByCode(code string) (*Currency, error)
	GetBaseCurrency() (*Currency, error)
	Create(c *Currency) error
	Update(c *Currency) error
	Delete(id string) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) List(filter CurrencyFilter) ([]Currency, error) {
	var list []Currency
	q := r.db.Model(&Currency{})
	if filter.ActiveOnly {
		q = q.Where("is_active = ?", true)
	}
	if s := strings.TrimSpace(filter.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(code) LIKE ? OR LOWER(name) LIKE ?", like, like)
	}
	err := q.Order("is_base DESC, code ASC").Find(&list).Error
	return list, err
}

func (r *repository) GetById(id string) (*Currency, error) {
	var c Currency
	if err := r.db.Where("id = ?", id).First(&c).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("currency not found")
		}
		return nil, err
	}
	return &c, nil
}

func (r *repository) GetByCode(code string) (*Currency, error) {
	var c Currency
	if err := r.db.Where("UPPER(code) = ?", strings.ToUpper(strings.TrimSpace(code))).First(&c).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *repository) GetBaseCurrency() (*Currency, error) {
	var c Currency
	if err := r.db.Where("is_base = ?", true).First(&c).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *repository) Create(c *Currency) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if c.IsBase {
			if err := tx.Model(&Currency{}).Where("is_base = ?", true).Update("is_base", false).Error; err != nil {
				return err
			}
		}
		return tx.Create(c).Error
	})
}

func (r *repository) Update(c *Currency) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if c.IsBase {
			if err := tx.Model(&Currency{}).Where("is_base = ? AND id <> ?", true, c.Id).Update("is_base", false).Error; err != nil {
				return err
			}
		}
		return tx.Save(c).Error
	})
}

func (r *repository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&Currency{}).Error
}
