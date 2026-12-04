package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"tka/apps/backend/internal/domain"
)

const defaultDuitkuBaseURL = "https://api-sandbox.duitku.com"

// duitkuExpiryMinutes adalah nilai expiryPeriod yang didukung Duitku POP.
// Invoice kita berlaku 30 menit, jadi halaman Duitku dibuat lebih pendek agar
// pembayaran tidak pernah diterima setelah invoice kedaluwarsa.
const duitkuExpiryMinutes = 10

const duitkuResponseBodyLimit = 1 << 20

// DuitkuGateway memakai Duitku POP (createInvoice + callback
// x-www-form-urlencoded). Refund tidak tersedia lewat API POP sehingga
// pengembalian dana dilakukan manual dari dashboard Duitku.
type DuitkuGateway struct {
	merchantCode, apiKey, baseURL, callbackURL, successURL, failureURL string
	httpClient                                                         *http.Client
	now                                                                func() time.Time
}

func NewDuitkuGateway(merchantCode, apiKey, baseURL, callbackURL, successURL, failureURL string) *DuitkuGateway {
	return &DuitkuGateway{
		merchantCode: strings.TrimSpace(merchantCode), apiKey: strings.TrimSpace(apiKey),
		baseURL: normalizeDuitkuBaseURL(baseURL), callbackURL: strings.TrimSpace(callbackURL),
		successURL: strings.TrimSpace(successURL), failureURL: strings.TrimSpace(failureURL),
		httpClient: &http.Client{Timeout: 15 * time.Second}, now: time.Now,
	}
}

func normalizeDuitkuBaseURL(value string) string {
	value = strings.TrimRight(strings.TrimSpace(value), "/")
	value = strings.TrimSuffix(value, "/api/merchant")
	if value == "" {
		return defaultDuitkuBaseURL
	}
	return value
}

type duitkuInvoiceRequest struct {
	PaymentAmount   int64        `json:"paymentAmount"`
	MerchantOrderID string       `json:"merchantOrderId"`
	ProductDetails  string       `json:"productDetails"`
	ItemDetails     []duitkuItem `json:"itemDetails,omitempty"`
	CallbackURL     string       `json:"callbackUrl,omitempty"`
	ReturnURL       string       `json:"returnUrl,omitempty"`
	ExpiryPeriod    int          `json:"expiryPeriod"`
}

type duitkuItem struct {
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Quantity int    `json:"quantity"`
}

type duitkuInvoiceResponse struct {
	MerchantCode  string `json:"merchantCode"`
	Reference     string `json:"reference"`
	PaymentURL    string `json:"paymentUrl"`
	StatusCode    string `json:"statusCode"`
	StatusMessage string `json:"statusMessage"`
}

func (g *DuitkuGateway) CreatePaymentSession(ctx context.Context, transaction domain.Transaction) (*domain.PaymentSession, error) {
	if g.merchantCode == "" || g.apiKey == "" {
		return nil, fmt.Errorf("kredensial Duitku belum dikonfigurasi")
	}
	amount := int64(math.Round(transaction.Amount))
	if amount <= 0 || transaction.InvoiceNumber == "" {
		return nil, domain.ErrInvalidPayment
	}
	product := "Pembayaran paket TKA " + transaction.InvoiceNumber
	request := duitkuInvoiceRequest{
		PaymentAmount: amount, MerchantOrderID: transaction.InvoiceNumber, ProductDetails: product,
		ItemDetails:  []duitkuItem{{Name: truncate(product, 50), Price: amount, Quantity: 1}},
		CallbackURL:  g.callbackURL,
		ReturnURL:    firstNonEmpty(g.successURL, g.failureURL),
		ExpiryPeriod: duitkuExpiryMinutes,
	}
	startedAt := g.now().UTC()
	var response duitkuInvoiceResponse
	if err := g.doJSON(ctx, http.MethodPost, "/api/merchant/createInvoice", request, &response); err != nil {
		return nil, err
	}
	if strings.TrimSpace(response.Reference) == "" || strings.TrimSpace(response.PaymentURL) == "" || response.StatusCode != "00" {
		return nil, fmt.Errorf("duitku createInvoice gagal: %s %s", response.StatusCode, truncate(response.StatusMessage, 200))
	}
	// expiryPeriod Duitku dihitung sejak invoice dibuat di sisi provider. Pakai
	// waktu mulai request agar batas lokal tidak pernah lebih panjang dari yang
	// ditampilkan di halaman Duitku.
	expiresAt := startedAt.Add(duitkuExpiryMinutes * time.Minute)
	if transaction.ExpiresAt != nil && transaction.ExpiresAt.Before(expiresAt) {
		expiresAt = *transaction.ExpiresAt
	}
	return &domain.PaymentSession{
		ID: strings.TrimSpace(response.Reference), URL: strings.TrimSpace(response.PaymentURL), ExpiresAt: &expiresAt,
	}, nil
}

// CreateRefund tidak didukung Duitku POP. Refund diproses manual dari
// dashboard merchant agar tidak berpura-pura berhasil.
func (g *DuitkuGateway) CreateRefund(context.Context, domain.Transaction, string) (*domain.PaymentRefund, error) {
	return nil, domain.ErrTransactionNotRefundable
}

func (g *DuitkuGateway) doJSON(ctx context.Context, method, path string, input, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf("encode duitku request: %w", err)
	}
	timestamp := strconv.FormatInt(g.now().UnixMilli(), 10)
	mac := hmac.New(sha256.New, []byte(g.apiKey))
	_, _ = mac.Write([]byte(g.merchantCode + timestamp))
	req, err := http.NewRequestWithContext(ctx, method, g.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-duitku-timestamp", timestamp)
	req.Header.Set("x-duitku-signature", hex.EncodeToString(mac.Sum(nil)))
	req.Header.Set("x-duitku-merchantcode", g.merchantCode)
	resp, err := g.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("call duitku: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, duitkuResponseBodyLimit))
	if err != nil {
		return fmt.Errorf("read duitku response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("duitku returned %s: %s", resp.Status, truncate(string(responseBody), 200))
	}
	if err := json.Unmarshal(responseBody, output); err != nil {
		return fmt.Errorf("decode duitku response: %w", err)
	}
	return nil
}

// VerifyWebhook memvalidasi signature callback Duitku:
// HMAC_SHA256(merchantCode + amount + merchantOrderId, apiKey).
func (g *DuitkuGateway) VerifyWebhook(rawBody []byte, _ domain.WebhookAuth, _ time.Time) error {
	values, err := url.ParseQuery(string(rawBody))
	if err != nil {
		return domain.ErrInvalidWebhookSignature
	}
	merchantCode := strings.TrimSpace(values.Get("merchantCode"))
	amount := strings.TrimSpace(values.Get("amount"))
	orderID := strings.TrimSpace(values.Get("merchantOrderId"))
	provided, err := hex.DecodeString(strings.TrimSpace(values.Get("signature")))
	if err != nil || g.apiKey == "" || merchantCode == "" || amount == "" || orderID == "" || len(provided) == 0 {
		return domain.ErrInvalidWebhookSignature
	}
	if subtleCompare(merchantCode, g.merchantCode) != 1 {
		return domain.ErrInvalidWebhookSignature
	}
	mac := hmac.New(sha256.New, []byte(g.apiKey))
	_, _ = mac.Write([]byte(merchantCode + amount + orderID))
	if !hmac.Equal(provided, mac.Sum(nil)) {
		return domain.ErrInvalidWebhookSignature
	}
	return nil
}

type duitkuCallback struct {
	MerchantCode    string
	Amount          string
	MerchantOrderID string
	ResultCode      string
	Reference       string
	PaymentCode     string
}

func parseDuitkuCallback(rawBody []byte) (*duitkuCallback, error) {
	values, err := url.ParseQuery(string(rawBody))
	if err != nil {
		return nil, domain.ErrInvalidPayment
	}
	callback := &duitkuCallback{
		MerchantCode: strings.TrimSpace(values.Get("merchantCode")), Amount: strings.TrimSpace(values.Get("amount")),
		MerchantOrderID: strings.TrimSpace(values.Get("merchantOrderId")), ResultCode: strings.TrimSpace(values.Get("resultCode")),
		Reference: strings.TrimSpace(values.Get("reference")), PaymentCode: strings.TrimSpace(values.Get("paymentCode")),
	}
	if callback.MerchantCode == "" || callback.Amount == "" || callback.MerchantOrderID == "" || callback.ResultCode == "" || callback.Reference == "" {
		return nil, domain.ErrInvalidPayment
	}
	return callback, nil
}

func (g *DuitkuGateway) ParseWebhook(rawBody []byte) (*domain.PaymentWebhookRequest, error) {
	callback, err := parseDuitkuCallback(rawBody)
	if err != nil {
		return nil, err
	}
	if g.merchantCode != "" && subtleCompare(callback.MerchantCode, g.merchantCode) != 1 {
		return nil, domain.ErrInvalidPayment
	}
	amount, err := strconv.ParseFloat(callback.Amount, 64)
	if err != nil || amount < 0 {
		return nil, domain.ErrInvalidPayment
	}
	status := ""
	switch callback.ResultCode {
	case "00":
		status = "paid"
	case "01":
		status = "failed"
	default:
		return nil, domain.ErrInvalidPayment
	}
	return &domain.PaymentWebhookRequest{
		EventID:           callback.Reference + ":" + callback.MerchantOrderID + ":" + callback.ResultCode,
		InvoiceNumber:     callback.MerchantOrderID,
		PaymentStatus:     status,
		PaymentMethod:     mapDuitkuPaymentMethod(callback.PaymentCode),
		Amount:            amount,
		ProviderSessionID: callback.Reference,
	}, nil
}

func mapDuitkuPaymentMethod(code string) string {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "VC", "VA", "BC", "BR", "M2", "I1", "BT":
		return "virtual_account"
	case "QRIS", "NQ", "SP", "SQ":
		return "qris"
	case "OV", "DA", "SA", "LA", "SL", "BL", "DN", "JP":
		return "e_wallet"
	default:
		return ""
	}
}

func subtleCompare(left, right string) int {
	return subtle.ConstantTimeCompare([]byte(left), []byte(right))
}

var _ domain.PaymentGateway = (*DuitkuGateway)(nil)
