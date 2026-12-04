package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"tka/apps/backend/internal/domain"
)

const duitkuTestMerchantCode = "D0001"
const duitkuTestAPIKey = "duitku-test-api-key"

func duitkuTestTransaction() domain.Transaction {
	expires := time.Now().Add(30 * time.Minute)
	return domain.Transaction{ID: "22222222-2222-2222-2222-222222222222", InvoiceNumber: "TKA-20261202-120000-ABCDEF12", Amount: 75000, ExpiresAt: &expires}
}

func TestDuitkuCreatePaymentSession(t *testing.T) {
	fixed := time.UnixMilli(1773728479616)
	var path, timestamp, signature, merchantHeader string
	var body map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		timestamp = r.Header.Get("x-duitku-timestamp")
		signature = r.Header.Get("x-duitku-signature")
		merchantHeader = r.Header.Get("x-duitku-merchantcode")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		_, _ = w.Write([]byte(`{"merchantCode":"D0001","reference":"D0001REF","paymentUrl":"https://app-sandbox.duitku.test/checkout?reference=D0001REF","statusCode":"00","statusMessage":"SUCCESS"}`))
	}))
	defer server.Close()
	gateway := NewDuitkuGateway(duitkuTestMerchantCode, duitkuTestAPIKey, server.URL, "https://app.test/api/v1/webhooks/payment", "https://app.test/success", "")
	gateway.now = func() time.Time { return fixed }
	session, err := gateway.CreatePaymentSession(context.Background(), duitkuTestTransaction())
	if err != nil {
		t.Fatal(err)
	}
	if path != "/api/merchant/createInvoice" || merchantHeader != duitkuTestMerchantCode {
		t.Fatalf("unexpected request: path=%s merchant=%s", path, merchantHeader)
	}
	if timestamp != "1773728479616" {
		t.Fatalf("unexpected timestamp %q", timestamp)
	}
	mac := hmac.New(sha256.New, []byte(duitkuTestAPIKey))
	_, _ = mac.Write([]byte(duitkuTestMerchantCode + timestamp))
	if signature != hex.EncodeToString(mac.Sum(nil)) {
		t.Fatalf("unexpected signature %q", signature)
	}
	if session.ID != "D0001REF" || session.URL != "https://app-sandbox.duitku.test/checkout?reference=D0001REF" {
		t.Fatalf("unexpected session: %+v", session)
	}
	if session.ExpiresAt == nil || !session.ExpiresAt.Equal(fixed.Add(10*time.Minute)) {
		t.Fatalf("unexpected session expiry: %v", session.ExpiresAt)
	}
	if body["paymentAmount"] != float64(75000) || body["merchantOrderId"] != "TKA-20261202-120000-ABCDEF12" || body["expiryPeriod"] != float64(10) {
		t.Fatalf("unexpected body: %#v", body)
	}
	if body["callbackUrl"] != "https://app.test/api/v1/webhooks/payment" || body["returnUrl"] != "https://app.test/success" {
		t.Fatalf("unexpected redirects: %#v", body)
	}
}

func TestDuitkuCreatePaymentSessionRejectsIncompleteResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"merchantCode":"D0001","reference":"","paymentUrl":"","statusCode":"01","statusMessage":"FAILED"}`))
	}))
	defer server.Close()
	gateway := NewDuitkuGateway(duitkuTestMerchantCode, duitkuTestAPIKey, server.URL, "", "", "")
	if _, err := gateway.CreatePaymentSession(context.Background(), duitkuTestTransaction()); err == nil {
		t.Fatal("expected error for incomplete createInvoice response")
	}
}

func TestDuitkuRefundUnsupported(t *testing.T) {
	gateway := NewDuitkuGateway(duitkuTestMerchantCode, duitkuTestAPIKey, defaultDuitkuBaseURL, "", "", "")
	if _, err := gateway.CreateRefund(context.Background(), duitkuTestTransaction(), "alasan"); err != domain.ErrTransactionNotRefundable {
		t.Fatalf("unexpected error: %v", err)
	}
}

func duitkuCallbackBody(amount, resultCode string) []byte {
	values := url.Values{}
	values.Set("merchantCode", duitkuTestMerchantCode)
	values.Set("amount", amount)
	values.Set("merchantOrderId", "TKA-20261202-120000-ABCDEF12")
	values.Set("resultCode", resultCode)
	values.Set("reference", "D0001REF")
	values.Set("paymentCode", "VC")
	mac := hmac.New(sha256.New, []byte(duitkuTestAPIKey))
	_, _ = mac.Write([]byte(duitkuTestMerchantCode + amount + "TKA-20261202-120000-ABCDEF12"))
	values.Set("signature", hex.EncodeToString(mac.Sum(nil)))
	return []byte(values.Encode())
}

func TestDuitkuWebhookPaid(t *testing.T) {
	gateway := NewDuitkuGateway(duitkuTestMerchantCode, duitkuTestAPIKey, defaultDuitkuBaseURL, "", "", "")
	raw := duitkuCallbackBody("75000", "00")
	if err := gateway.VerifyWebhook(raw, domain.WebhookAuth{}, time.Now()); err != nil {
		t.Fatalf("verify webhook: %v", err)
	}
	event, err := gateway.ParseWebhook(raw)
	if err != nil {
		t.Fatalf("parse webhook: %v", err)
	}
	if event.InvoiceNumber != "TKA-20261202-120000-ABCDEF12" || event.PaymentStatus != "paid" || event.Amount != 75000 || event.PaymentMethod != "virtual_account" || event.ProviderSessionID != "D0001REF" {
		t.Fatalf("unexpected event: %+v", event)
	}
	if event.EventID == "" {
		t.Fatal("event id must not be empty")
	}
}

func TestDuitkuWebhookFailed(t *testing.T) {
	gateway := NewDuitkuGateway(duitkuTestMerchantCode, duitkuTestAPIKey, defaultDuitkuBaseURL, "", "", "")
	raw := duitkuCallbackBody("75000", "01")
	if err := gateway.VerifyWebhook(raw, domain.WebhookAuth{}, time.Now()); err != nil {
		t.Fatalf("verify webhook: %v", err)
	}
	event, err := gateway.ParseWebhook(raw)
	if err != nil {
		t.Fatalf("parse webhook: %v", err)
	}
	if event.PaymentStatus != "failed" {
		t.Fatalf("unexpected status: %+v", event)
	}
}

func TestDuitkuWebhookRejectsBadSignature(t *testing.T) {
	gateway := NewDuitkuGateway(duitkuTestMerchantCode, duitkuTestAPIKey, defaultDuitkuBaseURL, "", "", "")
	values, _ := url.ParseQuery(string(duitkuCallbackBody("75000", "00")))
	values.Set("amount", "1")
	if err := gateway.VerifyWebhook([]byte(values.Encode()), domain.WebhookAuth{}, time.Now()); err != domain.ErrInvalidWebhookSignature {
		t.Fatalf("expected invalid signature, got %v", err)
	}
}

func TestDuitkuWebhookRejectsWrongMerchant(t *testing.T) {
	gateway := NewDuitkuGateway("D9999", duitkuTestAPIKey, defaultDuitkuBaseURL, "", "", "")
	if err := gateway.VerifyWebhook(duitkuCallbackBody("75000", "00"), domain.WebhookAuth{}, time.Now()); err != domain.ErrInvalidWebhookSignature {
		t.Fatalf("expected invalid signature, got %v", err)
	}
}
