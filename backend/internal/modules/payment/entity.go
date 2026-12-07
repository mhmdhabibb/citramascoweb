package payment

import (
	"time"

	"gorm.io/gorm"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusVerified  PaymentStatus = "verified"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
	PaymentStatusCancelled PaymentStatus = "cancelled"
)

type PaymentType string

const (
	PaymentTypeDeposit     PaymentType = "deposit"
	PaymentTypePartial     PaymentType = "partial"
	PaymentTypeFullPayment PaymentType = "full_payment"
	PaymentTypeExtraCharge PaymentType = "extra_charge"
	PaymentTypeRefund      PaymentType = "refund"
)

type PaymentMethodConfig struct {
	Id              string         `gorm:"type:varchar(191);primaryKey" json:"id"`
	Code            string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Name            string         `gorm:"type:varchar(100);not null" json:"name"`
	Category        string         `gorm:"type:varchar(50);default:'cash'" json:"category"` // cash, bank_transfer, card, ewallet, ota
	SurchargeType   string         `gorm:"type:varchar(20);default:'none'" json:"surcharge_type"` // none, percentage, fixed
	SurchargeValue  float64        `gorm:"type:decimal(12,2);default:0" json:"surcharge_value"`
	AccountCode     string         `gorm:"type:varchar(50);default:'1-100'" json:"account_code"`
	IsActive        bool           `gorm:"default:true" json:"is_active"`
	RequiresRef     bool           `gorm:"default:false" json:"requires_ref"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (PaymentMethodConfig) TableName() string {
	return "payment_methods"
}

type Payment struct {
	Id                string               `gorm:"type:varchar(191);primaryKey" json:"id"`
	PaymentNumber     string               `gorm:"type:varchar(100);uniqueIndex;not null" json:"payment_number"`
	ReservationId     string               `gorm:"type:varchar(191);index;not null" json:"reservation_id"`
	GuestId           *string              `gorm:"type:varchar(191);index" json:"guest_id"`
	PaymentMethodId   *string              `gorm:"type:varchar(191);index" json:"payment_method_id"`
	PaymentMethodRef  *PaymentMethodConfig `gorm:"foreignKey:PaymentMethodId;references:Id" json:"payment_method_ref,omitempty"`
	PaymentType       PaymentType          `gorm:"type:varchar(50);default:'partial'" json:"payment_type"`
	PaymentMethod     string               `gorm:"type:varchar(100);not null" json:"payment_method"`
	CardType          string               `gorm:"type:varchar(50)" json:"card_type"`
	CardNumberMasked  string               `gorm:"type:varchar(50)" json:"card_number_masked"`
	Currency          string               `gorm:"type:varchar(10);default:'IDR'" json:"currency"`
	Amount            float64              `gorm:"type:decimal(14,2);not null" json:"amount"`
	SurchargeAmount   float64              `gorm:"type:decimal(12,2);default:0" json:"surcharge_amount"`
	NetAmount         float64              `gorm:"type:decimal(14,2);not null" json:"net_amount"`
	RefundedAmount    float64              `gorm:"type:decimal(14,2);default:0" json:"refunded_amount"`
	ReferenceNumber   string               `gorm:"type:varchar(150);index" json:"reference_number"`
	ProofUrl          string               `gorm:"type:text" json:"proof_url"`
	GatewayProvider   string               `gorm:"type:varchar(50);default:'manual'" json:"gateway_provider"`
	GatewayOrderId    string               `gorm:"type:varchar(150);index" json:"gateway_order_id"`
	GatewayPaymentUrl string               `gorm:"type:text" json:"gateway_payment_url"`
	Status            PaymentStatus        `gorm:"type:varchar(50);default:'paid';index" json:"status"`
	PaidAt            *time.Time           `json:"paid_at"`
	VerifiedAt        *time.Time           `json:"verified_at"`
	VerifiedById      *string              `gorm:"type:varchar(191)" json:"verified_by_id"`
	RefundedAt        *time.Time           `json:"refunded_at"`
	RefundReason      string               `gorm:"type:text" json:"refund_reason"`
	ParentPaymentId   *string              `gorm:"type:varchar(191);index" json:"parent_payment_id"`
	Notes             string               `gorm:"type:text" json:"notes"`
	HandledById       *string              `gorm:"type:varchar(191)" json:"handled_by_id"`
	CreatedAt         time.Time            `json:"created_at"`
	UpdatedAt         time.Time            `json:"updated_at"`
	DeletedAt         gorm.DeletedAt       `gorm:"index" json:"-"`
}

func (Payment) TableName() string {
	return "payments"
}

type PaymentWebhookLog struct {
	Id             string    `gorm:"type:varchar(191);primaryKey" json:"id"`
	Provider       string    `gorm:"type:varchar(50);index" json:"provider"`
	GatewayOrderId string    `gorm:"type:varchar(150);index" json:"gateway_order_id"`
	EventType      string    `gorm:"type:varchar(100)" json:"event_type"`
	ExternalStatus string    `gorm:"type:varchar(100)" json:"external_status"`
	Payload        string    `gorm:"type:text" json:"payload"`
	Processed      bool      `gorm:"default:false" json:"processed"`
	ErrorMessage   string    `gorm:"type:text" json:"error_message"`
	CreatedAt      time.Time `json:"created_at"`
}

func (PaymentWebhookLog) TableName() string {
	return "payment_webhook_logs"
}
