package handler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"tka/apps/backend/internal/domain"
)

type schoolImportServiceStub struct {
	canManageErr error
}

func (s *schoolImportServiceStub) Create(context.Context, string, domain.CreateSchoolRequest) (*domain.School, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) RegisterSchool(context.Context, domain.SchoolRegistrationRequest) (*domain.SchoolRegistrationResult, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) List(context.Context, string) ([]domain.School, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) GetMembership(context.Context, string, string) (*domain.SchoolMembership, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) ListAcademicYears(context.Context, string, string) ([]domain.AcademicYear, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) CreateAcademicYear(context.Context, string, string, domain.CreateAcademicYearRequest) (*domain.AcademicYear, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) SetCurrentAcademicYear(context.Context, string, string, string) error {
	return nil
}

func (s *schoolImportServiceStub) ListSchoolClasses(context.Context, string, string, string) ([]domain.SchoolClass, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) CreateSchoolClass(context.Context, string, string, domain.CreateSchoolClassRequest) (*domain.SchoolClass, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) ListSchoolSubjects(context.Context, string, string) ([]domain.SchoolSubject, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) ListClassAssignments(context.Context, string, string, string) (*domain.ClassAssignments, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) AssignClassStudent(context.Context, string, string, string, string) error {
	return nil
}
func (s *schoolImportServiceStub) AssignClassTeacher(context.Context, string, string, string, string, string) error {
	return nil
}

func (s *schoolImportServiceStub) CreateSchoolSubject(context.Context, string, string, domain.CreateSchoolSubjectRequest) (*domain.SchoolSubject, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) UpdateBranding(context.Context, string, string, domain.UpdateSchoolBrandingRequest) (*domain.School, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) Branding(context.Context, string, string, string) (*domain.SchoolBranding, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) UserSchoolBranding(context.Context, string) (*domain.SchoolBranding, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) ListSubscriptionEvents(context.Context, string) ([]domain.SchoolSubscriptionEvent, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) HasActivePlan(context.Context, string) (bool, error) {
	return false, nil
}
func (s *schoolImportServiceStub) ListDomains(context.Context, string, string) ([]domain.SchoolDomain, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) AddDomain(context.Context, string, string, string) (*domain.SchoolDomain, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) RemoveDomain(context.Context, string, string) error {
	return nil
}
func (s *schoolImportServiceStub) OnboardingStatus(context.Context, string, string) (*domain.SchoolOnboarding, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) AddMember(context.Context, string, string, domain.AddSchoolMemberRequest) (*domain.SchoolMembership, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) ListMembers(context.Context, string, string, bool) ([]domain.SchoolMembership, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) SetMemberStatus(context.Context, string, string, string, string) error {
	return nil
}

func (s *schoolImportServiceStub) ListAuditLogs(context.Context, string, string, int) ([]domain.AuditLogEntry, error) {
	return nil, nil
}

func (s *schoolImportServiceStub) CanManage(context.Context, string, string) (bool, error) {
	return false, s.canManageErr
}

func (s *schoolImportServiceStub) ListSubscriptions(context.Context) ([]domain.SchoolSubscription, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) ListRegistrations(context.Context) ([]domain.SchoolRegistrationEntry, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) SetSubscription(context.Context, string, string, domain.SchoolSubscriptionInput) error {
	return nil
}
func (s *schoolImportServiceStub) SetSchoolStatus(context.Context, string, string, string) error {
	return nil
}
func (s *schoolImportServiceStub) SetSchoolBrandingLock(context.Context, string, string, bool) error {
	return nil
}
func (s *schoolImportServiceStub) SetQuestionBankMode(context.Context, string, string, bool) error {
	return nil
}
func (s *schoolImportServiceStub) ListInvoices(context.Context, string) ([]domain.SchoolInvoice, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) IssueInvoice(context.Context, string, string, domain.IssueSchoolInvoiceInput) (*domain.SchoolInvoice, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) ReconcileInvoice(context.Context, string, string, domain.ReconcileSchoolInvoiceInput) (*domain.SchoolInvoice, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) GetInvoice(context.Context, string) (*domain.SchoolInvoice, error) {
	return nil, nil
}
func (s *schoolImportServiceStub) InvoicePDF(context.Context, string) ([]byte, string, error) {
	return nil, "", nil
}

func TestSchoolImportHandlerReturnsServerErrorWhenAuthorizationCheckFails(t *testing.T) {
	handler := NewSchoolImportHandler(
		&schoolImportServiceStub{canManageErr: errors.New("database unavailable")},
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/", nil)

	if handler.requireSchoolManager(response, request, "user-id", "school-id") {
		t.Fatal("requireSchoolManager() = true, want false when authorization query fails")
	}
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
}
