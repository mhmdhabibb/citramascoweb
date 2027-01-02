package payment

import (
	"citramascoweb-backend/config"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	ctxWebhookVerified = "payment_webhook_verified"
	ctxWebhookRawBody  = "payment_webhook_raw_body"
	maxWebhookBodySize = 1 << 20 // 1 MiB
)

type webhookAuthPayload struct {
	Provider       string `json:"provider"`
	OrderId        string `json:"order_id"`
	GatewayOrderId string `json:"gateway_order_id"`
	StatusCode     string `json:"status_code"`
	GrossAmount    string `json:"gross_amount"`
	SignatureKey   string `json:"signature_key"`
}

// VerifyWebhookMiddleware enforces payment gateway signature/token verification
// (fail-closed) before reaching the webhook handler.
func VerifyWebhookMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		rawBody, status, err := readAndVerifyWebhook(c)
		if err != nil {
			c.AbortWithStatusJSON(status, gin.H{"success": false, "message": err.Error()})
			return
		}
		c.Set(ctxWebhookRawBody, rawBody)
		c.Set(ctxWebhookVerified, true)
		c.Next()
	}
}

func readAndVerifyWebhook(c *gin.Context) ([]byte, int, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxWebhookBodySize)
	rawBody, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil, http.StatusRequestEntityTooLarge, errors.New("webhook payload too large or unreadable")
	}
	status, err := verifyWebhookSignature(c.Request.Header, rawBody)
	if err != nil {
		return nil, status, err
	}
	return rawBody, http.StatusOK, nil
}

func verifyWebhookSignature(headers http.Header, rawBody []byte) (int, error) {
	hmacSecret := strings.TrimSpace(config.Config("PAYMENT_WEBHOOK_SECRET"))
	midtransKey := strings.TrimSpace(config.Config("MIDTRANS_SERVER_KEY"))
	xenditToken := strings.TrimSpace(config.Config("XENDIT_CALLBACK_TOKEN"))

	if hmacSecret == "" && midtransKey == "" && xenditToken == "" {
		return http.StatusServiceUnavailable, errors.New("payment webhook verification secret is not configured")
	}

	// 1. Generic HMAC-SHA256 signature header (X-Webhook-Signature or X-Signature).
	sigHeader := strings.TrimSpace(headers.Get("X-Webhook-Signature"))
	if sigHeader == "" {
		sigHeader = strings.TrimSpace(headers.Get("X-Signature"))
	}
	if sigHeader != "" {
		if hmacSecret == "" {
			return http.StatusUnauthorized, errors.New("webhook HMAC secret is not configured")
		}
		sigHex := strings.TrimPrefix(strings.ToLower(sigHeader), "sha256=")
		providedSig, err := hex.DecodeString(sigHex)
		if err != nil || len(providedSig) == 0 {
			return http.StatusUnauthorized, errors.New("invalid webhook signature format")
		}
		mac := hmac.New(sha256.New, []byte(hmacSecret))
		_, _ = mac.Write(rawBody)
		expectedSig := mac.Sum(nil)
		if !hmac.Equal(providedSig, expectedSig) {
			return http.StatusUnauthorized, errors.New("invalid webhook signature")
		}
		return http.StatusOK, nil
	}

	// 2. Xendit callback token header (X-Callback-Token).
	if cbToken := strings.TrimSpace(headers.Get("X-Callback-Token")); cbToken != "" {
		if xenditToken == "" {
			return http.StatusUnauthorized, errors.New("xendit callback token is not configured")
		}
		var meta webhookAuthPayload
		if err := json.Unmarshal(rawBody, &meta); err == nil {
			provider := strings.ToLower(strings.TrimSpace(meta.Provider))
			if provider != "" && provider != "xendit" {
				return http.StatusUnauthorized, errors.New("callback token does not match webhook provider")
			}
		}
		if subtle.ConstantTimeCompare([]byte(cbToken), []byte(xenditToken)) != 1 {
			return http.StatusUnauthorized, errors.New("invalid webhook callback token")
		}
		return http.StatusOK, nil
	}

	// 3. Midtrans SHA-512 signature_key in JSON body.
	var meta webhookAuthPayload
	if err := json.Unmarshal(rawBody, &meta); err == nil && strings.TrimSpace(meta.SignatureKey) != "" {
		if midtransKey == "" {
			return http.StatusUnauthorized, errors.New("midtrans server key is not configured")
		}
		provider := strings.ToLower(strings.TrimSpace(meta.Provider))
		if provider != "" && provider != "midtrans" {
			return http.StatusUnauthorized, errors.New("signature_key does not match webhook provider")
		}
		orderID := strings.TrimSpace(meta.OrderId)
		if orderID == "" {
			orderID = strings.TrimSpace(meta.GatewayOrderId)
		}
		statusCode := strings.TrimSpace(meta.StatusCode)
		grossAmount := strings.TrimSpace(meta.GrossAmount)
		if orderID == "" || statusCode == "" || grossAmount == "" {
			return http.StatusUnauthorized, errors.New("missing fields required for midtrans signature verification")
		}
		sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + midtransKey))
		expectedHex := hex.EncodeToString(sum[:])
		providedHex := strings.ToLower(strings.TrimSpace(meta.SignatureKey))
		if subtle.ConstantTimeCompare([]byte(providedHex), []byte(expectedHex)) != 1 {
			return http.StatusUnauthorized, errors.New("invalid midtrans webhook signature")
		}
		return http.StatusOK, nil
	}

	return http.StatusUnauthorized, errors.New("missing webhook signature")
}
