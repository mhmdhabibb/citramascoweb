package payment_method

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type PaymentMethodService interface {
	GetAll(activeOnly bool, category, search string) ([]PaymentMethod, error)
	GetById(id string) (*PaymentMethod, error)
	Create(req *CreatePaymentMethodRequest) (*PaymentMethod, error)
	Update(id string, req *UpdatePaymentMethodRequest) (*PaymentMethod, error)
	UpdateStatus(id string, isActive bool) (*PaymentMethod, error)
	Delete(id string) error
}

type paymentMethodService struct {
	repo PaymentMethodRepository
}

// NewPaymentMethodService constructs a PaymentMethodService backed by the given repository.
func NewPaymentMethodService(repo PaymentMethodRepository) PaymentMethodService {
	return &paymentMethodService{repo: repo}
}

// validateSurcharge normalizes surchargeType (defaulting empty to "none"), verifies it is one
// of "none", "percentage", or "fixed", and ensures surchargeValue is non-negative.
func validateSurcharge(surchargeType string, surchargeValue float64) (string, error) {
	st := strings.ToLower(strings.TrimSpace(surchargeType))
	if st == "" {
		st = "none"
	}
	switch st {
	case "none", "percentage", "fixed":
	default:
		return "", fmt.Errorf("invalid surcharge_type '%s': must be none, percentage, or fixed", surchargeType)
	}
	if surchargeValue < 0 {
		return "", errors.New("surcharge_value must not be negative")
	}
	return st, nil
}

// GetAll returns payment methods filtered by activeOnly and trimmed category and search values.
func (s *paymentMethodService) GetAll(activeOnly bool, category, search string) ([]PaymentMethod, error) {
	return s.repo.FindAll(activeOnly, strings.TrimSpace(category), strings.TrimSpace(search))
}

// GetById returns the payment method matching id.
func (s *paymentMethodService) GetById(id string) (*PaymentMethod, error) {
	return s.repo.FindById(id)
}

// Create normalizes and validates req (requiring code and name, rejecting duplicate codes, and
// validating surcharge rules), applies defaults for optional fields, and persists the new record.
func (s *paymentMethodService) Create(req *CreatePaymentMethodRequest) (*PaymentMethod, error) {
	code := strings.ToLower(strings.TrimSpace(req.Code))
	name := strings.TrimSpace(req.Name)
	if code == "" {
		return nil, errors.New("code is required")
	}
	if name == "" {
		return nil, errors.New("name is required")
	}

	if existing, err := s.repo.FindByCode(code); err == nil && existing != nil {
		return nil, fmt.Errorf("payment method code '%s' already exists", code)
	}

	surchargeType, err := validateSurcharge(req.SurchargeType, req.SurchargeValue)
	if err != nil {
		return nil, err
	}

	category := strings.ToLower(strings.TrimSpace(req.Category))
	if category == "" {
		category = "cash"
	}
	accountCode := strings.TrimSpace(req.AccountCode)
	if accountCode == "" {
		accountCode = "1-100"
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	requiresRef := false
	if req.RequiresRef != nil {
		requiresRef = *req.RequiresRef
	}
	sortOrder := 0
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}

	now := time.Now()
	m := &PaymentMethod{
		Id:             uuid.New().String(),
		Code:           code,
		Name:           name,
		Category:       category,
		SurchargeType:  surchargeType,
		SurchargeValue: req.SurchargeValue,
		AccountCode:    accountCode,
		Description:    strings.TrimSpace(req.Description),
		Icon:           strings.TrimSpace(req.Icon),
		IsActive:       isActive,
		RequiresRef:    requiresRef,
		SortOrder:      sortOrder,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.Create(m); err != nil {
		return nil, err
	}
	return m, nil
}

// Update fetches the existing payment method, checks code uniqueness when changed, re-validates
// surcharge settings, applies provided partial fields, and persists the updated record.
func (s *paymentMethodService) Update(id string, req *UpdatePaymentMethodRequest) (*PaymentMethod, error) {
	m, err := s.repo.FindById(id)
	if err != nil {
		return nil, err
	}

	if code := strings.ToLower(strings.TrimSpace(req.Code)); code != "" && code != m.Code {
		if existing, err := s.repo.FindByCode(code); err == nil && existing != nil && existing.Id != id {
			return nil, fmt.Errorf("payment method code '%s' already exists", code)
		}
		m.Code = code
	}
	if name := strings.TrimSpace(req.Name); name != "" {
		m.Name = name
	}
	if cat := strings.ToLower(strings.TrimSpace(req.Category)); cat != "" {
		m.Category = cat
	}

	surchargeType := m.SurchargeType
	if req.SurchargeType != "" {
		surchargeType = req.SurchargeType
	}
	surchargeValue := m.SurchargeValue
	if req.SurchargeValue != nil {
		surchargeValue = *req.SurchargeValue
	}
	validatedType, err := validateSurcharge(surchargeType, surchargeValue)
	if err != nil {
		return nil, err
	}
	m.SurchargeType = validatedType
	m.SurchargeValue = surchargeValue

	if ac := strings.TrimSpace(req.AccountCode); ac != "" {
		m.AccountCode = ac
	}
	if req.Description != nil {
		m.Description = strings.TrimSpace(*req.Description)
	}
	if req.Icon != nil {
		m.Icon = strings.TrimSpace(*req.Icon)
	}
	if req.IsActive != nil {
		m.IsActive = *req.IsActive
	}
	if req.RequiresRef != nil {
		m.RequiresRef = *req.RequiresRef
	}
	if req.SortOrder != nil {
		m.SortOrder = *req.SortOrder
	}
	m.UpdatedAt = time.Now()

	if err := s.repo.Update(m); err != nil {
		return nil, err
	}
	return m, nil
}

// UpdateStatus verifies the payment method exists, toggles its active flag, and returns the updated record.
func (s *paymentMethodService) UpdateStatus(id string, isActive bool) (*PaymentMethod, error) {
	if _, err := s.repo.FindById(id); err != nil {
		return nil, err
	}
	if err := s.repo.UpdateStatus(id, isActive); err != nil {
		return nil, err
	}
	return s.repo.FindById(id)
}

// Delete verifies the payment method exists and removes it via the repository.
func (s *paymentMethodService) Delete(id string) error {
	if _, err := s.repo.FindById(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}
