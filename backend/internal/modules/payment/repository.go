package payment

import (
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReservationSnapshot struct {
	Id                string  `json:"id"`
	Code              string  `json:"code"`
	GuestId           *string `json:"guest_id"`
	FullName          string  `json:"full_name"`
	TotalPrice        int     `json:"total_price"`
	TotalAmount       float64 `json:"total_amount"`
	TotalReceived     float64 `json:"total_received"`
	BalanceDue        float64 `json:"balance_due"`
	Deposit           int     `json:"deposit"`
	TransactionStatus string  `json:"transaction_status"`
}

type PaymentRepository interface {
	// Payment Methods
	FindPaymentMethods(activeOnly bool) ([]PaymentMethodConfig, error)
	FindPaymentMethodById(id string) (*PaymentMethodConfig, error)
	FindPaymentMethodByCode(code string) (*PaymentMethodConfig, error)
	CreatePaymentMethod(m *PaymentMethodConfig) error
	UpdatePaymentMethod(m *PaymentMethodConfig) error
	DeletePaymentMethod(id string) error

	// Payments
	FindPayments(filter PaymentFilter) ([]Payment, int64, error)
	FindPaymentById(id string) (*Payment, error)
	FindPaymentByGatewayOrderId(orderId string) (*Payment, error)
	FindPaymentsByReservationId(reservationId string) ([]Payment, error)
	GetReservationSnapshot(reservationId string) (*ReservationSnapshot, error)
	CreatePayment(p *Payment) error
	UpdatePayment(p *Payment) error
	DeletePayment(id string, reservationId string) error
	ProcessRefund(original *Payment, refundRecord *Payment) error
	VerifyPaymentWithJournal(p *Payment, accountCode string) error
	GetSummaryStats(startDate, endDate string) (*PaymentSummaryStats, error)

	// Webhook logs
	CreateWebhookLog(log *PaymentWebhookLog) error
	UpdateWebhookLog(log *PaymentWebhookLog) error
}

type paymentRepository struct {
	db *gorm.DB
}

// NewPaymentRepository creates a new PaymentRepository backed by db.
func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

// FindPaymentMethods returns payment method configurations ordered by name, optionally filtered to active ones.
func (r *paymentRepository) FindPaymentMethods(activeOnly bool) ([]PaymentMethodConfig, error) {
	var list []PaymentMethodConfig
	q := r.db.Model(&PaymentMethodConfig{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	err := q.Order("name ASC").Find(&list).Error
	return list, err
}

// FindPaymentMethodById retrieves a payment method configuration by id, returning a friendly error when not found.
func (r *paymentRepository) FindPaymentMethodById(id string) (*PaymentMethodConfig, error) {
	var item PaymentMethodConfig
	if err := r.db.Where("id = ?", id).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("payment method not found")
		}
		return nil, err
	}
	return &item, nil
}

// FindPaymentMethodByCode retrieves a payment method configuration by case-insensitive code match.
func (r *paymentRepository) FindPaymentMethodByCode(code string) (*PaymentMethodConfig, error) {
	var item PaymentMethodConfig
	if err := r.db.Where("LOWER(code) = LOWER(?)", code).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// CreatePaymentMethod inserts a new payment method configuration record.
func (r *paymentRepository) CreatePaymentMethod(m *PaymentMethodConfig) error {
	return r.db.Create(m).Error
}

// UpdatePaymentMethod saves changes to an existing payment method configuration record.
func (r *paymentRepository) UpdatePaymentMethod(m *PaymentMethodConfig) error {
	return r.db.Save(m).Error
}

// DeletePaymentMethod deletes the payment method configuration matching id.
func (r *paymentRepository) DeletePaymentMethod(id string) error {
	return r.db.Where("id = ?", id).Delete(&PaymentMethodConfig{}).Error
}

// FindPayments applies dynamic filters and pagination to query payment records and returns the total matching count.
func (r *paymentRepository) FindPayments(filter PaymentFilter) ([]Payment, int64, error) {
	var list []Payment
	var total int64

	q := r.db.Model(&Payment{})
	if filter.ReservationId != "" {
		q = q.Where("reservation_id = ?", filter.ReservationId)
	}
	if filter.Status != "" {
		q = q.Where("LOWER(status) = LOWER(?)", filter.Status)
	}
	if filter.PaymentMethod != "" {
		q = q.Where("LOWER(payment_method) = LOWER(?)", filter.PaymentMethod)
	}
	if filter.PaymentType != "" {
		q = q.Where("LOWER(payment_type) = LOWER(?)", filter.PaymentType)
	}
	if filter.Search != "" {
		like := "%" + filter.Search + "%"
		q = q.Where("payment_number ILIKE ? OR reference_number ILIKE ? OR gateway_order_id ILIKE ? OR notes ILIKE ?", like, like, like, like)
	}
	if filter.StartDate != "" {
		q = q.Where("created_at >= ?", filter.StartDate)
	}
	if filter.EndDate != "" {
		q = q.Where("created_at <= ?", filter.EndDate+" 23:59:59")
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	err := q.Preload("PaymentMethodRef").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error

	return list, total, err
}

// FindPaymentById retrieves a payment by id with PaymentMethodRef preloaded, returning a friendly error if not found.
func (r *paymentRepository) FindPaymentById(id string) (*Payment, error) {
	var p Payment
	if err := r.db.Preload("PaymentMethodRef").Where("id = ?", id).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}
	return &p, nil
}

// FindPaymentByGatewayOrderId retrieves a payment matching gateway_order_id with PaymentMethodRef preloaded.
func (r *paymentRepository) FindPaymentByGatewayOrderId(orderId string) (*Payment, error) {
	var p Payment
	if err := r.db.Preload("PaymentMethodRef").Where("gateway_order_id = ?", orderId).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// FindPaymentsByReservationId lists all payments for a reservation ordered by created_at descending.
func (r *paymentRepository) FindPaymentsByReservationId(reservationId string) ([]Payment, error) {
	var list []Payment
	err := r.db.Preload("PaymentMethodRef").
		Where("reservation_id = ?", reservationId).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}

// GetReservationSnapshot fetches minimal reservation pricing and payment summary fields for non-deleted reservations.
func (r *paymentRepository) GetReservationSnapshot(reservationId string) (*ReservationSnapshot, error) {
	var snap ReservationSnapshot
	err := r.db.Table("reservations").
		Select("id, code, guest_id, full_name, total_price, total_amount, total_received, balance_due, deposit, transaction_status").
		Where("id = ? AND deleted_at IS NULL", reservationId).
		First(&snap).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("reservation not found")
		}
		return nil, err
	}
	return &snap, nil
}

// syncReservationTotals recalculates total_received, balance_due, deposit, and transaction_status on a reservation within tx.
func (r *paymentRepository) syncReservationTotals(tx *gorm.DB, reservationId string) error {
	var snap ReservationSnapshot
	if err := tx.Table("reservations").
		Select("id, code, total_price, total_amount").
		Where("id = ? AND deleted_at IS NULL", reservationId).
		First(&snap).Error; err != nil {
		return err
	}

	type aggRow struct {
		TotalReceived float64
		TotalRefunded float64
	}
	var agg aggRow
	if err := tx.Table("payments").
		Select("COALESCE(SUM(CASE WHEN payment_type != 'refund' AND status IN ('paid', 'verified', 'refunded') THEN GREATEST(amount - refunded_amount, 0) ELSE 0 END), 0) AS total_received, COALESCE(SUM(CASE WHEN payment_type != 'refund' THEN refunded_amount ELSE 0 END), 0) AS total_refunded").
		Where("reservation_id = ? AND deleted_at IS NULL", reservationId).
		Scan(&agg).Error; err != nil {
		return err
	}

	grandTotal := snap.TotalAmount
	if grandTotal <= 0 && snap.TotalPrice > 0 {
		grandTotal = float64(snap.TotalPrice)
	}
	balanceDue := math.Max(0, grandTotal-agg.TotalReceived)

	txStatus := "unpaid"
	if agg.TotalReceived >= grandTotal && grandTotal > 0 {
		txStatus = "paid"
	} else if agg.TotalReceived > 0 {
		txStatus = "down_payment"
	} else if agg.TotalRefunded > 0 {
		txStatus = "refunded"
	}

	return tx.Table("reservations").Where("id = ?", reservationId).Updates(map[string]interface{}{
		"total_received":     agg.TotalReceived,
		"balance_due":        balanceDue,
		"deposit":            int(math.Round(agg.TotalReceived)),
		"transaction_status": txStatus,
		"updated_at":         time.Now(),
	}).Error
}

// CreatePayment inserts a payment and recalculates its reservation totals inside a transaction.
func (r *paymentRepository) CreatePayment(p *Payment) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("PaymentMethodRef").Create(p).Error; err != nil {
			return err
		}
		return r.syncReservationTotals(tx, p.ReservationId)
	})
}

// UpdatePayment saves payment updates and recalculates its reservation totals inside a transaction.
func (r *paymentRepository) UpdatePayment(p *Payment) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("PaymentMethodRef").Save(p).Error; err != nil {
			return err
		}
		return r.syncReservationTotals(tx, p.ReservationId)
	})
}

// DeletePayment deletes a payment by id and recalculates the reservation totals inside a transaction.
func (r *paymentRepository) DeletePayment(id string, reservationId string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", id).Delete(&Payment{}).Error; err != nil {
			return err
		}
		return r.syncReservationTotals(tx, reservationId)
	})
}

// ProcessRefund saves the updated original payment, creates the refund record, and recalculates reservation totals atomically.
func (r *paymentRepository) ProcessRefund(original *Payment, refundRecord *Payment) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("PaymentMethodRef").Save(original).Error; err != nil {
			return err
		}
		if err := tx.Omit("PaymentMethodRef").Create(refundRecord).Error; err != nil {
			return err
		}
		return r.syncReservationTotals(tx, original.ReservationId)
	})
}

// VerifyPaymentWithJournal saves the payment, syncs reservation totals, and inserts balanced debit/credit journal rows when status is verified.
func (r *paymentRepository) VerifyPaymentWithJournal(p *Payment, accountCode string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("PaymentMethodRef").Save(p).Error; err != nil {
			return err
		}

		if err := r.syncReservationTotals(tx, p.ReservationId); err != nil {
			return err
		}

		// Record accounting journal entry when verified
		if p.Status == PaymentStatusVerified {
			if accountCode == "" {
				accountCode = "1-100"
			}
			creditAccount := "4-100"
			descPrefix := "Penerimaan Pembayaran Reservasi - "
			if p.PaymentType == PaymentTypeDeposit {
				creditAccount = "2-100"
				descPrefix = "Penerimaan Deposit Reservasi - "
			}

			amountInt := int(math.Round(p.Amount))
			now := time.Now()
			journals := []map[string]interface{}{
				{
					"id":             uuid.New().String(),
					"date":           now,
					"description":    descPrefix + p.PaymentNumber,
					"account_code":   accountCode,
					"debit":          amountInt,
					"credit":         0,
					"reservation_id": p.ReservationId,
					"created_at":     now,
					"updated_at":     now,
				},
				{
					"id":             uuid.New().String(),
					"date":           now,
					"description":    descPrefix + p.PaymentNumber,
					"account_code":   creditAccount,
					"debit":          0,
					"credit":         amountInt,
					"reservation_id": p.ReservationId,
					"created_at":     now,
					"updated_at":     now,
				},
			}
			for _, j := range journals {
				if err := tx.Table("general_journals").Create(j).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
}

// GetSummaryStats aggregates total transactions, paid, pending, refunded amounts, and per-method totals over the optional date range.
func (r *paymentRepository) GetSummaryStats(startDate, endDate string) (*PaymentSummaryStats, error) {
	stats := &PaymentSummaryStats{
		ByMethod: make(map[string]float64),
	}

	q := r.db.Model(&Payment{}).Where("deleted_at IS NULL")
	if startDate != "" {
		q = q.Where("created_at >= ?", startDate)
	}
	if endDate != "" {
		q = q.Where("created_at <= ?", endDate+" 23:59:59")
	}

	var payments []Payment
	if err := q.Find(&payments).Error; err != nil {
		return nil, err
	}

	stats.TotalTransactions = int64(len(payments))
	for _, p := range payments {
		if p.PaymentType == PaymentTypeRefund {
			stats.TotalRefundedAmount += p.Amount
			continue
		}
		switch p.Status {
		case PaymentStatusPaid, PaymentStatusVerified:
			netPaid := math.Max(0, p.Amount-p.RefundedAmount)
			stats.TotalPaidAmount += netPaid
			stats.ByMethod[p.PaymentMethod] += netPaid
		case PaymentStatusPending:
			stats.TotalPendingAmount += p.Amount
		case PaymentStatusRefunded:
			// Already accounted for via refund record or refunded_amount
		}
	}

	return stats, nil
}

// CreateWebhookLog inserts a new payment webhook audit log entry.
func (r *paymentRepository) CreateWebhookLog(log *PaymentWebhookLog) error {
	return r.db.Create(log).Error
}

// UpdateWebhookLog saves updates to an existing payment webhook audit log entry.
func (r *paymentRepository) UpdateWebhookLog(log *PaymentWebhookLog) error {
	return r.db.Save(log).Error
}
