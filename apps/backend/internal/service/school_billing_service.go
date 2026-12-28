package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"tka/apps/backend/internal/domain"
)

// SchoolBillingService memungkinkan sekolah sebagai pelanggan B2C membeli atau
// memperpanjang paket langganan sendiri setelah disetujui admin. Gateway
// pembayaran mengikuti provider aktif (Xendit atau Duitku) lewat
// PaymentService, dengan invoice berprefix "SCH-" yang dirutekan oleh webhook
// payment ke layanan ini.
type SchoolBillingService struct {
	repository domain.SchoolBillingRepository
	schools    domain.SchoolRepository
	payment    domain.PaymentService
	now        func() time.Time
}

func NewSchoolBillingService(repository domain.SchoolBillingRepository, schools domain.SchoolRepository) *SchoolBillingService {
	return &SchoolBillingService{repository: repository, schools: schools, now: time.Now}
}

func (s *SchoolBillingService) ConfigurePaymentGateway(payment domain.PaymentService) {
	s.payment = payment
}

func (s *SchoolBillingService) ListPackages(ctx context.Context) ([]domain.SchoolPackage, error) {
	return s.repository.ListPackages(ctx, true)
}

func (s *SchoolBillingService) ListAdminPackages(ctx context.Context) ([]domain.SchoolPackage, error) {
	return s.repository.ListPackages(ctx, false)
}

func (s *SchoolBillingService) validatePackage(input *domain.SchoolPackageInput) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))
	input.PackageKind = strings.ToLower(strings.TrimSpace(input.PackageKind))
	if input.Currency == "" {
		input.Currency = "IDR"
	}
	if input.PackageKind != "addon" {
		input.PackageKind = "base"
	}
	if input.Name == "" || len(input.Name) > 120 || len(input.Description) > 2000 ||
		input.PriceAmount <= 0 || input.PriceAmount > 1_000_000_000_000 ||
		input.ValidityDays < 1 || input.ValidityDays > 3650 ||
		input.StudentLimit < 0 || input.TeacherLimit < 0 || len(input.Currency) != 3 {
		return domain.ErrInvalidSchoolPackage
	}
	if input.PackageKind == "addon" && input.TeacherLimit <= 0 {
		return domain.ErrInvalidSchoolPackage
	}
	return nil
}

func (s *SchoolBillingService) CreatePackage(ctx context.Context, input domain.SchoolPackageInput) (*domain.SchoolPackage, error) {
	if err := s.validatePackage(&input); err != nil {
		return nil, err
	}
	return s.repository.CreatePackage(ctx, input)
}

func (s *SchoolBillingService) UpdatePackage(ctx context.Context, id string, input domain.SchoolPackageInput) (*domain.SchoolPackage, error) {
	if !validUUID(id) {
		return nil, domain.ErrInvalidSchoolPackage
	}
	if err := s.validatePackage(&input); err != nil {
		return nil, err
	}
	return s.repository.UpdatePackage(ctx, id, input)
}

// Status hanya untuk operator sekolah yang sudah aktif (pending ditolak).
func (s *SchoolBillingService) Status(ctx context.Context, actorID, schoolID string) (*domain.SchoolBillingStatus, error) {
	if !validUUID(actorID) || !validUUID(schoolID) {
		return nil, domain.ErrSchoolAccessDenied
	}
	return s.repository.GetBillingStatus(ctx, actorID, schoolID)
}

func (s *SchoolBillingService) ListOrders(ctx context.Context, actorID, schoolID string) ([]domain.SchoolOrder, error) {
	if !validUUID(actorID) || !validUUID(schoolID) {
		return nil, domain.ErrSchoolAccessDenied
	}
	if _, err := s.repository.GetBillingStatus(ctx, actorID, schoolID); err != nil {
		return nil, err
	}
	return s.repository.ListOrders(ctx, schoolID)
}

// Checkout membuat order SCH- dan sesi pembayaran gateway pada sekolah aktif.
func (s *SchoolBillingService) Checkout(ctx context.Context, actorID, schoolID string, packageID string) (*domain.SchoolOrder, error) {
	if s.payment == nil || !validUUID(actorID) || !validUUID(schoolID) || !validUUID(packageID) {
		return nil, domain.ErrInvalidPayment
	}
	status, err := s.repository.GetBillingStatus(ctx, actorID, schoolID)
	if err != nil {
		return nil, err
	}
	if status.SchoolStatus != "active" {
		return nil, domain.ErrSchoolRegistrationPending
	}
	pkg, err := s.repository.GetPackage(ctx, packageID)
	if err != nil {
		return nil, err
	}
	if !pkg.Active {
		return nil, domain.ErrSchoolPackageInactive
	}
	if pkg.PackageKind == "addon" && !status.Active {
		return nil, domain.ErrInvalidSchoolPackage
	}
	// Lanjutkan order pending yang masih berlaku untuk paket sama (hindari
	// invoice ganda saat operator membuka ulang halaman pembayaran).
	if existing, e := s.repository.ListOrders(ctx, schoolID); e == nil {
		now := s.now().UTC()
		for i := range existing {
			item := existing[i]
			if item.PackageID == packageID && item.Status == "pending" && item.ExpiresAt != nil && item.ExpiresAt.After(now) && item.PaymentURL != "" {
				return &item, nil
			}
		}
	}
	now := s.now().UTC()
	expires := now.Add(30 * time.Minute)
	order, err := s.repository.CreateOrder(ctx, domain.SchoolOrder{
		SchoolID: schoolID, PackageID: pkg.ID, ActorUserID: actorID, PackageName: pkg.Name,
		PackageKind:   pkg.PackageKind,
		InvoiceNumber: "SCH-" + now.Format("20060102-150405") + "-" + strings.ToUpper(uuid.NewString()[:8]),
		Amount:        pkg.PriceAmount, Currency: pkg.Currency, ValidityDays: pkg.ValidityDays,
		ExpiresAt: &expires, CreatedAt: now,
	})
	if err != nil {
		return nil, err
	}
	session, err := s.payment.CreateExternalPaymentSession(ctx, domain.Transaction{
		ID: order.ID, UserID: actorID, PackageID: pkg.ID, InvoiceNumber: order.InvoiceNumber,
		Amount: float64(order.Amount), PaymentStatus: "pending", ExpiresAt: &expires, CreatedAt: now,
	})
	if err != nil {
		return nil, err
	}
	if session.ExpiresAt != nil {
		expires = *session.ExpiresAt
	}
	return s.repository.AttachOrderSession(ctx, order.ID, session.URL, session.ID, expires)
}

// HandleGatewayPayment dipanggil PaymentHandler untuk invoice berprefix SCH-.
func (s *SchoolBillingService) HandleGatewayPayment(ctx context.Context, event domain.PaymentWebhookRequest) (bool, error) {
	if event.PaymentStatus != "paid" && event.PaymentStatus != "failed" && event.PaymentStatus != "expired" {
		return false, domain.ErrInvalidPayment
	}
	order, err := s.repository.GetOrderByInvoice(ctx, event.InvoiceNumber)
	if err != nil {
		return false, err
	}
	raw, _ := json.Marshal(event)
	sum := sha256.Sum256(raw)
	seen, err := s.repository.RecordOrderEvent(ctx, event.EventID, order.ID, event.InvoiceNumber, hex.EncodeToString(sum[:]), event.PaymentStatus)
	if err != nil {
		return false, err
	}
	if !seen {
		return false, nil
	}
	paidAt := s.now().UTC()
	if event.PaidAt != nil {
		paidAt = event.PaidAt.UTC()
	}
	_, changed, err := s.repository.SetOrderStatus(ctx, event.InvoiceNumber, int64(event.Amount), event.PaymentStatus, paidAt)
	if err != nil && !errors.Is(err, domain.ErrSchoolOrderNotPending) {
		return changed, err
	}
	return changed, nil
}

var _ domain.SchoolBillingService = (*SchoolBillingService)(nil)
