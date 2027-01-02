package payment

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func signWebhookHMAC(secret, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(body))
	return hex.EncodeToString(mac.Sum(nil))
}

func execSignedWebhook(r *gin.Engine, path, body, headerName, headerValue string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if headerName != "" {
		req.Header.Set(headerName, headerValue)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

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
	const testWebhookSecret = "test-webhook-hmac-secret"
	t.Setenv("PAYMENT_WEBHOOK_SECRET", testWebhookSecret)
	t.Setenv("MIDTRANS_SERVER_KEY", "")
	t.Setenv("XENDIT_CALLBACK_TOKEN", "")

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
	webhookBody := `{"provider":"midtrans","gateway_order_id":"` + gwId + `","status":"paid"}`
	if w := execSignedWebhook(r, "/webhook", webhookBody, "X-Webhook-Signature", signWebhookHMAC(testWebhookSecret, webhookBody)); w.Code != http.StatusOK {
		t.Fatalf("HandleWebhook expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if w := execPaymentReq(r, "DELETE", "/payments/"+payId, ""); w.Code != http.StatusOK {
		t.Fatalf("DeletePayment expected 200, got %d", w.Code)
	}

	// Bad JSON (400)
	for _, tc := range []struct{ method, path string }{
		{"POST", "/methods"}, {"PUT", "/methods/1"}, {"POST", "/payments"},
		{"PUT", "/payments/1/verify"}, {"POST", "/payments/1/refund"},
	} {
		if w := execPaymentReq(r, tc.method, tc.path, `{bad`); w.Code != http.StatusBadRequest {
			t.Errorf("%s %s bad json expected 400, got %d", tc.method, tc.path, w.Code)
		}
	}
	if w := execSignedWebhook(r, "/webhook", `{bad`, "X-Webhook-Signature", signWebhookHMAC(testWebhookSecret, `{bad`)); w.Code != http.StatusBadRequest {
		t.Errorf("POST /webhook signed bad json expected 400, got %d", w.Code)
	}

	// Error response from missing IDs on Delete
	if w := execPaymentReq(r, "DELETE", "/payments/missing", ""); w.Code != http.StatusBadRequest {
		t.Errorf("DeletePayment missing expected 400, got %d", w.Code)
	}
	_ = errors.New("unused")
}

func TestPaymentWebhook_SignatureVerification(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newMockPaymentRepo()
	svc := NewPaymentService(repo, nil)
	p, err := svc.CreatePayment(&CreatePaymentRequest{
		ReservationId:   "res-1",
		Amount:          100000,
		GatewayProvider: "midtrans",
		Status:          "pending",
	}, "u1")
	if err != nil {
		t.Fatalf("CreatePayment failed: %v", err)
	}

	mod := &PaymentModule{handler: NewPaymentHandler(svc)}
	r := gin.New()
	api := r.Group("/api")
	mod.RegisterRoutes(api)

	body := `{"provider":"midtrans","gateway_order_id":"` + p.GatewayOrderId + `","status":"paid"}`

	// 1. Fail closed when no secret is configured (503)
	t.Setenv("PAYMENT_WEBHOOK_SECRET", "")
	t.Setenv("MIDTRANS_SERVER_KEY", "")
	t.Setenv("XENDIT_CALLBACK_TOKEN", "")
	if w := execSignedWebhook(r, "/api/payments/webhook", body, "", ""); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when webhook secret unconfigured, got %d", w.Code)
	}

	// 2. Reject missing and invalid HMAC signatures (401)
	const secret = "super-secret-key"
	t.Setenv("PAYMENT_WEBHOOK_SECRET", secret)
	if w := execSignedWebhook(r, "/api/payments/webhook", body, "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when signature missing, got %d", w.Code)
	}
	if w := execSignedWebhook(r, "/api/payments/webhook", body, "X-Webhook-Signature", "deadbeef"); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when signature invalid, got %d", w.Code)
	}
	if w := execSignedWebhook(r, "/api/payments/webhook", body, "X-Webhook-Signature", "not-hex"); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when signature not hex, got %d", w.Code)
	}

	// Ensure payment was NOT modified by rejected calls
	if got, _ := repo.FindPaymentById(p.Id); got.Status != PaymentStatusPending {
		t.Fatalf("payment status must remain pending after rejected webhooks, got %s", got.Status)
	}

	// 3. Accept valid HMAC-SHA256 via X-Webhook-Signature (with sha256= prefix) and X-Signature
	validSig := signWebhookHMAC(secret, body)
	if w := execSignedWebhook(r, "/api/payments/webhook", body, "X-Webhook-Signature", "sha256="+validSig); w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid sha256= HMAC signature, got %d: %s", w.Code, w.Body.String())
	}
	if w := execSignedWebhook(r, "/api/payments/webhook", body, "X-Signature", validSig); w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid X-Signature HMAC, got %d: %s", w.Code, w.Body.String())
	}

	// 4. Reject mismatched amount even with valid signature
	mismatchBody := `{"provider":"midtrans","gateway_order_id":"` + p.GatewayOrderId + `","status":"paid","amount":1}`
	if w := execSignedWebhook(r, "/api/payments/webhook", mismatchBody, "X-Webhook-Signature", signWebhookHMAC(secret, mismatchBody)); w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for mismatched webhook amount, got %d", w.Code)
	}

	// 5. Reject empty gateway_order_id at service layer
	if _, err := svc.HandleWebhook(&PaymentWebhookRequest{GatewayOrderId: "   ", Status: "paid"}); err == nil {
		t.Fatalf("expected error for blank gateway_order_id")
	}

	// 6. Midtrans SHA-512 signature_key verification
	const midtransKey = "SB-Mid-server-TESTKEY"
	t.Setenv("PAYMENT_WEBHOOK_SECRET", "")
	t.Setenv("MIDTRANS_SERVER_KEY", midtransKey)
	badMidBody := `{"provider":"midtrans","gateway_order_id":"` + p.GatewayOrderId + `","status_code":"200","gross_amount":"100000.00","signature_key":"bad","status":"settlement"}`
	if w := execSignedWebhook(r, "/api/payments/webhook", badMidBody, "", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for bad midtrans signature_key, got %d", w.Code)
	}
	sum := sha512.Sum512([]byte(p.GatewayOrderId + "200" + "100000.00" + midtransKey))
	goodMidSig := hex.EncodeToString(sum[:])
	goodMidBody := `{"provider":"midtrans","gateway_order_id":"` + p.GatewayOrderId + `","status_code":"200","gross_amount":"100000.00","signature_key":"` + goodMidSig + `","status":"settlement"}`
	if w := execSignedWebhook(r, "/api/payments/webhook", goodMidBody, "", ""); w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid midtrans signature_key, got %d: %s", w.Code, w.Body.String())
	}

	// 7. Xendit X-Callback-Token verification
	const xenditToken = "xnd-callback-token"
	t.Setenv("MIDTRANS_SERVER_KEY", "")
	t.Setenv("XENDIT_CALLBACK_TOKEN", xenditToken)
	xenditBody := `{"provider":"xendit","gateway_order_id":"` + p.GatewayOrderId + `","status":"paid"}`
	if w := execSignedWebhook(r, "/api/payments/webhook", xenditBody, "X-Callback-Token", "wrong-token"); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong xendit callback token, got %d", w.Code)
	}
	if w := execSignedWebhook(r, "/api/payments/webhook", body, "X-Callback-Token", xenditToken); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for xendit token with midtrans provider, got %d", w.Code)
	}
	if w := execSignedWebhook(r, "/api/payments/webhook", xenditBody, "X-Callback-Token", xenditToken); w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid xendit callback token, got %d: %s", w.Code, w.Body.String())
	}
}
