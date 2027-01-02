package payment

type CreatePaymentMethodRequest struct {
	Code           string  `json:"code" binding:"required"`
	Name           string  `json:"name" binding:"required"`
	Category       string  `json:"category"`
	SurchargeType  string  `json:"surcharge_type"`
	SurchargeValue float64 `json:"surcharge_value"`
	AccountCode    string  `json:"account_code"`
	IsActive       *bool   `json:"is_active"`
	RequiresRef    *bool   `json:"requires_ref"`
}

type UpdatePaymentMethodRequest struct {
	Name           string   `json:"name"`
	Category       string   `json:"category"`
	SurchargeType  string   `json:"surcharge_type"`
	SurchargeValue *float64 `json:"surcharge_value"`
	AccountCode    string   `json:"account_code"`
	IsActive       *bool    `json:"is_active"`
	RequiresRef    *bool    `json:"requires_ref"`
}

type CreatePaymentRequest struct {
	ReservationId   string   `json:"reservation_id" binding:"required"`
	GuestId         *string  `json:"guest_id"`
	PaymentMethodId *string  `json:"payment_method_id"`
	PaymentType     string   `json:"payment_type"`
	PaymentMethod   string   `json:"payment_method"`
	CardType        string   `json:"card_type"`
	CardNumber      string   `json:"card_number"`
	Currency        string   `json:"currency"`
	Amount          float64  `json:"amount" binding:"required"`
	SurchargeAmount *float64 `json:"surcharge_amount"`
	ReferenceNumber string   `json:"reference_number"`
	ProofUrl        string   `json:"proof_url"`
	GatewayProvider string   `json:"gateway_provider"`
	Status          string   `json:"status"`
	Notes           string   `json:"notes"`
}

type VerifyPaymentRequest struct {
	Status      string `json:"status" binding:"required"` // verified, paid, failed, cancelled
	AccountCode string `json:"account_code"`
	Notes       string `json:"notes"`
}

type RefundPaymentRequest struct {
	Amount float64 `json:"amount"`
	Reason string  `json:"reason" binding:"required"`
}

type PaymentWebhookRequest struct {
	Provider        string  `json:"provider"`
	GatewayOrderId  string  `json:"gateway_order_id" binding:"required"`
	OrderId         string  `json:"order_id,omitempty"`
	StatusCode      string  `json:"status_code,omitempty"`
	GrossAmount     string  `json:"gross_amount,omitempty"`
	SignatureKey    string  `json:"signature_key,omitempty"`
	EventType       string  `json:"event_type"`
	Status          string  `json:"status" binding:"required"`
	Amount          float64 `json:"amount"`
	ReferenceNumber string  `json:"reference_number"`
	RawPayload      string  `json:"raw_payload"`
}

type PaymentFilter struct {
	ReservationId string
	Status        string
	PaymentMethod string
	PaymentType   string
	Search        string
	StartDate     string
	EndDate       string
	Page          int
	Limit         int
}

type ReservationPaymentSummary struct {
	ReservationId     string    `json:"reservation_id"`
	ReservationCode   string    `json:"reservation_code"`
	TotalAmount       float64   `json:"total_amount"`
	TotalReceived     float64   `json:"total_received"`
	BalanceDue        float64   `json:"balance_due"`
	TransactionStatus string    `json:"transaction_status"`
	Payments          []Payment `json:"payments"`
}

type PaymentSummaryStats struct {
	TotalPaidAmount     float64            `json:"total_paid_amount"`
	TotalPendingAmount  float64            `json:"total_pending_amount"`
	TotalRefundedAmount float64            `json:"total_refunded_amount"`
	TotalTransactions   int64              `json:"total_transactions"`
	ByMethod            map[string]float64 `json:"by_method"`
}
