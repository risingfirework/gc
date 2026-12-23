package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"tka/apps/backend/internal/domain"
	"tka/apps/backend/internal/security"
)

const webhookTolerance = 5 * time.Minute

// transactionExpiryWindow adalah jendela waktu invoice pending boleh dibayar.
const transactionExpiryWindow = 30 * time.Minute

type HMACPaymentGateway struct {
	secret      []byte
	checkoutURL string
}

func NewHMACPaymentGateway(secret, checkoutURL string) *HMACPaymentGateway {
	return &HMACPaymentGateway{secret: []byte(secret), checkoutURL: strings.TrimRight(checkoutURL, "/")}
}

func (g *HMACPaymentGateway) CreatePaymentSession(_ context.Context, transaction domain.Transaction) (*domain.PaymentSession, error) {
	base, err := url.Parse(g.checkoutURL)
	if err != nil {
		return nil, fmt.Errorf("parse payment checkout URL: %w", err)
	}
	localHTTP := base.Scheme == "http" && (base.Hostname() == "localhost" || base.Hostname() == "127.0.0.1")
	if base.Scheme != "https" && !localHTTP {
		return nil, fmt.Errorf("payment checkout URL must use https outside localhost")
	}
	amount := strconv.FormatFloat(transaction.Amount, 'f', 2, 64)
	mac := hmac.New(sha256.New, g.secret)
	_, _ = mac.Write([]byte(transaction.InvoiceNumber + "." + amount))
	query := base.Query()
	query.Set("invoice_number", transaction.InvoiceNumber)
	query.Set("amount", amount)
	query.Set("signature", hex.EncodeToString(mac.Sum(nil)))
	base.RawQuery = query.Encode()
	return &domain.PaymentSession{ID: transaction.InvoiceNumber, URL: base.String(), ExpiresAt: transaction.ExpiresAt}, nil
}

func (g *HMACPaymentGateway) CreateRefund(context.Context, domain.Transaction, string) (*domain.PaymentRefund, error) {
	return nil, domain.ErrTransactionNotRefundable
}

func (g *HMACPaymentGateway) VerifyWebhook(rawBody []byte, auth domain.WebhookAuth, now time.Time) error {
	timestamp := auth.Timestamp
	signature := auth.Signature
	unix, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return domain.ErrInvalidWebhookSignature
	}
	sentAt := time.Unix(unix, 0)
	if delta := now.Sub(sentAt); delta > webhookTolerance || delta < -webhookTolerance {
		return domain.ErrInvalidWebhookSignature
	}
	provided, err := hex.DecodeString(strings.TrimSpace(signature))
	if err != nil {
		return domain.ErrInvalidWebhookSignature
	}
	mac := hmac.New(sha256.New, g.secret)
	_, _ = mac.Write([]byte(timestamp))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(rawBody)
	if !hmac.Equal(provided, mac.Sum(nil)) {
		return domain.ErrInvalidWebhookSignature
	}
	return nil
}

// ParseWebhook mendecode payload webhook kanonis (event_id, invoice_number,
// payment_status, amount) dengan validasi ketat.
func (g *HMACPaymentGateway) ParseWebhook(rawBody []byte) (*domain.PaymentWebhookRequest, error) {
	var event domain.PaymentWebhookRequest
	decoder := json.NewDecoder(bytes.NewReader(rawBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&event); err != nil {
		return nil, domain.ErrInvalidPayment
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return nil, domain.ErrInvalidPayment
	}
	return &event, nil
}

// PaymentSettingsEnv adalah nilai konfigurasi dari environment yang menjadi
// fallback/label saat admin belum menyimpan pengaturan via panel.
type PaymentSettingsEnv struct {
	Provider           string
	MerchantCode       string
	SecretKey          string
	WebhookToken       string
	BaseURL            string
	CallbackURL        string
	SuccessRedirectURL string
	FailureRedirectURL string
}

// gatewayRef membungkus gateway aktif dengan tipe konkret yang konsisten
// agar aman disimpan ke sync/atomic.Value (value atomic menolak perubahan
// tipe dinamis antar Store).
type gatewayRef struct {
	gateway domain.PaymentGateway
}

// paymentGatewayGate menyimpan gateway aktif secara atomik sehingga
// konfigurasi pembayaran dapat digunakan ulang tanpa restart server.
type paymentGatewayGate struct {
	value atomic.Value
}

func newPaymentGatewayGate(g domain.PaymentGateway) *paymentGatewayGate {
	gate := &paymentGatewayGate{}
	if g == nil {
		g = NewXenditGateway("", "", "", "", "")
	}
	gate.value.Store(&gatewayRef{gateway: g})
	return gate
}

func (gate *paymentGatewayGate) Get() domain.PaymentGateway {
	return gate.value.Load().(*gatewayRef).gateway
}

func (gate *paymentGatewayGate) Set(g domain.PaymentGateway) {
	gate.value.Store(&gatewayRef{gateway: g})
}

type PaymentService struct {
	repository    domain.PaymentRepository
	gateway       *paymentGatewayGate
	now           func() time.Time
	settingsStore domain.PaymentSettingsStore
	cipher        *security.PaymentCipher
	envDefaults   PaymentSettingsEnv
	environment   string
}

// ensureTenantVisible menolak akses paket tenant-only bagi pengguna yang bukan
// anggota sekolah aktif pemilik paket.
func (s *PaymentService) ensureTenantVisible(ctx context.Context, userID string, item *domain.Package) error {
	if item.Visibility != "tenant" {
		return nil
	}
	if item.TenantSchoolID == "" {
		return domain.ErrPackageNotFound
	}
	member, err := s.repository.IsSchoolMember(ctx, item.TenantSchoolID, userID)
	if err != nil {
		return err
	}
	if !member {
		return domain.ErrPackageNotFound
	}
	return nil
}

func NewPaymentService(repository domain.PaymentRepository, gateway domain.PaymentGateway) *PaymentService {
	return &PaymentService{repository: repository, gateway: newPaymentGatewayGate(gateway), now: time.Now}
}

// ConfigurePaymentSettings mengaktifkan kelola pengaturan pembayaran via
// panel admin (penyimpanan terenkripsi + penggantian gateway hot-reload).
func (s *PaymentService) ConfigurePaymentSettings(store domain.PaymentSettingsStore, cipher *security.PaymentCipher, envDefaults PaymentSettingsEnv, environment string) {
	s.settingsStore = store
	s.cipher = cipher
	s.envDefaults = envDefaults
	s.environment = environment
}

func (s *PaymentService) ListPackages(ctx context.Context, viewerID string, page, perPage int) ([]domain.Package, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	return s.repository.ListPackages(ctx, perPage, (page-1)*perPage, viewerID)
}

func (s *PaymentService) TrackPackageView(ctx context.Context, packageID, visitorKey string) (int64, error) {
	if !validUUID(packageID) || !validUUID(visitorKey) {
		return 0, domain.ErrInvalidPayment
	}
	return s.repository.TrackPackageView(ctx, packageID, visitorKey)
}

func (s *PaymentService) ListMyTransactions(ctx context.Context, userID string) ([]domain.MyTransaction, error) {
	if !validUUID(userID) {
		return nil, domain.ErrInvalidPayment
	}
	return s.repository.ListMyTransactions(ctx, userID)
}

func (s *PaymentService) ListPendingTransactions(ctx context.Context, userID string) ([]domain.PendingTransaction, error) {
	if !validUUID(userID) {
		return nil, domain.ErrInvalidPayment
	}
	return s.repository.ListPendingTransactions(ctx, userID)
}

func (s *PaymentService) ExpirePendingTransactions(ctx context.Context) (int64, error) {
	return s.repository.ExpirePendingTransactions(ctx, s.now().UTC())
}

func (s *PaymentService) GenerateInvoicePDF(ctx context.Context, transactionID, requesterID string, isAdmin bool) ([]byte, string, error) {
	if !validUUID(transactionID) {
		return nil, "", domain.ErrTransactionNotFound
	}
	invoice, err := s.repository.GetInvoice(ctx, transactionID, requesterID, isAdmin)
	if err != nil {
		return nil, "", err
	}
	return RenderInvoicePDF(*invoice), invoice.InvoiceNumber, nil
}

func (s *PaymentService) ListMyPackages(ctx context.Context, userID string) ([]domain.OwnedPackage, error) {
	if !validUUID(userID) {
		return nil, domain.ErrInvalidPayment
	}
	items, err := s.repository.ListMyPackages(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, domain.ErrNoPurchasedPackage
	}
	return items, nil
}

func (s *PaymentService) GetPricingPolicy(ctx context.Context, userID string) (*domain.UserPricingPolicy, error) {
	if !validUUID(userID) {
		return nil, domain.ErrInvalidPayment
	}
	discountPercent, accountActive, err := s.repository.GetUserFinancePolicy(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &domain.UserPricingPolicy{DiscountPercent: discountPercent, AccountActive: accountActive}, nil
}

func (s *PaymentService) ClaimFreePackage(ctx context.Context, userID, packageID string) (*domain.OwnedPackage, error) {
	if !validUUID(userID) || !validUUID(packageID) {
		return nil, domain.ErrInvalidPayment
	}
	item, err := s.repository.GetPackage(ctx, packageID)
	if err != nil {
		return nil, err
	}
	if item.Status != domain.StatusActive {
		return nil, domain.ErrPackageNotFound
	}
	if err := s.ensureTenantVisible(ctx, userID, item); err != nil {
		return nil, err
	}
	if item.Price != 0 {
		return nil, domain.ErrNotFreePackage
	}
	everOwned, err := s.repository.HasEverOwnedPackage(ctx, userID, packageID)
	if err != nil {
		return nil, err
	}
	if everOwned {
		return nil, domain.ErrPackageAlreadyOwned
	}
	return s.repository.ClaimFreePackage(ctx, userID, packageID)
}

func (s *PaymentService) Checkout(ctx context.Context, userID, idempotencyKey string, input domain.CheckoutRequest) (*domain.CheckoutResponse, error) {
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	input.PaymentMethod = strings.ToLower(strings.TrimSpace(input.PaymentMethod))
	if !validUUID(userID) || !validUUID(input.PackageID) || len(idempotencyKey) < 16 || len(idempotencyKey) > 128 || !validPaymentMethod(input.PaymentMethod) {
		return nil, domain.ErrInvalidPayment
	}
	item, err := s.repository.GetPackage(ctx, input.PackageID)
	if err != nil {
		return nil, err
	}
	if item.Status != domain.StatusActive {
		return nil, domain.ErrPackageNotFound
	}
	if item.Price == 0 {
		return nil, domain.ErrNotFreePackage
	}
	if err := s.ensureTenantVisible(ctx, userID, item); err != nil {
		return nil, err
	}
	if err := s.ensurePackageNotOwned(ctx, userID, input.PackageID); err != nil {
		return nil, err
	}
	// Bila sudah ada invoice pending yang masih berlaku, lanjutkan pembayaran
	// tersebut. Ini mencegah popup checkout langsung tertutup karena konflik
	// "pending payment exists" saat pengguna mencoba membayar pesanan lama.
	if existing, err := s.findPendingCheckout(ctx, userID, input.PackageID, idempotencyKey); err != nil {
		return nil, err
	} else if existing != nil {
		if existing.PaymentURL == nil || strings.TrimSpace(*existing.PaymentURL) == "" || existing.ExpiresAt == nil {
			return nil, domain.ErrPaymentInitializing
		}
		return &domain.CheckoutResponse{Transaction: *existing, PaymentURL: *existing.PaymentURL, ExpiresAt: *existing.ExpiresAt}, nil
	}
	// Validasi kode rujukan sebelum invoice dibuat, namun catat atribusinya
	// hanya setelah transaksi benar-benar tersimpan.
	var affiliateID string
	if code := strings.TrimSpace(input.ReferralCode); code != "" {
		affiliateID, err = s.validateCheckoutReferral(ctx, userID, code)
		if err != nil {
			return nil, err
		}
	}
	discountPercent, accountActive, err := s.repository.GetUserFinancePolicy(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !accountActive {
		return nil, domain.ErrInvalidPayment
	}
	discountedAmount := math.Round(item.Price*(100-discountPercent)) / 100
	now := s.now().UTC()
	expiresAt := now.Add(transactionExpiryWindow)
	method := input.PaymentMethod
	transaction := domain.Transaction{
		ID: uuid.NewString(), UserID: userID, PackageID: item.ID,
		InvoiceNumber: "TKA-" + now.Format("20060102-150405") + "-" + strings.ToUpper(uuid.NewString()[:8]),
		Amount:        discountedAmount, PaymentStatus: "pending", PaymentMethod: &method, ExpiresAt: &expiresAt, CreatedAt: now,
	}
	created, ownsInitialization, err := s.repository.ReserveTransaction(ctx, transaction, idempotencyKey)
	if err != nil {
		return nil, err
	}
	if ownsInitialization {
		session, createErr := s.gateway.Get().CreatePaymentSession(ctx, *created)
		if createErr != nil {
			_ = s.repository.FailPaymentInitialization(ctx, created.ID)
			return nil, createErr
		}
		created, err = s.repository.AttachPaymentSession(ctx, created.ID, *session)
		if err != nil {
			return nil, err
		}
	}
	if created.PaymentURL == nil || created.ExpiresAt == nil {
		return nil, domain.ErrPaymentInitializing
	}
	if created.PackageID != input.PackageID || created.PaymentMethod == nil || *created.PaymentMethod != input.PaymentMethod {
		return nil, domain.ErrInvalidPayment
	}
	if affiliateID != "" {
		if err := s.repository.InsertReferral(ctx, affiliateID, userID); err != nil {
			return nil, fmt.Errorf("insert checkout referral: %w", err)
		}
	}
	return &domain.CheckoutResponse{Transaction: *created, PaymentURL: *created.PaymentURL, ExpiresAt: *created.ExpiresAt}, nil
}

func (s *PaymentService) CreateRefund(ctx context.Context, transaction domain.Transaction, reason string) (*domain.PaymentRefund, error) {
	return s.gateway.Get().CreateRefund(ctx, transaction, reason)
}

func (s *PaymentService) CreateExternalPaymentSession(ctx context.Context, transaction domain.Transaction) (*domain.PaymentSession, error) {
	return s.gateway.Get().CreatePaymentSession(ctx, transaction)
}

// ParseWebhook dipakai produk pembayaran lain yang berbagi gateway yang sama.
func (s *PaymentService) ParseWebhook(ctx context.Context, rawBody []byte, auth domain.WebhookAuth) (*domain.PaymentWebhookRequest, error) {
	if err := s.gateway.Get().VerifyWebhook(rawBody, auth, s.now().UTC()); err != nil {
		return nil, err
	}
	return s.gateway.Get().ParseWebhook(rawBody)
}

func (s *PaymentService) ensurePackageNotOwned(ctx context.Context, userID, packageID string) error {
	items, err := s.repository.ListMyPackages(ctx, userID)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.ID == packageID {
			return domain.ErrPackageAlreadyOwned
		}
	}
	return nil
}

// findPendingCheckout mengembalikan invoice pending yang masih berlaku agar
// checkout dapat melanjutkan pembayaran yang tertunda tanpa membuat invoice
// ganda. Bila tidak ada, hasilnya nil.
func (s *PaymentService) findPendingCheckout(ctx context.Context, userID, packageID, idempotencyKey string) (*domain.Transaction, error) {
	item, err := s.repository.GetPendingCheckout(ctx, userID, packageID, idempotencyKey)
	if errors.Is(err, domain.ErrTransactionNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return item, nil
}

// validateCheckoutReferral memvalidasi kode rujukan tanpa mencatat atribusi.
func (s *PaymentService) validateCheckoutReferral(ctx context.Context, userID, code string) (string, error) {
	affiliateID, err := s.repository.FindReferralAffiliate(ctx, code)
	if err != nil {
		if errors.Is(err, domain.ErrReferralNotFound) {
			return "", domain.ErrInvalidReferralCode
		}
		return "", fmt.Errorf("find referral affiliate: %w", err)
	}
	if affiliateID == userID {
		return "", domain.ErrInvalidReferralCode
	}
	return affiliateID, nil
}

func (s *PaymentService) HandleWebhook(ctx context.Context, rawBody []byte, auth domain.WebhookAuth) (bool, error) {
	now := s.now().UTC()
	gateway := s.gateway.Get()
	if err := gateway.VerifyWebhook(rawBody, auth, now); err != nil {
		return false, err
	}
	event, err := gateway.ParseWebhook(rawBody)
	if err != nil {
		return false, domain.ErrInvalidPayment
	}
	event.EventID = strings.TrimSpace(event.EventID)
	event.InvoiceNumber = strings.TrimSpace(event.InvoiceNumber)
	event.PaymentStatus = strings.ToLower(strings.TrimSpace(event.PaymentStatus))
	event.PaymentMethod = strings.ToLower(strings.TrimSpace(event.PaymentMethod))
	if event.EventID == "" || len(event.EventID) > 200 || event.InvoiceNumber == "" || event.Amount < 0 || !validPaymentStatus(event.PaymentStatus) {
		return false, domain.ErrInvalidPayment
	}
	// Hash representasi kanonis, bukan envelope mentah. Xendit dapat mengubah
	// timestamp percobaan pengiriman saat me-retry webhook yang sama.
	canonical, err := json.Marshal(event)
	if err != nil {
		return false, domain.ErrInvalidPayment
	}
	digest := sha256.Sum256(canonical)
	return s.repository.ProcessWebhook(ctx, *event, hex.EncodeToString(digest[:]), now)
}

func validPaymentMethod(value string) bool {
	return value == "qris" || value == "virtual_account" || value == "e_wallet"
}
func validPaymentStatus(value string) bool {
	return value == "paid" || value == "failed" || value == "expired" || value == "refund_pending" || value == "refunded"
}

var _ domain.PaymentGateway = (*HMACPaymentGateway)(nil)
var _ domain.PaymentService = (*PaymentService)(nil)
