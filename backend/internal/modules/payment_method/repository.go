package payment_method

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type PaymentMethodRepository interface {
	FindAll(activeOnly bool, category, search string) ([]PaymentMethod, error)
	FindById(id string) (*PaymentMethod, error)
	FindByCode(code string) (*PaymentMethod, error)
	Create(m *PaymentMethod) error
	Update(m *PaymentMethod) error
	UpdateStatus(id string, isActive bool) error
	Delete(id string) error
}

type paymentMethodRepository struct {
	db *gorm.DB
}

func NewPaymentMethodRepository(db *gorm.DB) PaymentMethodRepository {
	return &paymentMethodRepository{db: db}
}

func (r *paymentMethodRepository) FindAll(activeOnly bool, category, search string) ([]PaymentMethod, error) {
	var list []PaymentMethod
	q := r.db.Model(&PaymentMethod{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	if category != "" {
		q = q.Where("LOWER(category) = LOWER(?)", category)
	}
	if search != "" {
		like := "%" + search + "%"
		q = q.Where("name ILIKE ? OR code ILIKE ? OR description ILIKE ?", like, like, like)
	}
	err := q.Order("sort_order ASC, name ASC").Find(&list).Error
	return list, err
}

func (r *paymentMethodRepository) FindById(id string) (*PaymentMethod, error) {
	var item PaymentMethod
	if err := r.db.Where("id = ?", id).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("payment method not found")
		}
		return nil, err
	}
	return &item, nil
}

func (r *paymentMethodRepository) FindByCode(code string) (*PaymentMethod, error) {
	var item PaymentMethod
	if err := r.db.Where("LOWER(code) = LOWER(?)", code).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("payment method not found")
		}
		return nil, err
	}
	return &item, nil
}

func (r *paymentMethodRepository) Create(m *PaymentMethod) error {
	return r.db.Create(m).Error
}

func (r *paymentMethodRepository) Update(m *PaymentMethod) error {
	return r.db.Save(m).Error
}

func (r *paymentMethodRepository) UpdateStatus(id string, isActive bool) error {
	return r.db.Model(&PaymentMethod{}).Where("id = ?", id).Updates(map[string]interface{}{
		"is_active":  isActive,
		"updated_at": time.Now(),
	}).Error
}

func (r *paymentMethodRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&PaymentMethod{}).Error
}
