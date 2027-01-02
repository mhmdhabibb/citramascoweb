package payment

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

// inferPaymentType determines whether a payment is full_payment, deposit, or partial when req.PaymentType is omitted.
func inferPaymentType(req *CreatePaymentRequest, snap *ReservationSnapshot) PaymentType {
	if payType := PaymentType(strings.ToLower(strings.TrimSpace(req.PaymentType))); payType != "" {
		return payType
	}
	balanceDue := snap.BalanceDue
	if balanceDue <= 0 {
		totalAmt := snap.TotalAmount
		if totalAmt <= 0 {
			totalAmt = float64(snap.TotalPrice)
		}
		balanceDue = math.Max(0, totalAmt-snap.TotalReceived)
	}
	if balanceDue > 0 && req.Amount >= balanceDue {
		return PaymentTypeFullPayment
	}
	if snap.TotalReceived == 0 {
		return PaymentTypeDeposit
	}
	return PaymentTypePartial
}

// parseCreatePaymentStatus validates and normalizes the initial payment status, defaulting to paid when empty.
func parseCreatePaymentStatus(raw string) (PaymentStatus, error) {
	if raw == "" {
		return PaymentStatusPaid, nil
	}
	target := PaymentStatus(strings.ToLower(strings.TrimSpace(raw)))
	switch target {
	case PaymentStatusPending, PaymentStatusPaid, PaymentStatusVerified, PaymentStatusFailed, PaymentStatusCancelled:
		return target, nil
	default:
		return "", fmt.Errorf("invalid payment status '%s'", raw)
	}
}

// CreatePayment validates amount, resolves payment method and surcharge, masks card digits, persists the payment, and optionally notifies finance.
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

	status, err := parseCreatePaymentStatus(req.Status)
	if err != nil {
		return nil, err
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
		PaymentType:      inferPaymentType(req, snap),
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

// VerifyPayment transitions a non-refunded payment to a valid target status and posts accounting journal entries when verified.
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

// RefundPayment creates a refund record against a paid or verified payment up to its remaining refundable amount and updates the original payment.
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

// HandleWebhook logs an incoming gateway webhook payload, maps the external status to an internal PaymentStatus, and updates the matched payment.
func (s *paymentService) HandleWebhook(req *PaymentWebhookRequest) (*Payment, error) {
	gatewayOrderId := strings.TrimSpace(req.GatewayOrderId)
	if gatewayOrderId == "" {
		return nil, errors.New("gateway_order_id is required")
	}

	provider := req.Provider
	if provider == "" {
		provider = "gateway"
	}
	logEntry := &PaymentWebhookLog{
		Id:             uuid.New().String(),
		Provider:       provider,
		GatewayOrderId: gatewayOrderId,
		EventType:      req.EventType,
		ExternalStatus: req.Status,
		Payload:        req.RawPayload,
		Processed:      false,
		CreatedAt:      time.Now(),
	}
	_ = s.repo.CreateWebhookLog(logEntry)

	p, err := s.repo.FindPaymentByGatewayOrderId(gatewayOrderId)
	if err != nil {
		logEntry.ErrorMessage = err.Error()
		_ = s.repo.UpdateWebhookLog(logEntry)
		return nil, fmt.Errorf("payment for gateway_order_id '%s' not found", gatewayOrderId)
	}

	now := time.Now()
	switch strings.ToLower(strings.TrimSpace(req.Status)) {
	case "settlement", "capture", "paid", "succeeded", "completed":
		if req.Amount > 0 && math.Abs(req.Amount-p.Amount) > 0.01 && math.Abs(req.Amount-p.NetAmount) > 0.01 {
			errMsg := fmt.Sprintf("webhook amount (%.2f) does not match payment amount (%.2f)", req.Amount, p.Amount)
			logEntry.ErrorMessage = errMsg
			_ = s.repo.UpdateWebhookLog(logEntry)
			return nil, errors.New(errMsg)
		}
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
