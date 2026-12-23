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

// NewPaymentMethodRepository constructs a PaymentMethodRepository backed by the provided GORM database.
func NewPaymentMethodRepository(db *gorm.DB) PaymentMethodRepository {
	return &paymentMethodRepository{db: db}
}

// FindAll returns payment methods filtered by activeOnly, case-insensitive category, and
// case-insensitive substring search on name, code, or description, ordered by sort_order then name.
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

// FindById returns the payment method matching id, translating gorm.ErrRecordNotFound to
// a "payment method not found" error.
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

// FindByCode returns the payment method matching code case-insensitively, translating
// gorm.ErrRecordNotFound to a "payment method not found" error.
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

// Create inserts a new payment method record into the database.
func (r *paymentMethodRepository) Create(m *PaymentMethod) error {
	return r.db.Create(m).Error
}

// Update saves changes to an existing payment method record.
func (r *paymentMethodRepository) Update(m *PaymentMethod) error {
	return r.db.Save(m).Error
}

// UpdateStatus updates only is_active and updated_at for the payment method matching id.
func (r *paymentMethodRepository) UpdateStatus(id string, isActive bool) error {
	return r.db.Model(&PaymentMethod{}).Where("id = ?", id).Updates(map[string]interface{}{
		"is_active":  isActive,
		"updated_at": time.Now(),
	}).Error
}

// Delete soft-deletes the payment method matching id from the database.
func (r *paymentMethodRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&PaymentMethod{}).Error
}
