package payment

import (
	"citramascoweb-backend/internal/modules/notification"
	"citramascoweb-backend/pkg/utils"
	"errors"
	"fmt"
	"math"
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

func NewPaymentService(repo PaymentRepository, notifier *notification.NotificationService) PaymentService {
	return &paymentService{
		repo:     repo,
		notifier: notifier,
	}
}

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

func generatePaymentNumber() string {
	randCode, err := utils.GenerateRandomNumberCode(6)
	if err != nil || randCode == "" {
		randCode = strings.ToUpper(uuid.New().String()[:6])
	}
	return fmt.Sprintf("PAY-%s-%s", time.Now().Format("20060102"), randCode)
}

// ---------------------------------------------------------------------------
// Payment Methods
// ---------------------------------------------------------------------------

func (s *paymentService) GetPaymentMethods(activeOnly bool) ([]PaymentMethodConfig, error) {
	return s.repo.FindPaymentMethods(activeOnly)
}

func (s *paymentService) CreatePaymentMethod(req *CreatePaymentMethodRequest) (*PaymentMethodConfig, error) {
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	requiresRef := false
	if req.RequiresRef != nil {
		requiresRef = *req.RequiresRef
	}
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

func (s *paymentService) DeletePaymentMethod(id string) error {
	return s.repo.DeletePaymentMethod(id)
}

// ---------------------------------------------------------------------------
// Payments
// ---------------------------------------------------------------------------

func (s *paymentService) GetPayments(filter PaymentFilter) ([]Payment, int64, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	return s.repo.FindPayments(filter)
}

func (s *paymentService) GetPaymentById(id string) (*Payment, error) {
	return s.repo.FindPaymentById(id)
}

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

func (s *paymentService) GetSummaryStats(startDate, endDate string) (*PaymentSummaryStats, error) {
	return s.repo.GetSummaryStats(startDate, endDate)
}

func (s *paymentService) CreatePayment(req *CreatePaymentRequest, userId string) (*Payment, error) {
	if req.Amount <= 0 {
		return nil, errors.New("payment amount must be greater than 0")
	}

	snap, err := s.repo.GetReservationSnapshot(req.ReservationId)
	if err != nil {
		return nil, err
	}

	var methodCfg *PaymentMethodConfig
	if req.PaymentMethodId != nil && *req.PaymentMethodId != "" {
		methodCfg, err = s.repo.FindPaymentMethodById(*req.PaymentMethodId)
		if err != nil {
			return nil, err
		}
	} else if req.PaymentMethod != "" {
		methodCfg, _ = s.repo.FindPaymentMethodByCode(req.PaymentMethod)
	}

	paymentMethodName := strings.TrimSpace(req.PaymentMethod)
	if paymentMethodName == "" && methodCfg != nil {
		paymentMethodName = methodCfg.Code
	}
	if paymentMethodName == "" && req.CardType != "" {
		paymentMethodName = strings.ToLower(strings.TrimSpace(req.CardType))
	}
	if paymentMethodName == "" {
		paymentMethodName = "cash"
	}

	surcharge := 0.0
	if req.SurchargeAmount != nil {
		surcharge = *req.SurchargeAmount
	} else if methodCfg != nil {
		switch strings.ToLower(methodCfg.SurchargeType) {
		case "percentage":
			surcharge = math.Round(req.Amount * (methodCfg.SurchargeValue / 100.0))
		case "fixed":
			surcharge = methodCfg.SurchargeValue
		}
	}

	payType := PaymentType(strings.ToLower(strings.TrimSpace(req.PaymentType)))
	if payType == "" {
		balanceDue := snap.BalanceDue
		if balanceDue <= 0 {
			totalAmt := snap.TotalAmount
			if totalAmt <= 0 {
				totalAmt = float64(snap.TotalPrice)
			}
			balanceDue = math.Max(0, totalAmt-snap.TotalReceived)
		}
		if balanceDue > 0 && req.Amount >= balanceDue {
			payType = PaymentTypeFullPayment
		} else if snap.TotalReceived == 0 {
			payType = PaymentTypeDeposit
		} else {
			payType = PaymentTypePartial
		}
	}

	status := PaymentStatusPaid
	if req.Status != "" {
		switch PaymentStatus(strings.ToLower(strings.TrimSpace(req.Status))) {
		case PaymentStatusPending, PaymentStatusPaid, PaymentStatusVerified, PaymentStatusFailed, PaymentStatusCancelled:
			status = PaymentStatus(strings.ToLower(strings.TrimSpace(req.Status)))
		default:
			return nil, fmt.Errorf("invalid payment status '%s'", req.Status)
		}
	}

	provider := strings.TrimSpace(req.GatewayProvider)
	if provider == "" {
		provider = "manual"
	}
	payNumber := generatePaymentNumber()
	gatewayOrderId := ""
	if provider != "manual" {
		gatewayOrderId = payNumber
	}

	currency := strings.TrimSpace(req.Currency)
	if currency == "" {
		currency = "IDR"
	}

	guestId := req.GuestId
	if guestId == nil {
		guestId = snap.GuestId
	}

	var handledBy *string
	if userId != "" {
		handledBy = &userId
	}

	now := time.Now()
	var paidAt *time.Time
	if status == PaymentStatusPaid || status == PaymentStatusVerified {
		paidAt = &now
	}
	var verifiedAt *time.Time
	var verifiedBy *string
	if status == PaymentStatusVerified {
		verifiedAt = &now
		verifiedBy = handledBy
	}

	var methodId *string
	if methodCfg != nil {
		mid := methodCfg.Id
		methodId = &mid
	} else if req.PaymentMethodId != nil {
		methodId = req.PaymentMethodId
	}

	p := &Payment{
		Id:               uuid.New().String(),
		PaymentNumber:    payNumber,
		ReservationId:    req.ReservationId,
		GuestId:          guestId,
		PaymentMethodId:  methodId,
		PaymentType:      payType,
		PaymentMethod:    paymentMethodName,
		CardType:         strings.TrimSpace(req.CardType),
		CardNumberMasked: maskCardNumber(req.CardNumber),
		Currency:         currency,
		Amount:           req.Amount,
		SurchargeAmount:  surcharge,
		NetAmount:        req.Amount + surcharge,
		ReferenceNumber:  strings.TrimSpace(req.ReferenceNumber),
		ProofUrl:         strings.TrimSpace(req.ProofUrl),
		GatewayProvider:  provider,
		GatewayOrderId:   gatewayOrderId,
		Status:           status,
		PaidAt:           paidAt,
		VerifiedAt:       verifiedAt,
		VerifiedById:     verifiedBy,
		Notes:            strings.TrimSpace(req.Notes),
		HandledById:      handledBy,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.repo.CreatePayment(p); err != nil {
		return nil, err
	}

	if s.notifier != nil && (status == PaymentStatusPaid || status == PaymentStatusPending) {
		_ = s.notifier.NotifyFinanceDeposit(int(math.Round(p.Amount)), snap.FullName, snap.Code, snap.Id)
	}

	return s.repo.FindPaymentById(p.Id)
}

func (s *paymentService) VerifyPayment(id string, userId string, req *VerifyPaymentRequest) (*Payment, error) {
	p, err := s.repo.FindPaymentById(id)
	if err != nil {
		return nil, err
	}

	if p.Status == PaymentStatusRefunded {
		return nil, errors.New("cannot verify a refunded payment")
	}

	target := PaymentStatus(strings.ToLower(strings.TrimSpace(req.Status)))
	switch target {
	case PaymentStatusVerified, PaymentStatusPaid, PaymentStatusFailed, PaymentStatusCancelled:
	default:
		return nil, fmt.Errorf("invalid target verification status '%s'", req.Status)
	}

	now := time.Now()
	p.Status = target
	if target == PaymentStatusVerified || target == PaymentStatusPaid {
		if p.PaidAt == nil {
			p.PaidAt = &now
		}
	}
	if target == PaymentStatusVerified {
		p.VerifiedAt = &now
		if userId != "" {
			p.VerifiedById = &userId
		}
	}
	if req.Notes != "" {
		p.Notes = req.Notes
	}
	p.UpdatedAt = now

	accountCode := req.AccountCode
	if accountCode == "" && p.PaymentMethodRef != nil && p.PaymentMethodRef.AccountCode != "" {
		accountCode = p.PaymentMethodRef.AccountCode
	}

	if err := s.repo.VerifyPaymentWithJournal(p, accountCode); err != nil {
		return nil, err
	}

	return s.repo.FindPaymentById(p.Id)
}

func (s *paymentService) RefundPayment(id string, userId string, req *RefundPaymentRequest) (*Payment, error) {
	orig, err := s.repo.FindPaymentById(id)
	if err != nil {
		return nil, err
	}

	if orig.PaymentType == PaymentTypeRefund {
		return nil, errors.New("cannot refund a refund transaction")
	}
	if orig.Status != PaymentStatusPaid && orig.Status != PaymentStatusVerified {
		return nil, fmt.Errorf("only paid or verified payments can be refunded (current status: %s)", orig.Status)
	}

	remaining := orig.Amount - orig.RefundedAmount
	if remaining <= 0 {
		return nil, errors.New("payment has already been fully refunded")
	}

	refundAmt := req.Amount
	if refundAmt <= 0 {
		refundAmt = remaining
	}
	if refundAmt > remaining {
		return nil, fmt.Errorf("refund amount (%.2f) exceeds remaining refundable amount (%.2f)", refundAmt, remaining)
	}

	now := time.Now()
	orig.RefundedAmount += refundAmt
	orig.RefundedAt = &now
	orig.RefundReason = req.Reason
	if orig.RefundedAmount >= orig.Amount {
		orig.Status = PaymentStatusRefunded
	}
	orig.UpdatedAt = now

	var handledBy *string
	if userId != "" {
		handledBy = &userId
	}
	parentId := orig.Id

	refundRecord := &Payment{
		Id:               uuid.New().String(),
		PaymentNumber:    generatePaymentNumber(),
		ReservationId:    orig.ReservationId,
		GuestId:          orig.GuestId,
		PaymentMethodId:  orig.PaymentMethodId,
		PaymentType:      PaymentTypeRefund,
		PaymentMethod:    orig.PaymentMethod,
		CardType:         orig.CardType,
		CardNumberMasked: orig.CardNumberMasked,
		Currency:         orig.Currency,
		Amount:           refundAmt,
		SurchargeAmount:  0,
		NetAmount:        -refundAmt,
		ReferenceNumber:  orig.ReferenceNumber,
		GatewayProvider:  orig.GatewayProvider,
		Status:           PaymentStatusPaid,
		PaidAt:           &now,
		RefundReason:     req.Reason,
		ParentPaymentId:  &parentId,
		Notes:            "Refund for " + orig.PaymentNumber + ": " + req.Reason,
		HandledById:      handledBy,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.repo.ProcessRefund(orig, refundRecord); err != nil {
		return nil, err
	}

	return refundRecord, nil
}

func (s *paymentService) DeletePayment(id string) error {
	p, err := s.repo.FindPaymentById(id)
	if err != nil {
		return err
	}
	return s.repo.DeletePayment(id, p.ReservationId)
}

func (s *paymentService) HandleWebhook(req *PaymentWebhookRequest) (*Payment, error) {
	provider := req.Provider
	if provider == "" {
		provider = "gateway"
	}
	logEntry := &PaymentWebhookLog{
		Id:             uuid.New().String(),
		Provider:       provider,
		GatewayOrderId: req.GatewayOrderId,
		EventType:      req.EventType,
		ExternalStatus: req.Status,
		Payload:        req.RawPayload,
		Processed:      false,
		CreatedAt:      time.Now(),
	}
	_ = s.repo.CreateWebhookLog(logEntry)

	p, err := s.repo.FindPaymentByGatewayOrderId(req.GatewayOrderId)
	if err != nil {
		logEntry.ErrorMessage = err.Error()
		_ = s.repo.UpdateWebhookLog(logEntry)
		return nil, fmt.Errorf("payment for gateway_order_id '%s' not found", req.GatewayOrderId)
	}

	extStatus := strings.ToLower(strings.TrimSpace(req.Status))
	now := time.Now()
	switch extStatus {
	case "settlement", "capture", "paid", "succeeded", "completed":
		p.Status = PaymentStatusPaid
		p.PaidAt = &now
	case "pending", "authorize":
		p.Status = PaymentStatusPending
	case "expire", "expired", "cancel", "cancelled", "deny", "failed":
		p.Status = PaymentStatusFailed
	case "refund", "refunded":
		p.Status = PaymentStatusRefunded
		p.RefundedAmount = p.Amount
		p.RefundedAt = &now
	default:
		errMsg := fmt.Sprintf("unrecognized gateway status '%s'", req.Status)
		logEntry.ErrorMessage = errMsg
		_ = s.repo.UpdateWebhookLog(logEntry)
		return nil, errors.New(errMsg)
	}

	if req.ReferenceNumber != "" {
		p.ReferenceNumber = req.ReferenceNumber
	}
	p.UpdatedAt = now

	if err := s.repo.UpdatePayment(p); err != nil {
		logEntry.ErrorMessage = err.Error()
		_ = s.repo.UpdateWebhookLog(logEntry)
		return nil, err
	}

	logEntry.Processed = true
	_ = s.repo.UpdateWebhookLog(logEntry)
	return p, nil
}
