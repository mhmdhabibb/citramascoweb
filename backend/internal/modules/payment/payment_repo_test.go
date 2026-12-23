package payment

import (
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"errors"
	"testing"

	"gorm.io/gorm"
)

func TestPaymentRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewPaymentRepository(db)

	// Payment methods
	state.SetResult([]string{"id", "code", "name", "is_active"}, [][]driver.Value{{"pm-1", "cash", "Cash", true}})
	if _, err := repo.FindPaymentMethods(true); err != nil {
		t.Fatalf("FindPaymentMethods failed: %v", err)
	}
	if _, err := repo.FindPaymentMethodById("pm-1"); err != nil {
		t.Fatalf("FindPaymentMethodById failed: %v", err)
	}
	if _, err := repo.FindPaymentMethodByCode("cash"); err != nil {
		t.Fatalf("FindPaymentMethodByCode failed: %v", err)
	}
	if err := repo.CreatePaymentMethod(&PaymentMethodConfig{Id: "pm-2", Code: "qris"}); err != nil {
		t.Fatalf("CreatePaymentMethod failed: %v", err)
	}
	if err := repo.UpdatePaymentMethod(&PaymentMethodConfig{Id: "pm-2", Code: "qris"}); err != nil {
		t.Fatalf("UpdatePaymentMethod failed: %v", err)
	}
	if err := repo.DeletePaymentMethod("pm-2"); err != nil {
		t.Fatalf("DeletePaymentMethod failed: %v", err)
	}

	// Not found error mappings
	state.QueueError(gorm.ErrRecordNotFound)
	if _, err := repo.FindPaymentMethodById("missing"); err == nil || err.Error() != "payment method not found" {
		t.Errorf("expected 'payment method not found', got %v", err)
	}
	state.QueueError(gorm.ErrRecordNotFound)
	if _, err := repo.FindPaymentById("missing"); err == nil || err.Error() != "payment not found" {
		t.Errorf("expected 'payment not found', got %v", err)
	}
	state.QueueError(gorm.ErrRecordNotFound)
	if _, err := repo.GetReservationSnapshot("missing"); err == nil || err.Error() != "reservation not found" {
		t.Errorf("expected 'reservation not found', got %v", err)
	}

	// Payments queries
	state.Reset()
	state.QueueResult([]string{"count"}, [][]driver.Value{{int64(1)}})
	state.QueueResult([]string{"id", "reservation_id", "amount", "status"}, [][]driver.Value{{"p-1", "r-1", float64(100), "paid"}})
	list, total, err := repo.FindPayments(PaymentFilter{
		ReservationId: "r-1", Status: "paid", PaymentMethod: "cash", PaymentType: "deposit",
		Search: "PAY", StartDate: "2026-01-01", EndDate: "2026-01-31", Page: 0, Limit: 0,
	})
	if err != nil || total != 1 || len(list) != 1 {
		t.Fatalf("FindPayments failed: total=%d len=%d err=%v", total, len(list), err)
	}

	state.SetResult([]string{"id", "reservation_id", "amount", "status"}, [][]driver.Value{{"p-1", "r-1", float64(100), "paid"}})
	if _, err := repo.FindPaymentById("p-1"); err != nil {
		t.Fatalf("FindPaymentById failed: %v", err)
	}
	if _, err := repo.FindPaymentByGatewayOrderId("gw-1"); err != nil {
		t.Fatalf("FindPaymentByGatewayOrderId failed: %v", err)
	}
	if _, err := repo.FindPaymentsByReservationId("r-1"); err != nil {
		t.Fatalf("FindPaymentsByReservationId failed: %v", err)
	}
	if _, err := repo.GetReservationSnapshot("r-1"); err != nil {
		t.Fatalf("GetReservationSnapshot failed: %v", err)
	}

	// Transactional writes (each triggers syncReservationTotals)
	queueSync := func(totalAmt, received, refunded float64) {
		state.QueueResult([]string{"id", "code", "total_price", "total_amount"}, [][]driver.Value{{"r-1", "C1", int64(0), totalAmt}})
		state.QueueResult([]string{"total_received", "total_refunded"}, [][]driver.Value{{received, refunded}})
	}
	state.Reset()
	queueSync(1000, 1000, 0)
	if err := repo.CreatePayment(&Payment{Id: "p-2", ReservationId: "r-1", Amount: 1000}); err != nil {
		t.Fatalf("CreatePayment failed: %v", err)
	}
	queueSync(1000, 500, 0)
	if err := repo.UpdatePayment(&Payment{Id: "p-2", ReservationId: "r-1", Amount: 500}); err != nil {
		t.Fatalf("UpdatePayment failed: %v", err)
	}
	queueSync(1000, 0, 500)
	if err := repo.DeletePayment("p-2", "r-1"); err != nil {
		t.Fatalf("DeletePayment failed: %v", err)
	}
	queueSync(1000, 200, 800)
	if err := repo.ProcessRefund(&Payment{Id: "p-2", ReservationId: "r-1"}, &Payment{Id: "p-3", ReservationId: "r-1"}); err != nil {
		t.Fatalf("ProcessRefund failed: %v", err)
	}
	queueSync(1000, 1000, 0)
	if err := repo.VerifyPaymentWithJournal(&Payment{
		Id: "p-4", ReservationId: "r-1", PaymentNumber: "PAY-1",
		PaymentType: PaymentTypeDeposit, Status: PaymentStatusVerified, Amount: 1000,
	}, ""); err != nil {
		t.Fatalf("VerifyPaymentWithJournal failed: %v", err)
	}

	// Summary stats
	state.Reset()
	state.SetResult([]string{"payment_type", "payment_method", "status", "amount", "refunded_amount"}, [][]driver.Value{
		{"deposit", "cash", "paid", float64(1000), float64(200)},
		{"deposit", "qris", "pending", float64(500), float64(0)},
		{"refund", "cash", "paid", float64(200), float64(0)},
	})
	stats, err := repo.GetSummaryStats("2026-01-01", "2026-01-31")
	if err != nil || stats.TotalPaidAmount != 800 || stats.TotalPendingAmount != 500 || stats.TotalRefundedAmount != 200 {
		t.Fatalf("unexpected stats: %+v err=%v", stats, err)
	}

	// Webhook logs
	if err := repo.CreateWebhookLog(&PaymentWebhookLog{Id: "wl-1"}); err != nil {
		t.Fatalf("CreateWebhookLog failed: %v", err)
	}
	if err := repo.UpdateWebhookLog(&PaymentWebhookLog{Id: "wl-1", Processed: true}); err != nil {
		t.Fatalf("UpdateWebhookLog failed: %v", err)
	}

	// Error path
	state.SetError(errors.New("db error"))
	if _, err := repo.GetSummaryStats("", ""); err == nil {
		t.Errorf("expected error from GetSummaryStats")
	}
}
