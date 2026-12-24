package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"tka/apps/backend/internal/domain"
)

type schoolRepositoryStub struct {
	createInput    domain.CreateSchoolRequest
	registerRecord domain.SchoolRegistrationRecord
	brandingInput  domain.UpdateSchoolBrandingRequest
	yearInput      domain.CreateAcademicYearRequest
	canManageErr   error
	activePlan     bool
	brandCalls     int
	brandValue     *domain.SchoolBranding
}

func (s *schoolRepositoryStub) Create(_ context.Context, input domain.CreateSchoolRequest, _ string) (*domain.School, error) {
	s.createInput = input
	return &domain.School{Name: input.Name}, nil
}

func (s *schoolRepositoryStub) RegisterSchool(_ context.Context, record domain.SchoolRegistrationRecord) (*domain.School, error) {
	s.registerRecord = record
	return &domain.School{ID: "school-new", Name: record.SchoolName, Status: "pending"}, nil
}

func (s *schoolRepositoryStub) ListForUser(context.Context, string) ([]domain.School, error) {
	return nil, nil
}

func (s *schoolRepositoryStub) GetMembership(context.Context, string, string) (*domain.SchoolMembership, error) {
	return nil, nil
}

func (s *schoolRepositoryStub) ListAcademicYears(context.Context, string, string) ([]domain.AcademicYear, error) {
	return nil, nil
}

func (s *schoolRepositoryStub) CreateAcademicYear(_ context.Context, _, _ string, input domain.CreateAcademicYearRequest) (*domain.AcademicYear, error) {
	s.yearInput = input
	return &domain.AcademicYear{Name: input.Name}, nil
}

func (s *schoolRepositoryStub) SetCurrentAcademicYear(context.Context, string, string, string) error {
	return nil
}

func (s *schoolRepositoryStub) ListSchoolClasses(context.Context, string, string, string) ([]domain.SchoolClass, error) {
	return nil, nil
}

func (s *schoolRepositoryStub) CreateSchoolClass(_ context.Context, _, _ string, input domain.CreateSchoolClassRequest) (*domain.SchoolClass, error) {
	return &domain.SchoolClass{Name: input.Name, GradeLevel: input.GradeLevel}, nil
}

func (s *schoolRepositoryStub) ListSchoolSubjects(context.Context, string, string) ([]domain.SchoolSubject, error) {
	return nil, nil
}

func (s *schoolRepositoryStub) ListClassAssignments(context.Context, string, string, string) (*domain.ClassAssignments, error) {
	return nil, nil
}
func (s *schoolRepositoryStub) AssignClassStudent(context.Context, string, string, string, string) error {
	return nil
}
func (s *schoolRepositoryStub) AssignClassTeacher(context.Context, string, string, string, string, string) error {
	return nil
}

func (s *schoolRepositoryStub) CreateSchoolSubject(_ context.Context, _, _ string, input domain.CreateSchoolSubjectRequest) (*domain.SchoolSubject, error) {
	return &domain.SchoolSubject{Code: input.Code, Name: input.Name}, nil
}

func (s *schoolRepositoryStub) UpdateBranding(_ context.Context, _, _ string, input domain.UpdateSchoolBrandingRequest) (*domain.School, error) {
	s.brandingInput = input
	return &domain.School{Name: input.Name, LogoURL: input.LogoURL, PrimaryColor: input.PrimaryColor}, nil
}
func (s *schoolRepositoryStub) ResolveBranding(context.Context, string, string, string) (*domain.SchoolBranding, error) {
	s.brandCalls++
	return s.brandValue, nil
}
func (s *schoolRepositoryStub) UserSchoolBranding(context.Context, string) (*domain.SchoolBranding, error) {
	return nil, nil
}

func (s *schoolRepositoryStub) ListDomains(context.Context, string, string) ([]domain.SchoolDomain, error) {
	return nil, nil
}
func (s *schoolRepositoryStub) AddDomain(context.Context, string, string, string) (*domain.SchoolDomain, error) {
	return &domain.SchoolDomain{ID: "domain-1"}, nil
}
func (s *schoolRepositoryStub) RemoveDomain(context.Context, string, string) error {
	return nil
}
func (s *schoolRepositoryStub) OnboardingStatus(context.Context, string, string) (*domain.SchoolOnboarding, error) {
	return &domain.SchoolOnboarding{Total: 6}, nil
}

func (s *schoolRepositoryStub) AddMember(context.Context, string, string, domain.AddSchoolMemberRequest) (*domain.SchoolMembership, error) {
	return nil, nil
}

func (s *schoolRepositoryStub) ListMembers(context.Context, string, string, bool) ([]domain.SchoolMembership, error) {
	return nil, nil
}
func (s *schoolRepositoryStub) SetMemberStatus(context.Context, string, string, string, string) error {
	return nil
}

func (s *schoolRepositoryStub) ListAuditLogs(context.Context, string, string, int) ([]domain.AuditLogEntry, error) {
	return nil, nil
}

func (s *schoolRepositoryStub) CanManage(context.Context, string, string) (bool, error) {
	return true, s.canManageErr
}

func (s *schoolRepositoryStub) ListSubscriptions(context.Context) ([]domain.SchoolSubscription, error) {
	return nil, nil
}
func (s *schoolRepositoryStub) ListRegistrations(context.Context) ([]domain.SchoolRegistrationEntry, error) {
	return nil, nil
}
func (s *schoolRepositoryStub) SetSubscription(context.Context, string, string, domain.SchoolSubscriptionInput) error {
	return nil
}
func (s *schoolRepositoryStub) SetSchoolStatus(context.Context, string, string, string) error {
	return nil
}
func (s *schoolRepositoryStub) SetSchoolBrandingLock(context.Context, string, string, bool) error {
	return nil
}
func (s *schoolRepositoryStub) SetQuestionBankMode(context.Context, string, string, bool) error {
	return nil
}
func (s *schoolRepositoryStub) HasActivePlan(context.Context, string) (bool, error) {
	return s.activePlan, nil
}
func (s *schoolRepositoryStub) ListSubscriptionEvents(context.Context, string) ([]domain.SchoolSubscriptionEvent, error) {
	return nil, nil
}
func (s *schoolRepositoryStub) ListInvoices(context.Context, string) ([]domain.SchoolInvoice, error) {
	return nil, nil
}
func (s *schoolRepositoryStub) IssueInvoice(context.Context, string, string, domain.IssueSchoolInvoiceInput) (*domain.SchoolInvoice, error) {
	return &domain.SchoolInvoice{}, nil
}
func (s *schoolRepositoryStub) ReconcileInvoice(_ context.Context, _, _ string, input domain.ReconcileSchoolInvoiceInput) (*domain.SchoolInvoice, error) {
	return &domain.SchoolInvoice{Status: input.Status, PaymentReference: input.PaymentReference, Note: input.Note}, nil
}
func (s *schoolRepositoryStub) GetInvoice(context.Context, string) (*domain.SchoolInvoice, error) {
	return &domain.SchoolInvoice{ID: "invoice-1", Status: domain.SchoolInvoiceIssued, InvoiceNumber: "INV-TEST"}, nil
}

func TestSchoolServiceCreateNormalizesInput(t *testing.T) {
	repository := &schoolRepositoryStub{}
	service := NewSchoolService(repository)

	_, err := service.Create(context.Background(), "operator-id", domain.CreateSchoolRequest{
		Name:  "  SD Contoh  ",
		NPSN:  " 12345678 ",
		Email: " ADMIN@EXAMPLE.COM ",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if repository.createInput.Name != "SD Contoh" ||
		repository.createInput.NPSN != "12345678" ||
		repository.createInput.Email != "admin@example.com" {
		t.Fatalf("input was not normalized: %+v", repository.createInput)
	}
}

func TestSchoolServiceUpdateBrandingNormalizesAndValidatesInput(t *testing.T) {
	repository := &schoolRepositoryStub{}
	service := NewSchoolService(repository)
	_, err := service.UpdateBranding(context.Background(), "operator-id", "school-id", domain.UpdateSchoolBrandingRequest{
		Name:         "  SMA Contoh  ",
		LogoURL:      " /api/v1/media/01234567-89ab-cdef-0123-456789abcdef ",
		PrimaryColor: " #00A894 ",
	})
	if err != nil {
		t.Fatalf("UpdateBranding() error = %v", err)
	}
	if repository.brandingInput.Name != "SMA Contoh" ||
		repository.brandingInput.LogoURL != "/api/v1/media/01234567-89ab-cdef-0123-456789abcdef" ||
		repository.brandingInput.PrimaryColor != "#00a894" {
		t.Fatalf("branding input was not normalized: %+v", repository.brandingInput)
	}

	for _, invalid := range []domain.UpdateSchoolBrandingRequest{
		{Name: "SMA Contoh", LogoURL: "javascript:alert(1)", PrimaryColor: "#00a894"},
		{Name: "SMA Contoh", PrimaryColor: "blue"},
		{Name: " ", PrimaryColor: "#00a894"},
	} {
		if _, err := service.UpdateBranding(context.Background(), "operator-id", "school-id", invalid); err != domain.ErrInvalidSchoolRequest {
			t.Errorf("UpdateBranding(%+v) error = %v, want %v", invalid, err, domain.ErrInvalidSchoolRequest)
		}
	}
}

func TestSchoolServiceRegisterSchoolValidatesAndNormalizes(t *testing.T) {
	repository := &schoolRepositoryStub{}
	service := NewSchoolService(repository)

	result, err := service.RegisterSchool(context.Background(), domain.SchoolRegistrationRequest{
		SchoolName:  "  SMAN 1 Contoh  ",
		NPSN:        " 20100001 ",
		Email:       " PJK@Contoh.Test ",
		Password:    "KataSandiKuat123",
		SchoolLevel: "sma",
		ContactName: "  Budi  ",
	})
	if err != nil {
		t.Fatalf("RegisterSchool() error = %v", err)
	}
	if result.Status != "pending" {
		t.Fatalf("registration status = %q, want pending", result.Status)
	}
	record := repository.registerRecord
	if record.SchoolName != "SMAN 1 Contoh" || record.NPSN != "20100001" ||
		record.Email != "pjk@contoh.test" || record.ContactName != "Budi" ||
		record.SchoolLevel != "SMA" {
		t.Fatalf("record not normalized: %+v", record)
	}
	if record.PasswordHash == "" || record.PasswordHash == "KataSandiKuat123" {
		t.Fatalf("password hash missing or plaintext: %q", record.PasswordHash)
	}
	if record.SchoolEmail != "pjk@contoh.test" {
		t.Fatalf("school email fallback = %q, want contact email", record.SchoolEmail)
	}

	if _, err := service.RegisterSchool(context.Background(), domain.SchoolRegistrationRequest{
		SchoolName: "X", Email: "a@b.test", Password: "KataSandiKuat123",
		SchoolLevel: "SMA", ContactName: "Y", NPSN: "12ab",
	}); !errors.Is(err, domain.ErrInvalidSchoolRequest) {
		t.Fatalf("invalid NPSN error = %v, want ErrInvalidSchoolRequest", err)
	}
	if _, err := service.RegisterSchool(context.Background(), domain.SchoolRegistrationRequest{
		SchoolName: "X", Email: "b@b.test", Password: "pendek",
		SchoolLevel: "SMA", ContactName: "Y",
	}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("weak password error = %v, want ErrInvalidInput", err)
	}
}

func TestSchoolServiceCreateAcademicYearNormalizesAndValidatesDates(t *testing.T) {
	repository := &schoolRepositoryStub{}
	service := NewSchoolService(repository)
	_, err := service.CreateAcademicYear(context.Background(), "operator-id", "school-id", domain.CreateAcademicYearRequest{
		Name:     " 2026/2027 ",
		StartsOn: " 2026-07-01 ",
		EndsOn:   " 2027-06-30 ",
	})
	if err != nil {
		t.Fatalf("CreateAcademicYear() error = %v", err)
	}
	if repository.yearInput.Name != "2026/2027" || repository.yearInput.StartsOn != "2026-07-01" || repository.yearInput.EndsOn != "2027-06-30" {
		t.Fatalf("academic year input was not normalized: %+v", repository.yearInput)
	}

	for _, invalid := range []domain.CreateAcademicYearRequest{
		{Name: " ", StartsOn: "2026-07-01", EndsOn: "2027-06-30"},
		{Name: "2026/2027", StartsOn: "2026-07-01", EndsOn: "2026-07-01"},
		{Name: "2026/2027", StartsOn: "01-07-2026", EndsOn: "2027-06-30"},
	} {
		if _, err := service.CreateAcademicYear(context.Background(), "operator-id", "school-id", invalid); err != domain.ErrInvalidAcademicYear {
			t.Errorf("CreateAcademicYear(%+v) error = %v, want %v", invalid, err, domain.ErrInvalidAcademicYear)
		}
	}
}

func TestSchoolServiceCreateSchoolClassNormalizesAndValidatesInput(t *testing.T) {
	repository := &schoolRepositoryStub{}
	service := NewSchoolService(repository)
	item, err := service.CreateSchoolClass(context.Background(), "operator-id", "school-id", domain.CreateSchoolClassRequest{
		AcademicYearID: " year-id ",
		Name:           " X-A ",
		GradeLevel:     " sma ",
	})
	if err != nil {
		t.Fatalf("CreateSchoolClass() error = %v", err)
	}
	if item.Name != "X-A" || item.GradeLevel != "SMA" {
		t.Fatalf("created school class = %+v, want normalized values", item)
	}

	for _, invalid := range []domain.CreateSchoolClassRequest{
		{AcademicYearID: "year-id", Name: " ", GradeLevel: "SMA"},
		{AcademicYearID: "", Name: "X-A", GradeLevel: "SMA"},
		{AcademicYearID: "year-id", Name: "X-A", GradeLevel: ""},
		{AcademicYearID: "year-id", Name: strings.Repeat("x", 81), GradeLevel: "SMA"},
		{AcademicYearID: "year-id", Name: "X-A", GradeLevel: strings.Repeat("x", 17)},
	} {
		if _, err := service.CreateSchoolClass(context.Background(), "operator-id", "school-id", invalid); err != domain.ErrInvalidSchoolClass {
			t.Errorf("CreateSchoolClass(%+v) error = %v, want %v", invalid, err, domain.ErrInvalidSchoolClass)
		}
	}
}

func TestSchoolServiceCreateSchoolSubjectNormalizesAndValidatesInput(t *testing.T) {
	repository := &schoolRepositoryStub{}
	service := NewSchoolService(repository)
	item, err := service.CreateSchoolSubject(context.Background(), "operator-id", " school-id ", domain.CreateSchoolSubjectRequest{
		Code: "  mat-1 ",
		Name: "  Matematika ",
	})
	if err != nil {
		t.Fatalf("CreateSchoolSubject() error = %v", err)
	}
	if item.Code != "MAT-1" || item.Name != "Matematika" {
		t.Fatalf("created school subject = %+v, want normalized values", item)
	}

	for _, invalid := range []domain.CreateSchoolSubjectRequest{
		{Code: "", Name: "Matematika"},
		{Code: "MAT 1", Name: "Matematika"},
		{Code: strings.Repeat("M", 33), Name: "Matematika"},
		{Code: "MAT", Name: " "},
		{Code: "MAT", Name: strings.Repeat("a", 121)},
	} {
		if _, err := service.CreateSchoolSubject(context.Background(), "operator-id", "school-id", invalid); err != domain.ErrInvalidSchoolSubject {
			t.Errorf("CreateSchoolSubject(%+v) error = %v, want %v", invalid, err, domain.ErrInvalidSchoolSubject)
		}
	}
}

func TestClassAssignmentRejectsInvalidIDs(t *testing.T) {
	s := NewSchoolService(&schoolRepositoryStub{})
	const id = "75000000-0000-0000-0000-000000000001"
	if err := s.AssignClassStudent(context.Background(), id, id, id, "bad"); !errors.Is(err, domain.ErrInvalidAssignment) {
		t.Fatalf("invalid student ID: %v", err)
	}
	if err := s.AssignClassTeacher(context.Background(), id, id, id, id, "bad"); !errors.Is(err, domain.ErrInvalidAssignment) {
		t.Fatalf("invalid subject ID: %v", err)
	}
	if _, err := s.ListClassAssignments(context.Background(), id, id, "bad"); !errors.Is(err, domain.ErrInvalidAssignment) {
		t.Fatalf("invalid class ID: %v", err)
	}
}

func TestSchoolServiceRejectsInvalidMemberRole(t *testing.T) {
	service := NewSchoolService(&schoolRepositoryStub{})

	_, err := service.AddMember(context.Background(), "operator-id", "school-id", domain.AddSchoolMemberRequest{
		UserID: "user-id",
		Role:   domain.SchoolRoleOperator,
	})
	if err != domain.ErrInvalidSchoolRequest {
		t.Fatalf("AddMember() error = %v, want %v", err, domain.ErrInvalidSchoolRequest)
	}
}

func TestSchoolServiceCanManageReturnsRepositoryError(t *testing.T) {
	wantErr := errors.New("database unavailable")
	service := NewSchoolService(&schoolRepositoryStub{canManageErr: wantErr})

	_, err := service.CanManage(context.Background(), "operator-id", "school-id")
	if !errors.Is(err, wantErr) {
		t.Fatalf("CanManage() error = %v, want %v", err, wantErr)
	}
}

func TestSchoolMemberStatusRejectsInvalidInput(t *testing.T) {
	s := NewSchoolService(&schoolRepositoryStub{})
	const id = "75000000-0000-0000-0000-000000000001"
	for _, input := range []struct{ schoolID, memberID, status string }{
		{"invalid", id, "active"},
		{id, "invalid", "suspended"},
		{id, id, "archived"},
	} {
		if err := s.SetMemberStatus(context.Background(), id, input.schoolID, input.memberID, input.status); !errors.Is(err, domain.ErrInvalidSchoolRequest) {
			t.Fatalf("invalid input %+v: %v", input, err)
		}
	}
}

func TestSchoolSubscriptionRequiresExplicitValidLimits(t *testing.T) {
	s := NewSchoolService(&schoolRepositoryStub{})
	const id = "75000000-0000-0000-0000-000000000001"
	zero, negative := 0, -1
	valid := domain.SchoolSubscriptionInput{PlanName: "Paket", StudentLimit: &zero, TeacherLimit: &zero, ExpiresAt: time.Now()}
	for _, invalid := range []domain.SchoolSubscriptionInput{
		{PlanName: "Paket", TeacherLimit: &zero, ExpiresAt: time.Now()},
		{PlanName: "Paket", StudentLimit: &negative, TeacherLimit: &zero, ExpiresAt: time.Now()},
		{PlanName: " ", StudentLimit: &zero, TeacherLimit: &zero, ExpiresAt: time.Now()},
		{PlanName: "Paket", StudentLimit: &zero, TeacherLimit: &zero},
	} {
		if err := s.SetSubscription(context.Background(), id, id, invalid); !errors.Is(err, domain.ErrInvalidSchoolSubscription) {
			t.Fatalf("invalid input %+v: %v", invalid, err)
		}
		if err := s.SetSubscription(context.Background(), id, id, valid); err != nil {
			t.Fatalf("zero limits are valid: %v", err)
		}
	}
}

func TestSchoolInvoiceValidatesIssueAndReconciliation(t *testing.T) {
	s := NewSchoolService(&schoolRepositoryStub{})
	const id = "75000000-0000-0000-0000-000000000001"
	amount := int64(150000)
	if _, err := s.IssueInvoice(context.Background(), id, id, domain.IssueSchoolInvoiceInput{AmountIDR: &amount, Note: "  Uji  "}); err != nil {
		t.Fatal(err)
	}
	negative := int64(-1)
	if _, err := s.IssueInvoice(context.Background(), "invalid", id, domain.IssueSchoolInvoiceInput{AmountIDR: &amount}); !errors.Is(err, domain.ErrInvalidSchoolInvoice) {
		t.Fatalf("invalid school: %v", err)
	}
	if _, err := s.IssueInvoice(context.Background(), id, id, domain.IssueSchoolInvoiceInput{AmountIDR: &negative}); !errors.Is(err, domain.ErrInvalidSchoolInvoice) {
		t.Fatalf("negative amount: %v", err)
	}
	paid, err := s.ReconcileInvoice(context.Background(), id, id, domain.ReconcileSchoolInvoiceInput{Status: "paid", PaymentReference: " TRF-1 "})
	if err != nil || paid.PaymentReference != "TRF-1" {
		t.Fatalf("paid invoice: %+v, %v", paid, err)
	}
	if _, err := s.ReconcileInvoice(context.Background(), id, id, domain.ReconcileSchoolInvoiceInput{Status: "paid"}); !errors.Is(err, domain.ErrInvalidSchoolInvoice) {
		t.Fatalf("paid without reference: %v", err)
	}
	if _, err := s.ReconcileInvoice(context.Background(), id, id, domain.ReconcileSchoolInvoiceInput{Status: "void"}); !errors.Is(err, domain.ErrInvalidSchoolInvoice) {
		t.Fatalf("void without note: %v", err)
	}
}

func TestSchoolBrandingAndDomainValidation(t *testing.T) {
	s := NewSchoolService(&schoolRepositoryStub{activePlan: true})
	const id = "75000000-0000-0000-0000-000000000001"
	for _, invalid := range []string{"a", strings.Repeat("x", 64), "-lead", "trail-", "spa ce"} {
		if _, err := s.UpdateBranding(context.Background(), id, id, domain.UpdateSchoolBrandingRequest{
			Name: "SMA", Slug: invalid, PrimaryColor: "#00a894",
		}); !errors.Is(err, domain.ErrInvalidSchoolRequest) {
			t.Fatalf("slug %q accepted: %v", invalid, err)
		}
	}
	if _, err := s.UpdateBranding(context.Background(), id, id, domain.UpdateSchoolBrandingRequest{
		Name: "SMA", Slug: "SMA-Contoh-1", PrimaryColor: "#00a894",
	}); err != nil {
		t.Fatalf("valid slug rejected: %v", err)
	}
	if _, err := s.AddDomain(context.Background(), id, id, "https://School.Example.COM:8443/path"); err != nil {
		t.Fatalf("host should be normalized before validation: %v", err)
	}
	if _, err := s.AddDomain(context.Background(), id, id, " school.example.com "); err != nil {
		t.Fatalf("valid domain rejected: %v", err)
	}
	for _, invalid := range []string{"nodots", "-bad.com", "a..b", "toolong" + strings.Repeat("a", 70) + ".com"} {
		if _, err := s.AddDomain(context.Background(), id, id, invalid); !errors.Is(err, domain.ErrInvalidSchoolDomain) {
			t.Fatalf("domain %q accepted: %v", invalid, err)
		}
	}
	if _, err := s.Branding(context.Background(), "SMA-CONTOH.platform.test", "", ""); err != nil {
		t.Fatalf("branding lookup failed: %v", err)
	}
	if _, err := s.Branding(context.Background(), "", "", "not-a-uuid"); err != nil {
		t.Fatalf("invalid school id should be ignored: %v", err)
	}
}

func TestSchoolBrandingCacheInvalidation(t *testing.T) {
	repo := &schoolRepositoryStub{activePlan: true, brandValue: &domain.SchoolBranding{ID: "75000000-0000-0000-0000-000000000001", Name: "Awal"}}
	s := NewSchoolService(repo)
	const id = "75000000-0000-0000-0000-000000000001"
	first, err := s.Branding(context.Background(), "", "sd-cached", "")
	if err != nil || first == nil || first.Name != "Awal" {
		t.Fatalf("first branding: %+v, %v", first, err)
	}
	second, err := s.Branding(context.Background(), "", "sd-cached", "")
	if err != nil || second == nil {
		t.Fatalf("cached branding: %+v, %v", second, err)
	}
	if repo.brandCalls != 1 {
		t.Fatalf("expected repository call to be cached, got %d", repo.brandCalls)
	}
	repo.brandValue = &domain.SchoolBranding{ID: id, Name: "Ganti"}
	if _, err := s.UpdateBranding(context.Background(), id, id, domain.UpdateSchoolBrandingRequest{Name: "Ganti", PrimaryColor: "#00a894"}); err != nil {
		t.Fatal(err)
	}
	third, err := s.Branding(context.Background(), "", "sd-cached", "")
	if err != nil || third == nil || third.Name != "Ganti" {
		t.Fatalf("cache not invalidated after branding change: %+v, %v", third, err)
	}
	if _, err := s.AddDomain(context.Background(), id, id, "baru.sekolah.sch.id"); err != nil {
		t.Fatal(err)
	}
	repo.brandValue = &domain.SchoolBranding{ID: id, Name: "Setelah domain"}
	if _, err := s.Branding(context.Background(), "", "sd-cached", ""); err != nil {
		t.Fatal(err)
	}
	if repo.brandCalls != 3 {
		t.Fatalf("expected domain add to invalidate cache, got %d calls", repo.brandCalls)
	}
}

func TestSchoolStatusValidation(t *testing.T) {
	s := NewSchoolService(&schoolRepositoryStub{})
	const id = "75000000-0000-0000-0000-000000000001"
	for _, status := range []string{"active", "suspended", "archived"} {
		if err := s.SetSchoolStatus(context.Background(), id, id, strings.ToUpper(status)); err != nil {
			t.Fatalf("status %q rejected: %v", status, err)
		}
	}
	if err := s.SetSchoolStatus(context.Background(), id, "invalid", "suspended"); !errors.Is(err, domain.ErrInvalidSchoolStatus) {
		t.Fatalf("invalid school id: %v", err)
	}
	if err := s.SetSchoolStatus(context.Background(), id, id, "deleted"); !errors.Is(err, domain.ErrInvalidSchoolStatus) {
		t.Fatalf("unknown status accepted: %v", err)
	}
}

func TestSchoolDomainRequiresActivePlan(t *testing.T) {
	const id = "75000000-0000-0000-0000-000000000001"
	noPlan := NewSchoolService(&schoolRepositoryStub{})
	if _, err := noPlan.AddDomain(context.Background(), id, id, "smp-sekolah.sch.id"); !errors.Is(err, domain.ErrSchoolDomainPlanRequired) {
		t.Fatalf("domain without plan: %v", err)
	}
	withPlan := NewSchoolService(&schoolRepositoryStub{activePlan: true})
	if _, err := withPlan.AddDomain(context.Background(), id, id, "smp-sekolah.sch.id"); err != nil {
		t.Fatalf("domain with plan rejected: %v", err)
	}
}
