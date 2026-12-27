package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"tka/apps/backend/internal/domain"
)

type billingRepoStub struct {
	domain.SchoolBillingRepository
	status   *domain.SchoolBillingStatus
	packages []domain.SchoolPackage
	orders   []domain.SchoolOrder
	created  domain.SchoolOrder
	attached *domain.SchoolOrder
}

func (s *billingRepoStub) GetBillingStatus(context.Context, string, string) (*domain.SchoolBillingStatus, error) {
	return s.status, nil
}

func (s *billingRepoStub) GetPackage(_ context.Context, id string) (*domain.SchoolPackage, error) {
	for _, item := range s.packages {
		if item.ID == id {
			found := item
			return &found, nil
		}
	}
	return nil, domain.ErrSchoolPackageNotFound
}

func (s *billingRepoStub) ListOrders(context.Context, string) ([]domain.SchoolOrder, error) {
	return s.orders, nil
}

func (s *billingRepoStub) CreateOrder(_ context.Context, order domain.SchoolOrder) (*domain.SchoolOrder, error) {
	s.created = order
	return &s.created, nil
}

func (s *billingRepoStub) AttachOrderSession(context.Context, string, string, string, time.Time) (*domain.SchoolOrder, error) {
	return s.attached, nil
}

type billingPaymentStub struct {
	domain.PaymentService
	session *domain.PaymentSession
}

func (s *billingPaymentStub) CreateExternalPaymentSession(context.Context, domain.Transaction) (*domain.PaymentSession, error) {
	return s.session, nil
}

const (
	billingSchoolID  = "5f0c1a3e-2b64-4d11-9a0e-7c3d0b9e2f41"
	billingPackageID = "9a1b2c3d-4e5f-4a6b-8c7d-6e5f4a3b2c1d"
	billingActorID   = "1a2b3c4d-5e6f-4a7b-9c8d-7e6f5a4b3c2d"
)

func newBillingFixture() (*SchoolBillingService, *billingRepoStub) {
	repo := &billingRepoStub{
		status: &domain.SchoolBillingStatus{SchoolID: billingSchoolID, SchoolStatus: "active"},
		packages: []domain.SchoolPackage{{
			ID: billingPackageID, Name: "Standard", PriceAmount: 3500000, Currency: "IDR",
			ValidityDays: 365, StudentLimit: 600, TeacherLimit: 60, Active: true,
		}},
	}
	svc := NewSchoolBillingService(repo, nil)
	svc.now = func() time.Time { return time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC) }
	svc.ConfigurePaymentGateway(&billingPaymentStub{session: &domain.PaymentSession{ID: "sess-1", URL: "https://pay.test/sess-1"}})
	repo.attached = &domain.SchoolOrder{ID: "order-1", InvoiceNumber: "SCH-X", PaymentURL: "https://pay.test/sess-1"}
	return svc, repo
}

func billingTime(value time.Time) *time.Time { return &value }

func TestSchoolBillingCheckoutValidatesOperatorAndPackage(t *testing.T) {
	svc, repo := newBillingFixture()
	order, err := svc.Checkout(context.Background(), billingActorID, billingSchoolID, billingPackageID)
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if order == nil || order.PaymentURL == "" {
		t.Fatalf("order %+v", order)
	}
	if repo.created.InvoiceNumber[:4] != "SCH-" || repo.created.Amount != 3500000 || repo.created.ValidityDays != 365 {
		t.Fatalf("created order %+v", repo.created)
	}

	// Sekolah pending tidak boleh membeli.
	repo.status = &domain.SchoolBillingStatus{SchoolID: billingSchoolID, SchoolStatus: "pending"}
	if _, err := svc.Checkout(context.Background(), billingActorID, billingSchoolID, billingPackageID); !errors.Is(err, domain.ErrSchoolRegistrationPending) {
		t.Fatalf("pending school: %v", err)
	}
	repo.status = &domain.SchoolBillingStatus{SchoolID: billingSchoolID, SchoolStatus: "active"}

	// Paket nonaktif ditolak.
	repo.packages[0].Active = false
	if _, err := svc.Checkout(context.Background(), billingActorID, billingSchoolID, billingPackageID); !errors.Is(err, domain.ErrSchoolPackageInactive) {
		t.Fatalf("inactive package: %v", err)
	}
	repo.packages[0].Active = true

	// Order pending yang masih berlaku dan sudah punya URL dilanjutkan, bukan ganda.
	repo.orders = []domain.SchoolOrder{{
		ID: "old", PackageID: billingPackageID, Status: "pending",
		ExpiresAt:  billingTime(time.Date(2026, 12, 27, 10, 20, 0, 0, time.UTC)),
		PaymentURL: "https://pay.test/sess-0",
	}}
	reused, err := svc.Checkout(context.Background(), billingActorID, billingSchoolID, billingPackageID)
	if err != nil || reused.ID != "old" {
		t.Fatalf("reuse pending: %+v %v", reused, err)
	}
}

func TestSchoolBillingCheckoutRequiresGateway(t *testing.T) {
	svc, _ := newBillingFixture()
	svc.ConfigurePaymentGateway(nil)
	if _, err := svc.Checkout(context.Background(), billingActorID, billingSchoolID, billingPackageID); !errors.Is(err, domain.ErrInvalidPayment) {
		t.Fatalf("tanpa payment service: %v", err)
	}
}

func TestSchoolBillingValidatePackage(t *testing.T) {
	svc, _ := newBillingFixture()
	good := domain.SchoolPackageInput{Name: "Basic", PriceAmount: 1_250_000, ValidityDays: 365, StudentLimit: 200, TeacherLimit: 20}
	if err := svc.validatePackage(&good); err != nil {
		t.Fatalf("paket valid ditolak: %v", err)
	}
	if good.Currency != "IDR" {
		t.Fatalf("currency default: %q", good.Currency)
	}
	for name, mutate := range map[string]func(*domain.SchoolPackageInput){
		"harga nol":     func(i *domain.SchoolPackageInput) { i.PriceAmount = 0 },
		"nama kosong":   func(i *domain.SchoolPackageInput) { i.Name = " " },
		"durasi nol":    func(i *domain.SchoolPackageInput) { i.ValidityDays = 0 },
		"batas negatif": func(i *domain.SchoolPackageInput) { i.StudentLimit = -1 },
	} {
		bad := good
		mutate(&bad)
		if err := svc.validatePackage(&bad); !errors.Is(err, domain.ErrInvalidSchoolPackage) {
			t.Fatalf("%s: %v", name, err)
		}
	}
}
