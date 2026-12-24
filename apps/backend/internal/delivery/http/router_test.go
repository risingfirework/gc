package http

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tka/apps/backend/internal/domain"
)

type authStub struct {
	register func(context.Context, domain.RegisterRequest) (*domain.RegisterResponse, error)
	login    func(context.Context, domain.LoginRequest) (*domain.LoginResponse, error)
	logout   func(context.Context, domain.AuthClaims) error
	current  func(context.Context, domain.AuthClaims) (*domain.UserResponse, error)
	update   func(context.Context, domain.AuthClaims, domain.UpdateProfileRequest) (*domain.UserResponse, error)
	validate func(context.Context, string) (*domain.AuthClaims, error)
	forgot   func(context.Context, domain.ForgotPasswordRequest) (*domain.ForgotPasswordResponse, error)
	reset    func(context.Context, domain.ResetPasswordRequest) error
	refresh  func(context.Context, string) (*domain.LoginResponse, error)
}

type cbtStub struct {
	start       func(context.Context, string, string, string, string) (*domain.ExamStartResponse, error)
	checkSchool func([]string)
}

type reportCardRouterStub struct{}
type reportGradeRouterStub struct{}
type reportApprovalRouterStub struct{}
type reportCommonRouterStub struct{}
type reportDocumentRouterStub struct{ domain.DocumentService }

type schoolRouterStub struct{}
type subscriptionAdminStub struct{ domain.AdminService }

type deniedSchoolRouterStub struct{ schoolRouterStub }
type assignmentDeniedStub struct{ schoolRouterStub }
type memberStatusRouterStub struct {
	schoolRouterStub
	err error
}

func (s memberStatusRouterStub) SetMemberStatus(context.Context, string, string, string, string) error {
	return s.err
}

func (assignmentDeniedStub) AssignClassStudent(context.Context, string, string, string, string) error {
	return domain.ErrSchoolAccessDenied
}
func (assignmentDeniedStub) AssignClassTeacher(context.Context, string, string, string, string, string) error {
	return domain.ErrAssignmentExists
}

func (deniedSchoolRouterStub) GetMembership(context.Context, string, string) (*domain.SchoolMembership, error) {
	return nil, domain.ErrSchoolAccessDenied
}

func (schoolRouterStub) Create(context.Context, string, domain.CreateSchoolRequest) (*domain.School, error) {
	return nil, nil
}
func (schoolRouterStub) RegisterSchool(context.Context, domain.SchoolRegistrationRequest) (*domain.SchoolRegistrationResult, error) {
	return nil, nil
}
func (schoolRouterStub) List(context.Context, string) ([]domain.School, error) {
	return nil, nil
}
func (s schoolRouterStub) GetMembership(_ context.Context, userID, schoolID string) (*domain.SchoolMembership, error) {
	return &domain.SchoolMembership{
		ID:       "membership-1",
		SchoolID: schoolID,
		UserID:   userID,
		Role:     domain.SchoolRoleTeacher,
		Status:   "active",
	}, nil
}
func (schoolRouterStub) ListAcademicYears(context.Context, string, string) ([]domain.AcademicYear, error) {
	return nil, nil
}
func (schoolRouterStub) CreateAcademicYear(_ context.Context, _, schoolID string, input domain.CreateAcademicYearRequest) (*domain.AcademicYear, error) {
	return &domain.AcademicYear{SchoolID: schoolID, Name: input.Name}, nil
}
func (schoolRouterStub) SetCurrentAcademicYear(context.Context, string, string, string) error {
	return nil
}
func (schoolRouterStub) ListSchoolClasses(context.Context, string, string, string) ([]domain.SchoolClass, error) {
	return nil, nil
}
func (schoolRouterStub) CreateSchoolClass(_ context.Context, _, schoolID string, input domain.CreateSchoolClassRequest) (*domain.SchoolClass, error) {
	return &domain.SchoolClass{SchoolID: schoolID, Name: input.Name, GradeLevel: input.GradeLevel}, nil
}
func (schoolRouterStub) ListSchoolSubjects(context.Context, string, string) ([]domain.SchoolSubject, error) {
	return nil, nil
}
func (schoolRouterStub) ListClassAssignments(context.Context, string, string, string) (*domain.ClassAssignments, error) {
	return &domain.ClassAssignments{Students: []domain.ClassStudent{}, Teachers: []domain.ClassTeacher{}}, nil
}
func (schoolRouterStub) AssignClassStudent(context.Context, string, string, string, string) error {
	return nil
}
func (schoolRouterStub) AssignClassTeacher(context.Context, string, string, string, string, string) error {
	return nil
}
func (schoolRouterStub) CreateSchoolSubject(_ context.Context, _, schoolID string, input domain.CreateSchoolSubjectRequest) (*domain.SchoolSubject, error) {
	return &domain.SchoolSubject{SchoolID: schoolID, Code: input.Code, Name: input.Name, IsActive: true}, nil
}
func (schoolRouterStub) UpdateBranding(_ context.Context, _, schoolID string, input domain.UpdateSchoolBrandingRequest) (*domain.School, error) {
	return &domain.School{
		ID:           schoolID,
		Name:         input.Name,
		Slug:         input.Slug,
		LogoURL:      input.LogoURL,
		PrimaryColor: input.PrimaryColor,
	}, nil
}
func (schoolRouterStub) Branding(context.Context, string, string, string) (*domain.SchoolBranding, error) {
	return &domain.SchoolBranding{ID: "school-1", Name: "SMA Contoh", Slug: "sma-contoh", MatchedBy: "slug"}, nil
}
func (schoolRouterStub) UserSchoolBranding(context.Context, string) (*domain.SchoolBranding, error) {
	return &domain.SchoolBranding{ID: "school-1", Name: "SMA Contoh"}, nil
}
func (schoolRouterStub) ListDomains(context.Context, string, string) ([]domain.SchoolDomain, error) {
	return []domain.SchoolDomain{}, nil
}
func (schoolRouterStub) AddDomain(_ context.Context, _, schoolID, hostname string) (*domain.SchoolDomain, error) {
	return &domain.SchoolDomain{ID: "domain-1", SchoolID: schoolID, Domain: hostname}, nil
}
func (schoolRouterStub) RemoveDomain(context.Context, string, string) error {
	return nil
}
func (schoolRouterStub) OnboardingStatus(context.Context, string, string) (*domain.SchoolOnboarding, error) {
	return &domain.SchoolOnboarding{Total: 6}, nil
}
func (schoolRouterStub) AddMember(context.Context, string, string, domain.AddSchoolMemberRequest) (*domain.SchoolMembership, error) {
	return nil, nil
}
func (schoolRouterStub) ListMembers(context.Context, string, string, bool) ([]domain.SchoolMembership, error) {
	return nil, nil
}
func (schoolRouterStub) SetMemberStatus(context.Context, string, string, string, string) error {
	return nil
}
func (schoolRouterStub) ListAuditLogs(context.Context, string, string, int) ([]domain.AuditLogEntry, error) {
	return nil, nil
}
func (schoolRouterStub) CanManage(context.Context, string, string) (bool, error) {
	return false, nil
}

func (schoolRouterStub) ListSubscriptions(context.Context) ([]domain.SchoolSubscription, error) {
	return nil, nil
}
func (schoolRouterStub) ListRegistrations(context.Context) ([]domain.SchoolRegistrationEntry, error) {
	return nil, nil
}
func (schoolRouterStub) SetSubscription(context.Context, string, string, domain.SchoolSubscriptionInput) error {
	return nil
}
func (schoolRouterStub) SetSchoolStatus(context.Context, string, string, string) error {
	return nil
}
func (schoolRouterStub) SetSchoolBrandingLock(context.Context, string, string, bool) error {
	return nil
}
func (schoolRouterStub) SetQuestionBankMode(context.Context, string, string, bool) error {
	return nil
}
func (schoolRouterStub) ListSubscriptionEvents(context.Context, string) ([]domain.SchoolSubscriptionEvent, error) {
	return []domain.SchoolSubscriptionEvent{}, nil
}
func (schoolRouterStub) ListInvoices(context.Context, string) ([]domain.SchoolInvoice, error) {
	return []domain.SchoolInvoice{}, nil
}
func (schoolRouterStub) IssueInvoice(context.Context, string, string, domain.IssueSchoolInvoiceInput) (*domain.SchoolInvoice, error) {
	return &domain.SchoolInvoice{ID: "invoice-1", Status: domain.SchoolInvoiceIssued}, nil
}
func (schoolRouterStub) ReconcileInvoice(context.Context, string, string, domain.ReconcileSchoolInvoiceInput) (*domain.SchoolInvoice, error) {
	return &domain.SchoolInvoice{ID: "invoice-1", Status: domain.SchoolInvoicePaid}, nil
}
func (schoolRouterStub) GetInvoice(context.Context, string) (*domain.SchoolInvoice, error) {
	return &domain.SchoolInvoice{ID: "invoice-1", Status: domain.SchoolInvoiceIssued}, nil
}
func (schoolRouterStub) InvoicePDF(context.Context, string) ([]byte, string, error) {
	return []byte("%PDF-1.4"), "INV-TEST", nil
}

func (reportCardRouterStub) ListCards(context.Context, string, string, string) ([]domain.ReportCardSummary, error) {
	return nil, nil
}

func (reportCardRouterStub) GenerateCards(context.Context, string, string, domain.GenerateReportCardsRequest) (*domain.GenerateReportCardsResult, error) {
	return &domain.GenerateReportCardsResult{}, nil
}

func (reportCardRouterStub) GradeSummary(context.Context, string, string, string) ([]domain.ReportGradeSummary, error) {
	return []domain.ReportGradeSummary{}, nil
}

func (reportCardRouterStub) CBTSummary(context.Context, string, string) ([]domain.SchoolCBTSummary, error) {
	return []domain.SchoolCBTSummary{}, nil
}

func (reportCardRouterStub) GetCard(_ context.Context, _, _, cardID string) (*domain.ReportCardSummary, error) {
	return &domain.ReportCardSummary{ID: cardID}, nil
}

func (reportGradeRouterStub) List(context.Context, string, string, string) ([]domain.ReportCardGrade, error) {
	return []domain.ReportCardGrade{}, nil
}
func (reportGradeRouterStub) Upsert(context.Context, string, string, string, domain.UpsertReportCardGradeRequest) (*domain.ReportCardGrade, error) {
	return &domain.ReportCardGrade{}, nil
}
func (reportApprovalRouterStub) List(context.Context, string, string, string) ([]domain.ReportCardApproval, error) {
	return []domain.ReportCardApproval{}, nil
}
func (reportApprovalRouterStub) Approve(context.Context, string, string, string, domain.ApproveReportCardRequest) (*domain.ReportCardApproval, error) {
	return &domain.ReportCardApproval{}, nil
}
func (reportCommonRouterStub) GetAttendance(context.Context, string, string, string) (*domain.ReportAttendance, error) {
	return nil, nil
}
func (reportCommonRouterStub) ListExtracurriculars(context.Context, string, string, string) ([]domain.ReportExtracurricular, error) {
	return []domain.ReportExtracurricular{}, nil
}
func (reportCommonRouterStub) ListNotes(context.Context, string, string, string) ([]domain.ReportNote, error) {
	return []domain.ReportNote{}, nil
}
func (reportCommonRouterStub) UpsertAttendance(context.Context, string, string, string, domain.UpsertAttendanceRequest) (*domain.ReportAttendance, error) {
	return &domain.ReportAttendance{}, nil
}
func (reportCommonRouterStub) UpsertExtracurricular(context.Context, string, string, string, domain.UpsertExtracurricularRequest) (*domain.ReportExtracurricular, error) {
	return &domain.ReportExtracurricular{}, nil
}
func (reportCommonRouterStub) UpsertNote(context.Context, string, string, string, domain.UpsertReportNoteRequest) (*domain.ReportNote, error) {
	return &domain.ReportNote{}, nil
}
func (reportDocumentRouterStub) IssueReportCard(context.Context, string, string, string, domain.IssueReportDocumentRequest) (*domain.IssuedDocument, error) {
	return &domain.IssuedDocument{}, nil
}

func (s cbtStub) LookupCBT(context.Context, string, string) ([]domain.CBTLookupPackage, error) {
	return nil, nil
}
func (s cbtStub) StartExam(ctx context.Context, userID, examID, token, deviceID string, schoolContext ...string) (*domain.ExamStartResponse, error) {
	if s.checkSchool != nil {
		s.checkSchool(schoolContext)
	}
	return s.start(ctx, userID, examID, token, deviceID)
}
func (s cbtStub) ListPackageExams(context.Context, string, string) ([]domain.ExamSummary, error) {
	return nil, nil
}
func (s cbtStub) SyncAnswer(context.Context, string, domain.SyncAnswerRequest) (*domain.SyncAnswerResponse, error) {
	return nil, nil
}
func (s cbtStub) SubmitExam(context.Context, string, string) (*domain.SubmitExamResponse, error) {
	return nil, nil
}
func (s cbtStub) AutoSubmitTask(context.Context) error { return nil }

func (s cbtStub) ReportViolation(context.Context, string, string, string) (*domain.ReportViolationResponse, error) {
	return &domain.ReportViolationResponse{}, nil
}

func (s cbtStub) GetScreenLock(context.Context, string, string) (*domain.ReportViolationResponse, error) {
	return &domain.ReportViolationResponse{}, nil
}

func (s cbtStub) GetTimerStatus(context.Context, string, string) (*domain.ExamTimerStatus, error) {
	return &domain.ExamTimerStatus{}, nil
}

func TestRouterSchoolListSupportsSlashlessURL(t *testing.T) {
	auth := authStub{validate: func(context.Context, string) (*domain.AuthClaims, error) {
		return &domain.AuthClaims{UserID: "actor-id"}, nil
	}}
	router := NewRouter(auth, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "", RouterOptions{School: schoolRouterStub{}})
	for _, path := range []string{"/api/v1/schools", "/api/v1/schools/"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("Authorization", "Bearer test-token")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want %d", path, response.Code, http.StatusOK)
		}
	}
}

func TestRouterSchoolMemberStatus(t *testing.T) {
	auth := authStub{validate: func(context.Context, string) (*domain.AuthClaims, error) {
		return &domain.AuthClaims{UserID: "actor-id"}, nil
	}}
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{"success", nil, http.StatusOK},
		{"denied", domain.ErrSchoolAccessDenied, http.StatusForbidden},
		{"not found", domain.ErrSchoolMembershipNotFound, http.StatusNotFound},
		{"capacity", domain.ErrSchoolCapacityExceeded, http.StatusConflict},
		{"invalid", domain.ErrInvalidSchoolRequest, http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := NewRouter(auth, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "", RouterOptions{School: memberStatusRouterStub{err: tc.err}})
			req := httptest.NewRequest(http.MethodPatch, "/api/v1/schools/school-1/members/member-1/status", strings.NewReader(`{"status":"suspended"}`))
			req.Header.Set("Authorization", "Bearer test-token")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestRouterReportCardDetailRoute(t *testing.T) {
	auth := authStub{
		validate: func(context.Context, string) (*domain.AuthClaims, error) {
			return &domain.AuthClaims{UserID: "actor-id"}, nil
		},
	}
	router := NewRouter(
		auth,
		nil,
		nil,
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		"",
		RouterOptions{School: schoolRouterStub{}, EReportCard: reportCardRouterStub{}},
	)
	request := httptest.NewRequest(http.MethodGet,
		"/api/v1/schools/9b1f8320-5743-4ab1-9913-19e50ffeea46/report-cards/75000000-0000-0000-0000-000000000001",
		nil)
	request.Header.Set("Authorization", "Bearer test-token")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("report card detail status = %d, want %d; body=%s", response.Code, http.StatusOK, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"id":"75000000-0000-0000-0000-000000000001"`) {
		t.Fatalf("report card detail body = %s", response.Body.String())
	}
}

func TestRouterSchoolSubscriptionAdminRoles(t *testing.T) {
	auth := authStub{validate: func(_ context.Context, token string) (*domain.AuthClaims, error) {
		return &domain.AuthClaims{UserID: "actor-id", Role: token}, nil
	}}
	router := NewRouter(auth, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "", RouterOptions{
		Admin: subscriptionAdminStub{}, School: schoolRouterStub{},
	})
	for _, role := range []string{domain.RoleOwner, domain.RoleAdmin, domain.RoleFinance, domain.RoleTeacher, domain.RoleStudent} {
		for _, method := range []string{http.MethodGet, http.MethodPut} {
			path := "/api/v1/admin/school-subscriptions"
			if method == http.MethodPut {
				path += "/9b1f8320-5743-4ab1-9913-19e50ffeea46"
			}
			req := httptest.NewRequest(method, path, strings.NewReader(`{"plan_name":"Test","student_limit":1,"teacher_limit":1,"expires_at":"2030-01-01T00:00:00Z"}`))
			req.Header.Set("Authorization", "Bearer "+role)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			want := http.StatusForbidden
			if role == domain.RoleOwner || role == domain.RoleAdmin {
				want = http.StatusOK
			}
			if rec.Code != want {
				t.Fatalf("%s %s role %s: got %d want %d", method, path, role, rec.Code, want)
			}
		}
		for _, tc := range []struct {
			method, path, body string
			ok                 int
		}{
			{http.MethodGet, "/api/v1/admin/school-invoices", "", http.StatusOK},
			{http.MethodPatch, "/api/v1/admin/schools/9b1f8320-5743-4ab1-9913-19e50ffeea46/status", `{"status":"suspended"}`, http.StatusOK},
			{http.MethodPost, "/api/v1/admin/schools/9b1f8320-5743-4ab1-9913-19e50ffeea46/invoices", `{"amount_idr":1000}`, http.StatusCreated},
			{http.MethodPost, "/api/v1/admin/school-invoices/9b1f8320-5743-4ab1-9913-19e50ffeea46/reconcile", `{"status":"paid","payment_reference":"TRF-1"}`, http.StatusOK},
			{http.MethodGet, "/api/v1/admin/school-invoices/9b1f8320-5743-4ab1-9913-19e50ffeea46/invoice.pdf", "", http.StatusOK},
		} {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+role)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			want := http.StatusForbidden
			if role == domain.RoleOwner || role == domain.RoleAdmin {
				want = tc.ok
			}
			if rec.Code != want {
				t.Fatalf("%s %s role %s: got %d want %d body=%s", tc.method, tc.path, role, rec.Code, want, rec.Body.String())
			}
		}
	}
}

func TestRouterSchoolBrandingPublicAndDomainRoles(t *testing.T) {
	auth := authStub{validate: func(_ context.Context, token string) (*domain.AuthClaims, error) {
		return &domain.AuthClaims{UserID: "actor-id", Role: token}, nil
	}}
	router := NewRouter(auth, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "", RouterOptions{
		Admin: subscriptionAdminStub{}, School: schoolRouterStub{},
	})
	request := httptest.NewRequest(http.MethodGet, "/api/v1/school-branding?slug=sma-contoh", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"slug":"sma-contoh"`) {
		t.Fatalf("public branding: %d %s", response.Code, response.Body.String())
	}
	domainBase := "/api/v1/schools/9b1f8320-5743-4ab1-9913-19e50ffeea46/domains"
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, domainBase},
		{http.MethodPost, domainBase},
		{http.MethodDelete, domainBase + "/9b1f8320-5743-4ab1-9913-19e50ffeea47"},
	} {
		unauthenticated := httptest.NewRecorder()
		router.ServeHTTP(unauthenticated, httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"domain":"school.example.com"}`)))
		if unauthenticated.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s unauthenticated: got %d", tc.method, tc.path, unauthenticated.Code)
		}
		authorized := httptest.NewRecorder()
		request := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"domain":"school.example.com"}`))
		request.Header.Set("Authorization", "Bearer student")
		router.ServeHTTP(authorized, request)
		if authorized.Code != http.StatusOK && authorized.Code != http.StatusCreated && authorized.Code != http.StatusForbidden {
			t.Fatalf("%s %s authorized: got %d body=%s", tc.method, tc.path, authorized.Code, authorized.Body.String())
		}
	}
}

func TestRouterReportCardRoutesWithAllServices(t *testing.T) {
	auth := authStub{validate: func(context.Context, string) (*domain.AuthClaims, error) {
		return &domain.AuthClaims{UserID: "actor-id"}, nil
	}}
	router := NewRouter(auth, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "", RouterOptions{
		School: schoolRouterStub{}, EReportCard: reportCardRouterStub{}, EReportGrade: reportGradeRouterStub{},
		EReportApproval: reportApprovalRouterStub{}, EReportCommon: reportCommonRouterStub{}, Document: reportDocumentRouterStub{},
	})
	base := "/api/v1/schools/school/report-cards/card"
	for _, tc := range []struct {
		method, suffix string
		status         int
	}{
		{http.MethodGet, "", http.StatusOK},
		{http.MethodGet, "/grades", http.StatusOK}, {http.MethodGet, "/grades/", http.StatusOK},
		{http.MethodPost, "/grades", http.StatusOK}, {http.MethodPost, "/grades/", http.StatusOK},
		{http.MethodGet, "/approvals", http.StatusOK}, {http.MethodGet, "/approvals/", http.StatusOK},
		{http.MethodPost, "/approvals", http.StatusOK}, {http.MethodPost, "/approvals/", http.StatusOK},
		{http.MethodGet, "/attendance", http.StatusOK}, {http.MethodPut, "/attendance", http.StatusOK},
		{http.MethodGet, "/extracurriculars", http.StatusOK}, {http.MethodPut, "/extracurriculars", http.StatusOK},
		{http.MethodGet, "/notes", http.StatusOK}, {http.MethodPut, "/notes", http.StatusOK},
		{http.MethodPost, "/documents", http.StatusCreated}, {http.MethodPost, "/documents/", http.StatusCreated},
	} {
		t.Run(tc.method+tc.suffix, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, base+tc.suffix, strings.NewReader("{}"))
			request.Header.Set("Authorization", "Bearer test-token")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Fatalf("status = %d, want %d; body=%s", response.Code, tc.status, response.Body.String())
			}
		})
	}
}

func TestRouterSchoolBrandingRequiresMembership(t *testing.T) {
	auth := authStub{
		validate: func(context.Context, string) (*domain.AuthClaims, error) {
			return &domain.AuthClaims{UserID: "actor-id"}, nil
		},
	}
	router := NewRouter(
		auth,
		nil,
		nil,
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		"",
		RouterOptions{School: schoolRouterStub{}},
	)
	request := httptest.NewRequest(http.MethodPut,
		"/api/v1/schools/9b1f8320-5743-4ab1-9913-19e50ffeea46/branding",
		strings.NewReader(`{"name":"SMA Contoh","logo_url":"","primary_color":"#00a894"}`))
	request.Header.Set("Authorization", "Bearer test-token")
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("school branding status = %d, want %d; body=%s", response.Code, http.StatusOK, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"name":"SMA Contoh"`) {
		t.Fatalf("school branding body = %s", response.Body.String())
	}

	deniedRouter := NewRouter(
		auth,
		nil,
		nil,
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		"",
		RouterOptions{School: deniedSchoolRouterStub{}},
	)
	request = httptest.NewRequest(http.MethodPut,
		"/api/v1/schools/9b1f8320-5743-4ab1-9913-19e50ffeea46/branding",
		strings.NewReader(`{"name":"SMA Contoh","logo_url":"","primary_color":"#00a894"}`))
	request.Header.Set("Authorization", "Bearer test-token")
	request.Header.Set("Content-Type", "application/json")
	response = httptest.NewRecorder()

	deniedRouter.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("non-member school branding status = %d, want %d; body=%s", response.Code, http.StatusForbidden, response.Body.String())
	}
}

func TestRouterSchoolAcademicYearEndpoints(t *testing.T) {
	auth := authStub{
		validate: func(context.Context, string) (*domain.AuthClaims, error) {
			return &domain.AuthClaims{UserID: "actor-id"}, nil
		},
	}
	router := NewRouter(
		auth,
		nil,
		nil,
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		"",
		RouterOptions{School: schoolRouterStub{}},
	)
	const basePath = "/api/v1/schools/9b1f8320-5743-4ab1-9913-19e50ffeea46/academic-years"
	for _, test := range []struct {
		method string
		path   string
		body   string
		status int
	}{
		{method: http.MethodGet, path: basePath, status: http.StatusOK},
		{method: http.MethodPost, path: basePath, body: `{"name":"2026/2027","starts_on":"2026-07-01","ends_on":"2027-06-30"}`, status: http.StatusCreated},
		{method: http.MethodPut, path: basePath + "/75000000-0000-0000-0000-000000000001/current", status: http.StatusOK},
	} {
		request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		request.Header.Set("Authorization", "Bearer test-token")
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Errorf("%s %s status = %d, want %d; body=%s", test.method, test.path, response.Code, test.status, response.Body.String())
		}
	}
}

func TestRouterSchoolClassEndpoints(t *testing.T) {
	auth := authStub{
		validate: func(context.Context, string) (*domain.AuthClaims, error) {
			return &domain.AuthClaims{UserID: "actor-id"}, nil
		},
	}
	router := NewRouter(
		auth,
		nil,
		nil,
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		"",
		RouterOptions{School: schoolRouterStub{}},
	)
	const basePath = "/api/v1/schools/9b1f8320-5743-4ab1-9913-19e50ffeea46/classes"
	for _, test := range []struct {
		method string
		path   string
		body   string
		status int
	}{
		{method: http.MethodGet, path: basePath + "?academic_year_id=75000000-0000-0000-0000-000000000001", status: http.StatusOK},
		{method: http.MethodPost, path: basePath, body: `{"academic_year_id":"75000000-0000-0000-0000-000000000001","name":"X-A","grade_level":"SMA"}`, status: http.StatusCreated},
	} {
		request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		request.Header.Set("Authorization", "Bearer test-token")
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Errorf("%s %s status = %d, want %d; body=%s", test.method, test.path, response.Code, test.status, response.Body.String())
		}
	}
}

func TestRouterSchoolSubjectEndpoints(t *testing.T) {
	auth := authStub{
		validate: func(context.Context, string) (*domain.AuthClaims, error) {
			return &domain.AuthClaims{UserID: "actor-id"}, nil
		},
	}
	router := NewRouter(
		auth,
		nil,
		nil,
		nil,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		"",
		RouterOptions{School: schoolRouterStub{}},
	)
	const basePath = "/api/v1/schools/9b1f8320-5743-4ab1-9913-19e50ffeea46/subjects"
	for _, test := range []struct {
		method string
		path   string
		body   string
		status int
	}{
		{method: http.MethodGet, path: basePath, status: http.StatusOK},
		{method: http.MethodPost, path: basePath, body: `{"code":"MAT","name":"Matematika"}`, status: http.StatusCreated},
	} {
		request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
		request.Header.Set("Authorization", "Bearer test-token")
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Errorf("%s %s status = %d, want %d; body=%s", test.method, test.path, response.Code, test.status, response.Body.String())
		}
	}
}

func TestRouterClassAssignments(t *testing.T) {
	auth := authStub{validate: func(context.Context, string) (*domain.AuthClaims, error) {
		return &domain.AuthClaims{UserID: "actor-id"}, nil
	}}
	router := NewRouter(auth, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "", RouterOptions{School: assignmentDeniedStub{}})
	const base = "/api/v1/schools/9b1f8320-5743-4ab1-9913-19e50ffeea46/classes/75000000-0000-0000-0000-000000000001"
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{http.MethodGet, base + "/assignments", "", http.StatusOK},
		{http.MethodPost, base + "/students", `{"user_id":"75000000-0000-0000-0000-000000000002"}`, http.StatusForbidden},
		{http.MethodPost, base + "/teachers", `{"user_id":"75000000-0000-0000-0000-000000000002","subject_id":"75000000-0000-0000-0000-000000000003"}`, http.StatusConflict},
		{http.MethodPost, base + "/students", `{`, http.StatusBadRequest},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Authorization", "Bearer test-token")
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != tc.status {
			t.Errorf("%s %s = %d, want %d: %s", tc.method, tc.path, res.Code, tc.status, res.Body.String())
		}
	}
}

func (s cbtStub) PauseUserExam(context.Context, string) error       { return nil }
func (s cbtStub) ResumeUserExam(context.Context, string) error      { return nil }
func (s cbtStub) ResetUserExamDevice(context.Context, string) error { return nil }
func (s cbtStub) GetUserExamAnswers(context.Context, string, string) (map[string]string, error) {
	return nil, nil
}

func (s authStub) Register(ctx context.Context, input domain.RegisterRequest) (*domain.RegisterResponse, error) {
	return s.register(ctx, input)
}
func (s authStub) Login(ctx context.Context, input domain.LoginRequest) (*domain.LoginResponse, error) {
	return s.login(ctx, input)
}
func (s authStub) LoginWithGoogle(context.Context, domain.GoogleAuthRequest) (*domain.LoginResponse, error) {
	return nil, domain.ErrGoogleAuthUnavailable
}
func (s authStub) Logout(ctx context.Context, claims domain.AuthClaims) error {
	return s.logout(ctx, claims)
}
func (s authStub) CurrentUser(ctx context.Context, claims domain.AuthClaims) (*domain.UserResponse, error) {
	if s.current == nil {
		return &domain.UserResponse{ID: claims.UserID}, nil
	}
	return s.current(ctx, claims)
}
func (s authStub) UpdateProfile(ctx context.Context, claims domain.AuthClaims, input domain.UpdateProfileRequest) (*domain.UserResponse, error) {
	if s.update == nil {
		return &domain.UserResponse{ID: claims.UserID}, nil
	}
	return s.update(ctx, claims, input)
}
func (s authStub) ValidateAccessToken(ctx context.Context, token string) (*domain.AuthClaims, error) {
	return s.validate(ctx, token)
}
func (s authStub) ForgotPassword(ctx context.Context, input domain.ForgotPasswordRequest) (*domain.ForgotPasswordResponse, error) {
	if s.forgot == nil {
		return &domain.ForgotPasswordResponse{Message: "ok"}, nil
	}
	return s.forgot(ctx, input)
}
func (s authStub) ResetPassword(ctx context.Context, input domain.ResetPasswordRequest) error {
	if s.reset == nil {
		return nil
	}
	return s.reset(ctx, input)
}
func (s authStub) VerifyEmail(context.Context, string) error {
	return nil
}
func (s authStub) ResendVerification(context.Context, domain.AuthClaims) error {
	return nil
}
func (s authStub) Verify2FA(context.Context, string, string, string) (*domain.LoginResponse, error) {
	return nil, domain.ErrInvalid2FACode
}
func (s authStub) Setup2FA(context.Context, domain.AuthClaims) (*domain.TwoFactorSetupResponse, error) {
	return nil, domain.Err2FAUnsupportedRole
}
func (s authStub) Enable2FA(context.Context, domain.AuthClaims, string, string) error {
	return domain.Err2FAUnsupportedRole
}
func (s authStub) Disable2FA(context.Context, domain.AuthClaims, string, string) error {
	return domain.Err2FAUnsupportedRole
}
func (s authStub) Refresh(ctx context.Context, token string) (*domain.LoginResponse, error) {
	if s.refresh != nil {
		return s.refresh(ctx, token)
	}
	return nil, domain.ErrSessionInvalid
}

func TestAuthRoutes(t *testing.T) {
	loggedOut := false
	stub := authStub{
		register: func(_ context.Context, input domain.RegisterRequest) (*domain.RegisterResponse, error) {
			return &domain.RegisterResponse{User: domain.UserResponse{ID: "user-1", Email: input.Email, Role: domain.RoleStudent, SchoolLevel: input.SchoolLevel}}, nil
		},
		login: func(_ context.Context, _ domain.LoginRequest) (*domain.LoginResponse, error) {
			return nil, domain.ErrInvalidCredentials
		},
		logout: func(_ context.Context, _ domain.AuthClaims) error { loggedOut = true; return nil },
		validate: func(_ context.Context, token string) (*domain.AuthClaims, error) {
			if token != "valid-token" {
				return nil, domain.ErrSessionInvalid
			}
			return &domain.AuthClaims{UserID: "user-1", JTI: "jti-1"}, nil
		},
	}
	router := NewRouter(stub, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "http://localhost:3000")

	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"email":"student@example.com","password":"strong-password","school_level":"SMA"}`))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("register status = %d, body = %s", response.Code, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"student@example.com","password":"wrong-password"}`))
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("login status = %d", response.Code)
	}

	request = httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	request.Header.Set("Authorization", "Bearer valid-token")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || !loggedOut {
		t.Fatalf("logout status = %d, called = %v", response.Code, loggedOut)
	}
}

func TestForgotPasswordReturnsServiceUnavailableWhenEmailDisabled(t *testing.T) {
	stub := authStub{
		forgot: func(context.Context, domain.ForgotPasswordRequest) (*domain.ForgotPasswordResponse, error) {
			return nil, domain.ErrPasswordResetDisabled
		},
	}
	router := NewRouter(stub, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "https://app.example.test")
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/forgot-password", strings.NewReader(`{"email":"student@example.com"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("forgot password status = %d, body = %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "belum aktif") {
		t.Fatalf("forgot password body = %s", response.Body.String())
	}
}

func TestLoginUsesSecureHTTPOnlyRefreshCookie(t *testing.T) {
	stub := authStub{
		login: func(context.Context, domain.LoginRequest) (*domain.LoginResponse, error) {
			return &domain.LoginResponse{AccessToken: "access", RefreshToken: "refresh-secret", RefreshExpiresIn: 3600, User: domain.UserResponse{ID: "user-1"}}, nil
		},
	}
	router := NewRouter(stub, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "https://app.example.test")
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"student@example.com","password":"strong-password"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Forwarded-Proto", "https")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "refresh-secret") {
		t.Fatal("refresh token leaked in JSON response")
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected one refresh cookie, got %d", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != "tka_refresh" || cookie.Value != "refresh-secret" || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("insecure refresh cookie: %+v", cookie)
	}
}

func TestRefreshReadsAndRotatesCookie(t *testing.T) {
	seen := ""
	stub := authStub{refresh: func(_ context.Context, token string) (*domain.LoginResponse, error) {
		seen = token
		return &domain.LoginResponse{AccessToken: "next-access", RefreshToken: "next-refresh", RefreshExpiresIn: 7200, User: domain.UserResponse{ID: "user-1"}}, nil
	}}
	router := NewRouter(stub, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "https://app.example.test")
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", strings.NewReader(`{}`))
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(&http.Cookie{Name: "tka_refresh", Value: "old-refresh"})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK || seen != "old-refresh" {
		t.Fatalf("status=%d seen=%q body=%s", response.Code, seen, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "next-refresh") {
		t.Fatal("rotated refresh token leaked in JSON response")
	}
}

func TestReadinessReflectsDependencies(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := NewRouter(authStub{}, nil, nil, nil, logger, "", RouterOptions{Readiness: func(context.Context) error { return context.DeadlineExceeded }})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("unready status=%d", response.Code)
	}

	router = NewRouter(authStub{}, nil, nil, nil, logger, "", RouterOptions{Readiness: func(context.Context) error { return nil }})
	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("ready status=%d", response.Code)
	}
}

func TestLogoutRejectsReplacedSession(t *testing.T) {
	stub := authStub{
		register: func(context.Context, domain.RegisterRequest) (*domain.RegisterResponse, error) { return nil, nil },
		login:    func(context.Context, domain.LoginRequest) (*domain.LoginResponse, error) { return nil, nil },
		logout:   func(context.Context, domain.AuthClaims) error { t.Fatal("logout must not be called"); return nil },
		validate: func(context.Context, string) (*domain.AuthClaims, error) { return nil, domain.ErrSessionInvalid },
	}
	router := NewRouter(stub, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "http://localhost:3000")
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	request.Header.Set("Authorization", "Bearer replaced-token")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", response.Code)
	}
}

func TestCBTRouteRequiresJWTAndPassesAuthenticatedUser(t *testing.T) {
	const userID = "11111111-1111-4111-8111-111111111111"
	const examID = "22222222-2222-4222-8222-222222222222"
	auth := authStub{
		register: func(context.Context, domain.RegisterRequest) (*domain.RegisterResponse, error) { return nil, nil },
		login:    func(context.Context, domain.LoginRequest) (*domain.LoginResponse, error) { return nil, nil },
		logout:   func(context.Context, domain.AuthClaims) error { return nil },
		validate: func(_ context.Context, token string) (*domain.AuthClaims, error) {
			if token != "valid-token" {
				return nil, domain.ErrSessionInvalid
			}
			return &domain.AuthClaims{UserID: userID, JTI: "jti"}, nil
		},
	}
	cbt := cbtStub{start: func(_ context.Context, gotUserID, gotExamID, gotToken, _ string) (*domain.ExamStartResponse, error) {
		if gotUserID != userID || gotExamID != examID {
			t.Fatalf("user=%s exam=%s", gotUserID, gotExamID)
		}
		if gotToken != "ABC123" {
			t.Fatalf("token = %q, want header value ABC123", gotToken)
		}
		return &domain.ExamStartResponse{ExamID: examID, UserExamID: "attempt"}, nil
	}, checkSchool: func(schoolContext []string) {
		if len(schoolContext) != 1 || schoolContext[0] != "personal" {
			t.Fatalf("school context = %v", schoolContext)
		}
	}}
	router := NewRouter(auth, cbt, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "http://localhost:3000")

	request := httptest.NewRequest(http.MethodGet, "/api/v1/exams/"+examID+"/start", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d", response.Code)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/v1/exams/"+examID+"/start?school_id=personal", nil)
	request.Header.Set("Authorization", "Bearer valid-token")
	request.Header.Set("X-CBT-Token", "ABC123")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("authenticated status = %d, body=%s", response.Code, response.Body.String())
	}
}
