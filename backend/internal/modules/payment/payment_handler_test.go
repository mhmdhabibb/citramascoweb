package payment

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupPaymentRouter(h *PaymentHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", "user-1")
		c.Next()
	})
	r.GET("/methods", h.GetPaymentMethods)
	r.POST("/methods", h.CreatePaymentMethod)
	r.PUT("/methods/:id", h.UpdatePaymentMethod)
	r.DELETE("/methods/:id", h.DeletePaymentMethod)
	r.GET("/payments", h.GetPayments)
	r.GET("/payments/:id", h.GetPaymentById)
	r.GET("/reservations/:reservationId/payments", h.GetReservationPayments)
	r.GET("/stats", h.GetSummaryStats)
	r.POST("/payments", h.CreatePayment)
	r.PUT("/payments/:id/verify", h.VerifyPayment)
	r.POST("/payments/:id/refund", h.RefundPayment)
	r.DELETE("/payments/:id", h.DeletePayment)
	r.POST("/webhook", h.HandleWebhook)
	return r
}

func execPaymentReq(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestPaymentService_MethodsAndEdges(t *testing.T) {
	repo := newMockPaymentRepo()
	svc := NewPaymentService(repo, nil)

	// maskCardNumber edges
	if got := maskCardNumber(""); got != "" {
		t.Errorf("expected empty mask, got %q", got)
	}
	if got := maskCardNumber("12"); got != "12" {
		t.Errorf("expected short card unchanged, got %q", got)
	}

	// Payment methods CRUD
	active := true
	reqRef := true
	m, err := svc.CreatePaymentMethod(&CreatePaymentMethodRequest{
		Code: " QRIS ", Name: "QRIS Dynamic", IsActive: &active, RequiresRef: &reqRef,
	})
	if err != nil || m.Code != "qris" || m.Category != "cash" || m.AccountCode != "1-100" {
		t.Fatalf("CreatePaymentMethod failed: %+v, err=%v", m, err)
	}
	methods, err := svc.GetPaymentMethods(true)
	if err != nil || len(methods) != 1 {
		t.Fatalf("GetPaymentMethods failed: %v", err)
	}
	sv := 1.5
	isAct := false
	reqRefFalse := false
	updated, err := svc.UpdatePaymentMethod(m.Id, &UpdatePaymentMethodRequest{
		Name: "QRIS Updated", Category: "ewallet", SurchargeType: "percentage",
		SurchargeValue: &sv, AccountCode: "1-105", IsActive: &isAct, RequiresRef: &reqRefFalse,
	})
	if err != nil || updated.IsActive || updated.SurchargeValue != 1.5 {
		t.Fatalf("UpdatePaymentMethod failed: %+v, err=%v", updated, err)
	}
	if _, err := svc.UpdatePaymentMethod("missing", &UpdatePaymentMethodRequest{Name: "X"}); err == nil {
		t.Errorf("expected error updating missing payment method")
	}
	if err := svc.DeletePaymentMethod(m.Id); err != nil {
		t.Fatalf("DeletePaymentMethod failed: %v", err)
	}

	// GetPayments pagination normalization & stats
	if _, _, err := svc.GetPayments(PaymentFilter{Page: 0, Limit: 0}); err != nil {
		t.Fatalf("GetPayments failed: %v", err)
	}
	if _, err := svc.GetSummaryStats("", ""); err != nil {
		t.Fatalf("GetSummaryStats failed: %v", err)
	}

	// CreatePayment validation errors
	if _, err := svc.CreatePayment(&CreatePaymentRequest{Amount: 0}, "u1"); err == nil {
		t.Errorf("expected error for amount <= 0")
	}
	if _, err := svc.CreatePayment(&CreatePaymentRequest{ReservationId: "bad", Amount: 100}, "u1"); err == nil {
		t.Errorf("expected error for missing reservation")
	}
	if _, err := svc.CreatePayment(&CreatePaymentRequest{ReservationId: "res-1", Amount: 100, Status: "unknown"}, "u1"); err == nil {
		t.Errorf("expected error for invalid status")
	}

	// Full payment + DeletePayment + GetReservationPayments
	p, err := svc.CreatePayment(&CreatePaymentRequest{ReservationId: "res-1", Amount: 2397600}, "u1")
	if err != nil || p.PaymentType != PaymentTypeFullPayment {
		t.Fatalf("expected full payment, got %+v err=%v", p, err)
	}
	summary, err := svc.GetReservationPayments("res-1")
	if err != nil || summary.ReservationCode != "123456" {
		t.Fatalf("GetReservationPayments failed: %v", err)
	}
	if _, err := svc.GetReservationPayments("missing"); err == nil {
		t.Errorf("expected error for missing reservation summary")
	}
	if err := svc.DeletePayment(p.Id); err != nil {
		t.Fatalf("DeletePayment failed: %v", err)
	}
	if err := svc.DeletePayment("missing"); err == nil {
		t.Errorf("expected error deleting missing payment")
	}

	// Webhook error path
	if _, err := svc.HandleWebhook(&PaymentWebhookRequest{GatewayOrderId: "missing", Status: "paid"}); err == nil {
		t.Errorf("expected webhook error for missing order")
	}
	// Verify/Refund edge errors
	p2, _ := svc.CreatePayment(&CreatePaymentRequest{
		ReservationId: "res-1", Amount: 50000, GatewayProvider: "midtrans", Status: "pending",
	}, "u1")
	if _, err := svc.HandleWebhook(&PaymentWebhookRequest{GatewayOrderId: p2.GatewayOrderId, Status: "weird"}); err == nil {
		t.Errorf("expected error for unrecognized webhook status")
	}
	if _, err := svc.HandleWebhook(&PaymentWebhookRequest{GatewayOrderId: p2.GatewayOrderId, Status: "pending"}); err != nil {
		t.Fatalf("expected pending webhook to succeed: %v", err)
	}
	if _, err := svc.HandleWebhook(&PaymentWebhookRequest{GatewayOrderId: p2.GatewayOrderId, Status: "failed"}); err != nil {
		t.Fatalf("expected failed webhook to succeed: %v", err)
	}
	if _, err := svc.RefundPayment(p2.Id, "u1", &RefundPaymentRequest{Amount: 1000}); err == nil {
		t.Errorf("expected error refunding failed payment")
	}
	if _, err := svc.HandleWebhook(&PaymentWebhookRequest{GatewayOrderId: p2.GatewayOrderId, Status: "refunded"}); err != nil {
		t.Fatalf("expected refunded webhook to succeed: %v", err)
	}
	if _, err := svc.VerifyPayment(p2.Id, "u1", &VerifyPaymentRequest{Status: "verified"}); err == nil {
		t.Errorf("expected error verifying refunded payment")
	}
}

func TestPaymentHandler_AllEndpoints(t *testing.T) {
	repo := newMockPaymentRepo()
	h := NewPaymentHandler(NewPaymentService(repo, nil))
	r := setupPaymentRouter(h)

	// Methods
	if w := execPaymentReq(r, "POST", "/methods", `{"code":"cash","name":"Cash"}`); w.Code != http.StatusCreated {
		t.Fatalf("CreatePaymentMethod expected 201, got %d", w.Code)
	}
	if w := execPaymentReq(r, "GET", "/methods?active_only=true", ""); w.Code != http.StatusOK {
		t.Fatalf("GetPaymentMethods expected 200, got %d", w.Code)
	}
	var methodId string
	for id := range repo.methods {
		methodId = id
	}
	if w := execPaymentReq(r, "PUT", "/methods/"+methodId, `{"name":"Cash Updated"}`); w.Code != http.StatusOK {
		t.Fatalf("UpdatePaymentMethod expected 200, got %d", w.Code)
	}
	if w := execPaymentReq(r, "DELETE", "/methods/"+methodId, ""); w.Code != http.StatusOK {
		t.Fatalf("DeletePaymentMethod expected 200, got %d", w.Code)
	}

	// Payments
	if w := execPaymentReq(r, "POST", "/payments", `{"reservation_id":"res-1","amount":100000,"gateway_provider":"midtrans"}`); w.Code != http.StatusCreated {
		t.Fatalf("CreatePayment expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var payId, gwId string
	for id, p := range repo.payments {
		payId = id
		gwId = p.GatewayOrderId
	}
	if w := execPaymentReq(r, "GET", "/payments?page=1&limit=10", ""); w.Code != http.StatusOK {
		t.Fatalf("GetPayments expected 200, got %d", w.Code)
	}
	if w := execPaymentReq(r, "GET", "/payments/"+payId, ""); w.Code != http.StatusOK {
		t.Fatalf("GetPaymentById expected 200, got %d", w.Code)
	}
	if w := execPaymentReq(r, "GET", "/payments/missing", ""); w.Code != http.StatusNotFound {
		t.Fatalf("GetPaymentById missing expected 404, got %d", w.Code)
	}
	if w := execPaymentReq(r, "GET", "/reservations/res-1/payments", ""); w.Code != http.StatusOK {
		t.Fatalf("GetReservationPayments expected 200, got %d", w.Code)
	}
	if w := execPaymentReq(r, "GET", "/reservations/missing/payments", ""); w.Code != http.StatusNotFound {
		t.Fatalf("GetReservationPayments missing expected 404, got %d", w.Code)
	}
	if w := execPaymentReq(r, "GET", "/stats", ""); w.Code != http.StatusOK {
		t.Fatalf("GetSummaryStats expected 200, got %d", w.Code)
	}
	if w := execPaymentReq(r, "PUT", "/payments/"+payId+"/verify", `{"status":"verified"}`); w.Code != http.StatusOK {
		t.Fatalf("VerifyPayment expected 200, got %d", w.Code)
	}
	if w := execPaymentReq(r, "POST", "/payments/"+payId+"/refund", `{"amount":50000,"reason":"test"}`); w.Code != http.StatusCreated {
		t.Fatalf("RefundPayment expected 201, got %d", w.Code)
	}
	if w := execPaymentReq(r, "POST", "/webhook", `{"provider":"midtrans","gateway_order_id":"`+gwId+`","status":"paid"}`); w.Code != http.StatusOK {
		t.Fatalf("HandleWebhook expected 200, got %d", w.Code)
	}
	if w := execPaymentReq(r, "DELETE", "/payments/"+payId, ""); w.Code != http.StatusOK {
		t.Fatalf("DeletePayment expected 200, got %d", w.Code)
	}

	// Bad JSON (400)
	for _, tc := range []struct{ method, path string }{
		{"POST", "/methods"}, {"PUT", "/methods/1"}, {"POST", "/payments"},
		{"PUT", "/payments/1/verify"}, {"POST", "/payments/1/refund"}, {"POST", "/webhook"},
	} {
		if w := execPaymentReq(r, tc.method, tc.path, `{bad`); w.Code != http.StatusBadRequest {
			t.Errorf("%s %s bad json expected 400, got %d", tc.method, tc.path, w.Code)
		}
	}

	// Error response from missing IDs on Delete
	if w := execPaymentReq(r, "DELETE", "/payments/missing", ""); w.Code != http.StatusBadRequest {
		t.Errorf("DeletePayment missing expected 400, got %d", w.Code)
	}
	_ = errors.New("unused")
}
