package service

import (
	"context"
	"fmt"
	"net"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"tka/apps/backend/internal/domain"
)

var (
	schoolLogoURLPattern      = regexp.MustCompile(`^/api/v1/media/[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	schoolPrimaryColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	schoolSubjectCodePattern  = regexp.MustCompile(`^[A-Z0-9_-]+$`)
	schoolSlugPattern         = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,61}[a-z0-9]$`)
	schoolDomainPattern       = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$`)
	schoolNPSNPattern         = regexp.MustCompile(`^[0-9]{6,10}$`)
)

// normalizeSchoolHostname membuang port dan scheme dari nilai Host.
func normalizeSchoolHostname(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if idx := strings.Index(value, "://"); idx >= 0 {
		value = value[idx+3:]
	}
	if idx := strings.IndexByte(value, '/'); idx >= 0 {
		value = value[:idx]
	}
	if host, port, err := net.SplitHostPort(value); err == nil && port != "" {
		value = host
	}
	return strings.TrimSuffix(value, ".")
}

type SchoolServiceImpl struct {
	repository domain.SchoolRepository
	platform   PlatformSettingsProvider
	brandCache schoolBrandingCache
}

// schoolBrandingCache menyimpan hasil resolusi branding untuk sementara
// (NFR-04) dan dibersihkan eksplisit saat branding/domain/status berubah.
type schoolBrandingCache struct {
	mu      sync.Mutex
	entries map[string]cachedBranding
	ttl     time.Duration
	now     func() time.Time
}

type cachedBranding struct {
	value   *domain.SchoolBranding
	expires time.Time
}

func (c *schoolBrandingCache) get(key string) (*domain.SchoolBranding, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	item, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if c.now().After(item.expires) {
		delete(c.entries, key)
		return nil, false
	}
	return item.value, true
}

func (c *schoolBrandingCache) set(key string, value *domain.SchoolBranding) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[string]cachedBranding)
	}
	c.entries[key] = cachedBranding{value: value, expires: c.now().Add(c.ttl)}
}

func (c *schoolBrandingCache) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = nil
}

// PlatformSettingsProvider memberi nama platform untuk dokumen invoice sekolah.
type PlatformSettingsProvider interface {
	GetSiteSettings(ctx context.Context) (*domain.SiteSettings, error)
}

func NewSchoolService(repository domain.SchoolRepository) *SchoolServiceImpl {
	return &SchoolServiceImpl{
		repository: repository,
		brandCache: schoolBrandingCache{ttl: 60 * time.Second, now: time.Now},
	}
}

func (s *SchoolServiceImpl) ConfigurePlatformSettings(provider PlatformSettingsProvider) {
	s.platform = provider
}

func (s *SchoolServiceImpl) Create(ctx context.Context, actorID string, input domain.CreateSchoolRequest) (*domain.School, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.NPSN = strings.TrimSpace(input.NPSN)
	input.Address = strings.TrimSpace(input.Address)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Email = strings.TrimSpace(strings.ToLower(input.Email))
	if input.Name == "" {
		return nil, domain.ErrInvalidSchoolRequest
	}
	return s.repository.Create(ctx, input, actorID)
}

func (s *SchoolServiceImpl) RegisterSchool(ctx context.Context, input domain.SchoolRegistrationRequest) (*domain.SchoolRegistrationResult, error) {
	schoolName := strings.TrimSpace(input.SchoolName)
	if schoolName == "" || len(schoolName) > 200 {
		return nil, domain.ErrInvalidSchoolRequest
	}
	npsn := strings.TrimSpace(input.NPSN)
	if npsn != "" && !schoolNPSNPattern.MatchString(npsn) {
		return nil, domain.ErrInvalidSchoolRequest
	}
	contactName := strings.TrimSpace(input.ContactName)
	if contactName == "" || len(contactName) > 120 {
		return nil, domain.ErrInvalidSchoolRequest
	}
	email, err := normalizeEmail(input.Email)
	if err != nil {
		return nil, domain.ErrInvalidSchoolRequest
	}
	if err := validatePasswordForEmail(input.Password, email); err != nil {
		return nil, err
	}
	level, err := normalizeSchoolLevel(input.SchoolLevel)
	if err != nil {
		return nil, domain.ErrInvalidSchoolRequest
	}
	schoolEmail := ""
	if raw := strings.TrimSpace(input.SchoolEmail); raw != "" {
		schoolEmail, err = normalizeEmail(raw)
		if err != nil {
			return nil, domain.ErrInvalidSchoolRequest
		}
	} else {
		schoolEmail = email
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	school, err := s.repository.RegisterSchool(ctx, domain.SchoolRegistrationRecord{
		SchoolName:   schoolName,
		NPSN:         npsn,
		Address:      strings.TrimSpace(input.Address),
		Phone:        strings.TrimSpace(input.Phone),
		SchoolEmail:  schoolEmail,
		ContactName:  contactName,
		Email:        email,
		PasswordHash: string(hash),
		SchoolLevel:  level,
	})
	if err != nil {
		return nil, err
	}
	return &domain.SchoolRegistrationResult{SchoolID: school.ID, Status: school.Status}, nil
}

func (s *SchoolServiceImpl) List(ctx context.Context, actorID string) ([]domain.School, error) {
	return s.repository.ListForUser(ctx, actorID)
}

func (s *SchoolServiceImpl) GetMembership(ctx context.Context, actorID, schoolID string) (*domain.SchoolMembership, error) {
	if strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrInvalidSchoolRequest
	}
	return s.repository.GetMembership(ctx, actorID, schoolID)
}

func (s *SchoolServiceImpl) ListAcademicYears(ctx context.Context, actorID, schoolID string) ([]domain.AcademicYear, error) {
	if strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrInvalidAcademicYear
	}
	return s.repository.ListAcademicYears(ctx, actorID, schoolID)
}

func (s *SchoolServiceImpl) CreateAcademicYear(ctx context.Context, actorID, schoolID string, input domain.CreateAcademicYearRequest) (*domain.AcademicYear, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.StartsOn = strings.TrimSpace(input.StartsOn)
	input.EndsOn = strings.TrimSpace(input.EndsOn)
	startsOn, startErr := time.Parse("2006-01-02", input.StartsOn)
	endsOn, endErr := time.Parse("2006-01-02", input.EndsOn)
	if strings.TrimSpace(schoolID) == "" || input.Name == "" || utf8.RuneCountInString(input.Name) > 32 ||
		startErr != nil || endErr != nil || !endsOn.After(startsOn) {
		return nil, domain.ErrInvalidAcademicYear
	}
	return s.repository.CreateAcademicYear(ctx, actorID, schoolID, input)
}

func (s *SchoolServiceImpl) SetCurrentAcademicYear(ctx context.Context, actorID, schoolID, yearID string) error {
	if strings.TrimSpace(schoolID) == "" || strings.TrimSpace(yearID) == "" {
		return domain.ErrInvalidAcademicYear
	}
	return s.repository.SetCurrentAcademicYear(ctx, actorID, schoolID, yearID)
}

func (s *SchoolServiceImpl) ListSchoolClasses(ctx context.Context, actorID, schoolID, academicYearID string) ([]domain.SchoolClass, error) {
	if strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrInvalidSchoolClass
	}
	return s.repository.ListSchoolClasses(ctx, actorID, schoolID, strings.TrimSpace(academicYearID))
}

func (s *SchoolServiceImpl) CreateSchoolClass(ctx context.Context, actorID, schoolID string, input domain.CreateSchoolClassRequest) (*domain.SchoolClass, error) {
	input.AcademicYearID = strings.TrimSpace(input.AcademicYearID)
	input.Name = strings.TrimSpace(input.Name)
	input.GradeLevel = strings.ToUpper(strings.TrimSpace(input.GradeLevel))
	if strings.TrimSpace(schoolID) == "" || input.AcademicYearID == "" || input.Name == "" ||
		utf8.RuneCountInString(input.Name) > 80 || input.GradeLevel == "" || utf8.RuneCountInString(input.GradeLevel) > 16 {
		return nil, domain.ErrInvalidSchoolClass
	}
	return s.repository.CreateSchoolClass(ctx, actorID, schoolID, input)
}

func (s *SchoolServiceImpl) ListSchoolSubjects(ctx context.Context, actorID, schoolID string) ([]domain.SchoolSubject, error) {
	schoolID = strings.TrimSpace(schoolID)
	if schoolID == "" {
		return nil, domain.ErrInvalidSchoolSubject
	}
	return s.repository.ListSchoolSubjects(ctx, actorID, schoolID)
}

func (s *SchoolServiceImpl) CreateSchoolSubject(ctx context.Context, actorID, schoolID string, input domain.CreateSchoolSubjectRequest) (*domain.SchoolSubject, error) {
	schoolID = strings.TrimSpace(schoolID)
	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	input.Name = strings.TrimSpace(input.Name)
	if schoolID == "" || !schoolSubjectCodePattern.MatchString(input.Code) || utf8.RuneCountInString(input.Code) > 32 ||
		input.Name == "" || utf8.RuneCountInString(input.Name) > 120 {
		return nil, domain.ErrInvalidSchoolSubject
	}
	return s.repository.CreateSchoolSubject(ctx, actorID, schoolID, input)
}

func (s *SchoolServiceImpl) ListClassAssignments(ctx context.Context, actorID, schoolID, classID string) (*domain.ClassAssignments, error) {
	if !validUUID(schoolID) || !validUUID(classID) {
		return nil, domain.ErrInvalidAssignment
	}
	return s.repository.ListClassAssignments(ctx, actorID, schoolID, classID)
}

func (s *SchoolServiceImpl) AssignClassStudent(ctx context.Context, actorID, schoolID, classID, userID string) error {
	if !validUUID(schoolID) || !validUUID(classID) || !validUUID(userID) {
		return domain.ErrInvalidAssignment
	}
	return s.repository.AssignClassStudent(ctx, actorID, schoolID, classID, userID)
}

func (s *SchoolServiceImpl) AssignClassTeacher(ctx context.Context, actorID, schoolID, classID, userID, subjectID string) error {
	if !validUUID(schoolID) || !validUUID(classID) || !validUUID(userID) || !validUUID(subjectID) {
		return domain.ErrInvalidAssignment
	}
	return s.repository.AssignClassTeacher(ctx, actorID, schoolID, classID, userID, subjectID)
}

func (s *SchoolServiceImpl) UpdateBranding(ctx context.Context, actorID, schoolID string, input domain.UpdateSchoolBrandingRequest) (*domain.School, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.ToLower(strings.TrimSpace(input.Slug))
	input.LogoURL = strings.TrimSpace(input.LogoURL)
	input.PrimaryColor = strings.ToLower(strings.TrimSpace(input.PrimaryColor))
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 200 ||
		(input.Slug != "" && !schoolSlugPattern.MatchString(input.Slug)) ||
		(input.LogoURL != "" && !schoolLogoURLPattern.MatchString(input.LogoURL)) ||
		!schoolPrimaryColorPattern.MatchString(input.PrimaryColor) || strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrInvalidSchoolRequest
	}
	result, err := s.repository.UpdateBranding(ctx, actorID, schoolID, input)
	if err == nil {
		s.invalidateBrandCache()
	}
	return result, err
}

// invalidateBrandCache dipanggil setelah data yang memengaruhi branding berubah.
func (s *SchoolServiceImpl) invalidateBrandCache() { s.brandCache.clear() }

func (s *SchoolServiceImpl) Branding(ctx context.Context, hostname, slug, schoolID string) (*domain.SchoolBranding, error) {
	hostname = normalizeSchoolHostname(hostname)
	slug = strings.ToLower(strings.TrimSpace(slug))
	if schoolID != "" && !validUUID(schoolID) {
		return nil, nil
	}
	key := hostname + "\x00" + slug + "\x00" + schoolID
	if hostname == "" && slug == "" && schoolID == "" {
		return nil, nil
	}
	if cached, ok := s.brandCache.get(key); ok {
		return cached, nil
	}
	branding, err := s.repository.ResolveBranding(ctx, hostname, slug, schoolID)
	if err != nil {
		return nil, err
	}
	s.brandCache.set(key, branding)
	return branding, nil
}

func (s *SchoolServiceImpl) UserSchoolBranding(ctx context.Context, userID string) (*domain.SchoolBranding, error) {
	if !validUUID(userID) {
		return nil, nil
	}
	return s.repository.UserSchoolBranding(ctx, userID)
}

func (s *SchoolServiceImpl) ListDomains(ctx context.Context, actorID, schoolID string) ([]domain.SchoolDomain, error) {
	if !validUUID(schoolID) {
		return nil, domain.ErrInvalidSchoolRequest
	}
	return s.repository.ListDomains(ctx, actorID, schoolID)
}

// AddDomain hanya untuk sekolah dengan langganan aktif sesuai BRD Fase 3.
func (s *SchoolServiceImpl) AddDomain(ctx context.Context, actorID, schoolID, hostname string) (*domain.SchoolDomain, error) {
	hostname = normalizeSchoolHostname(hostname)
	if !validUUID(schoolID) || !schoolDomainPattern.MatchString(hostname) {
		return nil, domain.ErrInvalidSchoolDomain
	}
	hasPlan, err := s.repository.HasActivePlan(ctx, schoolID)
	if err != nil {
		return nil, err
	}
	if !hasPlan {
		return nil, domain.ErrSchoolDomainPlanRequired
	}
	result, err := s.repository.AddDomain(ctx, actorID, schoolID, hostname)
	if err == nil {
		s.invalidateBrandCache()
	}
	return result, err
}

func (s *SchoolServiceImpl) SetSchoolBrandingLock(ctx context.Context, actorID, schoolID string, locked bool) error {
	if !validUUID(schoolID) {
		return domain.ErrInvalidSchoolRequest
	}
	return s.repository.SetSchoolBrandingLock(ctx, actorID, schoolID, locked)
}

func (s *SchoolServiceImpl) SetQuestionBankMode(ctx context.Context, actorID, schoolID string, tenantOnly bool) error {
	if !validUUID(schoolID) {
		return domain.ErrInvalidSchoolRequest
	}
	return s.repository.SetQuestionBankMode(ctx, actorID, schoolID, tenantOnly)
}

func (s *SchoolServiceImpl) RemoveDomain(ctx context.Context, actorID, domainID string) error {
	if !validUUID(domainID) {
		return domain.ErrSchoolDomainNotFound
	}
	err := s.repository.RemoveDomain(ctx, actorID, domainID)
	if err == nil {
		s.invalidateBrandCache()
	}
	return err
}

func (s *SchoolServiceImpl) OnboardingStatus(ctx context.Context, actorID, schoolID string) (*domain.SchoolOnboarding, error) {
	if !validUUID(schoolID) {
		return nil, domain.ErrInvalidSchoolRequest
	}
	return s.repository.OnboardingStatus(ctx, actorID, schoolID)
}

func (s *SchoolServiceImpl) AddMember(ctx context.Context, actorID, schoolID string, input domain.AddSchoolMemberRequest) (*domain.SchoolMembership, error) {
	input.UserID = strings.TrimSpace(input.UserID)
	input.Role = strings.TrimSpace(strings.ToLower(input.Role))
	switch input.Role {
	case domain.SchoolRoleTeacher, domain.SchoolRolePrincipal, domain.SchoolRoleStudent:
	default:
		return nil, domain.ErrInvalidSchoolRequest
	}
	if input.UserID == "" || schoolID == "" {
		return nil, domain.ErrInvalidSchoolRequest
	}
	return s.repository.AddMember(ctx, actorID, schoolID, input)
}

func (s *SchoolServiceImpl) ListMembers(ctx context.Context, actorID, schoolID string, includeSuspended bool) ([]domain.SchoolMembership, error) {
	if strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrInvalidSchoolRequest
	}
	return s.repository.ListMembers(ctx, actorID, schoolID, includeSuspended)
}

func (s *SchoolServiceImpl) SetMemberStatus(ctx context.Context, actorID, schoolID, membershipID, status string) error {
	if !validUUID(schoolID) || !validUUID(membershipID) || (status != "active" && status != "suspended") {
		return domain.ErrInvalidSchoolRequest
	}
	return s.repository.SetMemberStatus(ctx, actorID, schoolID, membershipID, status)
}

func (s *SchoolServiceImpl) ListAuditLogs(ctx context.Context, actorID, schoolID string, limit int) ([]domain.AuditLogEntry, error) {
	if strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrInvalidSchoolRequest
	}
	return s.repository.ListAuditLogs(ctx, actorID, schoolID, limit)
}

func (s *SchoolServiceImpl) CanManage(ctx context.Context, actorID, schoolID string) (bool, error) {
	return s.repository.CanManage(ctx, actorID, schoolID)
}

func (s *SchoolServiceImpl) ListSubscriptions(ctx context.Context) ([]domain.SchoolSubscription, error) {
	return s.repository.ListSubscriptions(ctx)
}

func (s *SchoolServiceImpl) ListRegistrations(ctx context.Context) ([]domain.SchoolRegistrationEntry, error) {
	return s.repository.ListRegistrations(ctx)
}

func (s *SchoolServiceImpl) SetSubscription(ctx context.Context, actorID, schoolID string, input domain.SchoolSubscriptionInput) error {
	input.PlanName = strings.TrimSpace(input.PlanName)
	if !validUUID(schoolID) || input.PlanName == "" || utf8.RuneCountInString(input.PlanName) > 120 ||
		input.StudentLimit == nil || input.TeacherLimit == nil || *input.StudentLimit < 0 || *input.TeacherLimit < 0 ||
		*input.StudentLimit > 2147483647 || *input.TeacherLimit > 2147483647 || input.ExpiresAt.IsZero() {
		return domain.ErrInvalidSchoolSubscription
	}
	return s.repository.SetSubscription(ctx, actorID, schoolID, input)
}

func (s *SchoolServiceImpl) SetSchoolStatus(ctx context.Context, actorID, schoolID, status string) error {
	status = strings.TrimSpace(strings.ToLower(status))
	if !validUUID(actorID) || !validUUID(schoolID) ||
		(status != "active" && status != "suspended" && status != "archived") {
		return domain.ErrInvalidSchoolStatus
	}
	err := s.repository.SetSchoolStatus(ctx, actorID, schoolID, status)
	if err == nil {
		s.invalidateBrandCache()
	}
	return err
}

func (s *SchoolServiceImpl) ListSubscriptionEvents(ctx context.Context, schoolID string) ([]domain.SchoolSubscriptionEvent, error) {
	if !validUUID(schoolID) {
		return nil, domain.ErrInvalidSchoolRequest
	}
	return s.repository.ListSubscriptionEvents(ctx, schoolID)
}

func (s *SchoolServiceImpl) ListInvoices(ctx context.Context, schoolID string) ([]domain.SchoolInvoice, error) {
	if schoolID != "" && !validUUID(schoolID) {
		return nil, domain.ErrInvalidSchoolInvoice
	}
	return s.repository.ListInvoices(ctx, schoolID)
}

func (s *SchoolServiceImpl) IssueInvoice(ctx context.Context, actorID, schoolID string, input domain.IssueSchoolInvoiceInput) (*domain.SchoolInvoice, error) {
	input.Note = strings.TrimSpace(input.Note)
	if !validUUID(actorID) || !validUUID(schoolID) || input.AmountIDR == nil || *input.AmountIDR < 0 ||
		*input.AmountIDR > 999999999999 || utf8.RuneCountInString(input.Note) > 500 {
		return nil, domain.ErrInvalidSchoolInvoice
	}
	return s.repository.IssueInvoice(ctx, actorID, schoolID, input)
}

func (s *SchoolServiceImpl) ReconcileInvoice(ctx context.Context, actorID, invoiceID string, input domain.ReconcileSchoolInvoiceInput) (*domain.SchoolInvoice, error) {
	input.Status = strings.TrimSpace(input.Status)
	input.PaymentReference = strings.TrimSpace(input.PaymentReference)
	input.Note = strings.TrimSpace(input.Note)
	if !validUUID(actorID) || !validUUID(invoiceID) || utf8.RuneCountInString(input.PaymentReference) > 120 ||
		utf8.RuneCountInString(input.Note) > 500 ||
		(input.Status == domain.SchoolInvoicePaid && input.PaymentReference == "") ||
		(input.Status == domain.SchoolInvoiceVoid && input.Note == "") ||
		(input.Status != domain.SchoolInvoicePaid && input.Status != domain.SchoolInvoiceVoid) {
		return nil, domain.ErrInvalidSchoolInvoice
	}
	return s.repository.ReconcileInvoice(ctx, actorID, invoiceID, input)
}

func (s *SchoolServiceImpl) InvoicePDF(ctx context.Context, invoiceID string) ([]byte, string, error) {
	if !validUUID(invoiceID) {
		return nil, "", domain.ErrInvalidSchoolInvoice
	}
	invoice, err := s.repository.GetInvoice(ctx, invoiceID)
	if err != nil {
		return nil, "", err
	}
	platformName := ""
	if s.platform != nil {
		if settings, err := s.platform.GetSiteSettings(ctx); err == nil && settings != nil {
			platformName = settings.PlatformName
		}
	}
	return RenderSchoolInvoicePDF(*invoice, platformName), invoice.InvoiceNumber, nil
}
