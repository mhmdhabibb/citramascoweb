package payment_method

import (
	"errors"
	"strings"
	"testing"
)

type mockPaymentMethodRepo struct {
	items map[string]*PaymentMethod
}

func newMockPaymentMethodRepo() *mockPaymentMethodRepo {
	return &mockPaymentMethodRepo{items: make(map[string]*PaymentMethod)}
}

func (m *mockPaymentMethodRepo) FindAll(activeOnly bool, category, search string) ([]PaymentMethod, error) {
	var out []PaymentMethod
	for _, it := range m.items {
		if activeOnly && !it.IsActive {
			continue
		}
		if category != "" && !strings.EqualFold(it.Category, category) {
			continue
		}
		out = append(out, *it)
	}
	return out, nil
}

func (m *mockPaymentMethodRepo) FindById(id string) (*PaymentMethod, error) {
	it, ok := m.items[id]
	if !ok {
		return nil, errors.New("payment method not found")
	}
	cp := *it
	return &cp, nil
}

func (m *mockPaymentMethodRepo) FindByCode(code string) (*PaymentMethod, error) {
	for _, it := range m.items {
		if strings.EqualFold(it.Code, code) {
			cp := *it
			return &cp, nil
		}
	}
	return nil, errors.New("payment method not found")
}

func (m *mockPaymentMethodRepo) Create(pm *PaymentMethod) error {
	m.items[pm.Id] = pm
	return nil
}

func (m *mockPaymentMethodRepo) Update(pm *PaymentMethod) error {
	m.items[pm.Id] = pm
	return nil
}

func (m *mockPaymentMethodRepo) UpdateStatus(id string, isActive bool) error {
	it, ok := m.items[id]
	if !ok {
		return errors.New("payment method not found")
	}
	it.IsActive = isActive
	return nil
}

func (m *mockPaymentMethodRepo) Delete(id string) error {
	delete(m.items, id)
	return nil
}

func TestPaymentMethodCRUDAndValidation(t *testing.T) {
	repo := newMockPaymentMethodRepo()
	svc := NewPaymentMethodService(repo)

	// 1. Create valid payment method
	created, err := svc.Create(&CreatePaymentMethodRequest{
		Code:           "VISA",
		Name:           "Visa Credit Card",
		Category:       "card",
		SurchargeType:  "percentage",
		SurchargeValue: 2.5,
		AccountCode:    "1-102",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.Code != "visa" || !created.IsActive || created.SurchargeValue != 2.5 {
		t.Errorf("unexpected created payment method: %+v", created)
	}

	// 2. Reject duplicate code (case-insensitive)
	if _, err := svc.Create(&CreatePaymentMethodRequest{
		Code: "visa",
		Name: "Duplicate Visa",
	}); err == nil {
		t.Errorf("expected duplicate code error")
	}

	// 3. Reject invalid surcharge_type or negative value
	if _, err := svc.Create(&CreatePaymentMethodRequest{
		Code:          "qris",
		Name:          "QRIS",
		SurchargeType: "invalid_type",
	}); err == nil {
		t.Errorf("expected invalid surcharge_type error")
	}
	if _, err := svc.Create(&CreatePaymentMethodRequest{
		Code:           "qris",
		Name:           "QRIS",
		SurchargeType:  "fixed",
		SurchargeValue: -500,
	}); err == nil {
		t.Errorf("expected negative surcharge_value error")
	}

	// 4. Update & Status toggle
	newVal := 3.0
	updated, err := svc.Update(created.Id, &UpdatePaymentMethodRequest{
		Name:           "Visa Card Updated",
		SurchargeValue: &newVal,
	})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.Name != "Visa Card Updated" || updated.SurchargeValue != 3.0 {
		t.Errorf("unexpected updated values: %+v", updated)
	}

	toggled, err := svc.UpdateStatus(created.Id, false)
	if err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}
	if toggled.IsActive {
		t.Errorf("expected IsActive=false after UpdateStatus")
	}

	// 5. Filter activeOnly
	activeList, _ := svc.GetAll(true, "", "")
	if len(activeList) != 0 {
		t.Errorf("expected 0 active payment methods, got %d", len(activeList))
	}

	// 6. Delete
	if err := svc.Delete(created.Id); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := svc.GetById(created.Id); err == nil {
		t.Errorf("expected not found after Delete")
	}
}
