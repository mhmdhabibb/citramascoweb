package payment

import (
	"errors"
	"math"
	"testing"
)

type mockPaymentRepo struct {
	methods     map[string]*PaymentMethodConfig
	payments    map[string]*Payment
	reservation *ReservationSnapshot
	webhookLogs []*PaymentWebhookLog
	journaled   []string
}

func newMockPaymentRepo() *mockPaymentRepo {
	return &mockPaymentRepo{
		methods:  make(map[string]*PaymentMethodConfig),
		payments: make(map[string]*Payment),
		reservation: &ReservationSnapshot{
			Id:          "res-1",
			Code:        "123456",
			FullName:    "Budi Santoso",
			TotalAmount: 2397600,
			TotalPrice:  2397600,
			BalanceDue:  2397600,
		},
	}
}

func (m *mockPaymentRepo) syncTotals() {
	received := 0.0
	refunded := 0.0
	for _, p := range m.payments {
		if p.PaymentType == PaymentTypeRefund {
			continue
		}
		if p.Status == PaymentStatusPaid || p.Status == PaymentStatusVerified || p.Status == PaymentStatusRefunded {
			received += math.Max(0, p.Amount-p.RefundedAmount)
			refunded += p.RefundedAmount
		}
	}
	m.reservation.TotalReceived = received
	m.reservation.BalanceDue = math.Max(0, m.reservation.TotalAmount-received)
	if received >= m.reservation.TotalAmount {
		m.reservation.TransactionStatus = "paid"
	} else if received > 0 {
		m.reservation.TransactionStatus = "down_payment"
	} else if refunded > 0 {
		m.reservation.TransactionStatus = "refunded"
	} else {
		m.reservation.TransactionStatus = "unpaid"
	}
}

func (m *mockPaymentRepo) FindPaymentMethods(activeOnly bool) ([]PaymentMethodConfig, error) {
	var out []PaymentMethodConfig
	for _, v := range m.methods {
		if !activeOnly || v.IsActive {
			out = append(out, *v)
		}
	}
	return out, nil
}
func (m *mockPaymentRepo) FindPaymentMethodById(id string) (*PaymentMethodConfig, error) {
	v, ok := m.methods[id]
	if !ok {
		return nil, errors.New("payment method not found")
	}
	return v, nil
}
func (m *mockPaymentRepo) FindPaymentMethodByCode(code string) (*PaymentMethodConfig, error) {
	for _, v := range m.methods {
		if v.Code == code {
			return v, nil
		}
	}
	return nil, errors.New("not found")
}
func (m *mockPaymentRepo) CreatePaymentMethod(cfg *PaymentMethodConfig) error {
	m.methods[cfg.Id] = cfg
	return nil
}
func (m *mockPaymentRepo) UpdatePaymentMethod(cfg *PaymentMethodConfig) error {
	m.methods[cfg.Id] = cfg
	return nil
}
func (m *mockPaymentRepo) DeletePaymentMethod(id string) error {
	delete(m.methods, id)
	return nil
}
func (m *mockPaymentRepo) FindPayments(filter PaymentFilter) ([]Payment, int64, error) {
	var out []Payment
	for _, p := range m.payments {
		out = append(out, *p)
	}
	return out, int64(len(out)), nil
}
func (m *mockPaymentRepo) FindPaymentById(id string) (*Payment, error) {
	p, ok := m.payments[id]
	if !ok {
		return nil, errors.New("payment not found")
	}
	cp := *p
	return &cp, nil
}
func (m *mockPaymentRepo) FindPaymentByGatewayOrderId(orderId string) (*Payment, error) {
	for _, p := range m.payments {
		if p.GatewayOrderId == orderId {
			cp := *p
			return &cp, nil
		}
	}
	return nil, errors.New("not found")
}
func (m *mockPaymentRepo) FindPaymentsByReservationId(reservationId string) ([]Payment, error) {
	var out []Payment
	for _, p := range m.payments {
		if p.ReservationId == reservationId {
			out = append(out, *p)
		}
	}
	return out, nil
}
func (m *mockPaymentRepo) GetReservationSnapshot(reservationId string) (*ReservationSnapshot, error) {
	if m.reservation == nil || m.reservation.Id != reservationId {
		return nil, errors.New("reservation not found")
	}
	cp := *m.reservation
	return &cp, nil
}
func (m *mockPaymentRepo) CreatePayment(p *Payment) error {
	m.payments[p.Id] = p
	m.syncTotals()
	return nil
}
func (m *mockPaymentRepo) UpdatePayment(p *Payment) error {
	m.payments[p.Id] = p
	m.syncTotals()
	return nil
}
func (m *mockPaymentRepo) DeletePayment(id string, reservationId string) error {
	delete(m.payments, id)
	m.syncTotals()
	return nil
}
func (m *mockPaymentRepo) ProcessRefund(original *Payment, refundRecord *Payment) error {
	m.payments[original.Id] = original
	m.payments[refundRecord.Id] = refundRecord
	m.syncTotals()
	return nil
}
func (m *mockPaymentRepo) VerifyPaymentWithJournal(p *Payment, accountCode string) error {
	m.payments[p.Id] = p
	m.journaled = append(m.journaled, p.Id+":"+accountCode)
	m.syncTotals()
	return nil
}
func (m *mockPaymentRepo) GetSummaryStats(startDate, endDate string) (*PaymentSummaryStats, error) {
	return &PaymentSummaryStats{ByMethod: map[string]float64{}}, nil
}
func (m *mockPaymentRepo) CreateWebhookLog(log *PaymentWebhookLog) error {
	m.webhookLogs = append(m.webhookLogs, log)
	return nil
}
func (m *mockPaymentRepo) UpdateWebhookLog(log *PaymentWebhookLog) error { return nil }

func TestCreateVerifyRefundAndWebhookFlow(t *testing.T) {
	repo := newMockPaymentRepo()
	repo.methods["pm-visa"] = &PaymentMethodConfig{
		Id:             "pm-visa",
		Code:           "visa",
		Name:           "Visa Credit Card",
		Category:       "card",
		SurchargeType:  "percentage",
		SurchargeValue: 2.5,
		AccountCode:    "1-102",
		IsActive:       true,
	}

	svc := NewPaymentService(repo, nil)

	// 1. Create partial card payment (1,000,000 with 2.5% surcharge = 25,000)
	pmId := "pm-visa"
	p1, err := svc.CreatePayment(&CreatePaymentRequest{
		ReservationId:   "res-1",
		PaymentMethodId: &pmId,
		CardType:        "Visa",
		CardNumber:      "4111222233331111",
		Amount:          1000000,
	}, "staff-1")
	if err != nil {
		t.Fatalf("CreatePayment failed: %v", err)
	}
	if p1.CardNumberMasked != "XXXX-XXXX-XXXX-1111" {
		t.Errorf("expected masked card XXXX-XXXX-XXXX-1111, got %s", p1.CardNumberMasked)
	}
	if p1.SurchargeAmount != 25000 || p1.NetAmount != 1025000 {
		t.Errorf("expected surcharge 25000 / net 1025000, got %.0f / %.0f", p1.SurchargeAmount, p1.NetAmount)
	}
	if p1.PaymentType != PaymentTypeDeposit {
		t.Errorf("expected deposit payment type, got %s", p1.PaymentType)
	}
	if repo.reservation.TotalReceived != 1000000 || repo.reservation.BalanceDue != 1397600 {
		t.Errorf("unexpected reservation sync: received=%.0f due=%.0f", repo.reservation.TotalReceived, repo.reservation.BalanceDue)
	}

	// 2. Verify payment and ensure journal triggered
	verified, err := svc.VerifyPayment(p1.Id, "finance-1", &VerifyPaymentRequest{
		Status:      "verified",
		AccountCode: "1-102",
	})
	if err != nil {
		t.Fatalf("VerifyPayment failed: %v", err)
	}
	if verified.Status != PaymentStatusVerified || len(repo.journaled) != 1 {
		t.Errorf("expected verified status and journal entry, got %s, journals=%v", verified.Status, repo.journaled)
	}

	// 3. Partial refund of 400,000
	refundRec, err := svc.RefundPayment(p1.Id, "finance-1", &RefundPaymentRequest{
		Amount: 400000,
		Reason: "Guest shortened stay",
	})
	if err != nil {
		t.Fatalf("RefundPayment failed: %v", err)
	}
	if refundRec.PaymentType != PaymentTypeRefund || refundRec.NetAmount != -400000 {
		t.Errorf("unexpected refund record: %+v", refundRec)
	}
	if repo.reservation.TotalReceived != 600000 || repo.reservation.BalanceDue != 1797600 {
		t.Errorf("unexpected reservation sync after refund: received=%.0f due=%.0f", repo.reservation.TotalReceived, repo.reservation.BalanceDue)
	}

	// 4. Gateway pending payment + webhook settlement
	p2, err := svc.CreatePayment(&CreatePaymentRequest{
		ReservationId:   "res-1",
		PaymentMethod:   "qris",
		Amount:          1797600,
		GatewayProvider: "midtrans",
		Status:          "pending",
	}, "guest-1")
	if err != nil {
		t.Fatalf("CreatePayment gateway failed: %v", err)
	}
	if p2.GatewayOrderId == "" {
		t.Fatalf("expected non-empty gateway_order_id")
	}

	settled, err := svc.HandleWebhook(&PaymentWebhookRequest{
		Provider:        "midtrans",
		GatewayOrderId:  p2.GatewayOrderId,
		EventType:       "transaction.settlement",
		Status:          "settlement",
		ReferenceNumber: "MID-999",
	})
	if err != nil {
		t.Fatalf("HandleWebhook failed: %v", err)
	}
	if settled.Status != PaymentStatusPaid || repo.reservation.TransactionStatus != "paid" || repo.reservation.BalanceDue != 0 {
		t.Errorf("expected reservation paid in full after webhook, status=%s tx=%s due=%.0f", settled.Status, repo.reservation.TransactionStatus, repo.reservation.BalanceDue)
	}
}
