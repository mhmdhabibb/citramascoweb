package payment

import (
	"citramascoweb-backend/internal/modules/system/notification"
	"citramascoweb-backend/pkg/utils"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type PaymentService interface {
	// Payment Methods
	GetPaymentMethods(activeOnly bool) ([]PaymentMethodConfig, error)
	CreatePaymentMethod(req *CreatePaymentMethodRequest) (*PaymentMethodConfig, error)
	UpdatePaymentMethod(id string, req *UpdatePaymentMethodRequest) (*PaymentMethodConfig, error)
	DeletePaymentMethod(id string) error

	// Payments
	GetPayments(filter PaymentFilter) ([]Payment, int64, error)
	GetPaymentById(id string) (*Payment, error)
	GetReservationPayments(reservationId string) (*ReservationPaymentSummary, error)
	GetSummaryStats(startDate, endDate string) (*PaymentSummaryStats, error)
	CreatePayment(req *CreatePaymentRequest, userId string) (*Payment, error)
	VerifyPayment(id string, userId string, req *VerifyPaymentRequest) (*Payment, error)
	RefundPayment(id string, userId string, req *RefundPaymentRequest) (*Payment, error)
	DeletePayment(id string) error
	HandleWebhook(req *PaymentWebhookRequest) (*Payment, error)
}

type paymentService struct {
	repo     PaymentRepository
	notifier *notification.NotificationService
}

// NewPaymentService creates a new PaymentService using the given repository and optional notifier.
func NewPaymentService(repo PaymentRepository, notifier *notification.NotificationService) PaymentService {
	return &paymentService{
		repo:     repo,
		notifier: notifier,
	}
}

// maskCardNumber strips non-digits from raw and returns the last four digits masked with XXXX-XXXX-XXXX-.
func maskCardNumber(raw string) string {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return ""
	}
	var digits []rune
	for _, r := range cleaned {
		if r >= '0' && r <= '9' {
			digits = append(digits, r)
		}
	}
	if len(digits) < 4 {
		return cleaned
	}
	return "XXXX-XXXX-XXXX-" + string(digits[len(digits)-4:])
}

// generatePaymentNumber produces a unique payment reference in the format PAY-YYYYMMDD-XXXXXX.
func generatePaymentNumber() string {
	randCode, err := utils.GenerateRandomNumberCode(6)
	if err != nil || randCode == "" {
		randCode = strings.ToUpper(uuid.New().String()[:6])
	}
	return fmt.Sprintf("PAY-%s-%s", time.Now().Format("20060102"), randCode)
}

// GetPayments normalizes pagination defaults and returns filtered payments with total count.
func (s *paymentService) GetPayments(filter PaymentFilter) ([]Payment, int64, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	return s.repo.FindPayments(filter)
}

// GetPaymentById retrieves a single payment by its ID.
func (s *paymentService) GetPaymentById(id string) (*Payment, error) {
	return s.repo.FindPaymentById(id)
}

// GetReservationPayments loads a reservation snapshot and all its payments into a summary response.
func (s *paymentService) GetReservationPayments(reservationId string) (*ReservationPaymentSummary, error) {
	snap, err := s.repo.GetReservationSnapshot(reservationId)
	if err != nil {
		return nil, err
	}
	payments, err := s.repo.FindPaymentsByReservationId(reservationId)
	if err != nil {
		return nil, err
	}
	totalAmount := snap.TotalAmount
	if totalAmount <= 0 && snap.TotalPrice > 0 {
		totalAmount = float64(snap.TotalPrice)
	}
	return &ReservationPaymentSummary{
		ReservationId:     snap.Id,
		ReservationCode:   snap.Code,
		TotalAmount:       totalAmount,
		TotalReceived:     snap.TotalReceived,
		BalanceDue:        snap.BalanceDue,
		TransactionStatus: snap.TransactionStatus,
		Payments:          payments,
	}, nil
}

// GetSummaryStats returns aggregated payment statistics for the optional date range.
func (s *paymentService) GetSummaryStats(startDate, endDate string) (*PaymentSummaryStats, error) {
	return s.repo.GetSummaryStats(startDate, endDate)
}

// DeletePayment fetches the payment to locate its reservation ID and deletes it while syncing reservation totals.
func (s *paymentService) DeletePayment(id string) error {
	p, err := s.repo.FindPaymentById(id)
	if err != nil {
		return err
	}
	return s.repo.DeletePayment(id, p.ReservationId)
}
