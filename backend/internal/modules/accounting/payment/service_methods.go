package payment

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// GetPaymentMethods retrieves payment method configurations, optionally filtering to active methods only.
func (s *paymentService) GetPaymentMethods(activeOnly bool) ([]PaymentMethodConfig, error) {
	return s.repo.FindPaymentMethods(activeOnly)
}

// CreatePaymentMethod applies defaults for category, surcharge type, account code, and active flag before creating a payment method.
func (s *paymentService) CreatePaymentMethod(req *CreatePaymentMethodRequest) (*PaymentMethodConfig, error) {
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	requiresRef := req.RequiresRef != nil && *req.RequiresRef

	category := req.Category
	if category == "" {
		category = "cash"
	}
	surchargeType := req.SurchargeType
	if surchargeType == "" {
		surchargeType = "none"
	}
	accountCode := req.AccountCode
	if accountCode == "" {
		accountCode = "1-100"
	}

	m := &PaymentMethodConfig{
		Id:             uuid.New().String(),
		Code:           strings.ToLower(strings.TrimSpace(req.Code)),
		Name:           strings.TrimSpace(req.Name),
		Category:       category,
		SurchargeType:  surchargeType,
		SurchargeValue: req.SurchargeValue,
		AccountCode:    accountCode,
		IsActive:       isActive,
		RequiresRef:    requiresRef,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	if err := s.repo.CreatePaymentMethod(m); err != nil {
		return nil, err
	}
	return m, nil
}

// UpdatePaymentMethod updates provided fields on an existing payment method configuration identified by id.
func (s *paymentService) UpdatePaymentMethod(id string, req *UpdatePaymentMethodRequest) (*PaymentMethodConfig, error) {
	m, err := s.repo.FindPaymentMethodById(id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		m.Name = strings.TrimSpace(req.Name)
	}
	if req.Category != "" {
		m.Category = req.Category
	}
	if req.SurchargeType != "" {
		m.SurchargeType = req.SurchargeType
	}
	if req.SurchargeValue != nil {
		m.SurchargeValue = *req.SurchargeValue
	}
	if req.AccountCode != "" {
		m.AccountCode = req.AccountCode
	}
	if req.IsActive != nil {
		m.IsActive = *req.IsActive
	}
	if req.RequiresRef != nil {
		m.RequiresRef = *req.RequiresRef
	}
	m.UpdatedAt = time.Now()
	if err := s.repo.UpdatePaymentMethod(m); err != nil {
		return nil, err
	}
	return m, nil
}

// DeletePaymentMethod deletes the payment method configuration identified by id.
func (s *paymentService) DeletePaymentMethod(id string) error {
	return s.repo.DeletePaymentMethod(id)
}
