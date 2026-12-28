package domain

import (
	"context"
	"errors"
	"time"
)

const (
	SchoolRoleOperator  = "operator"
	SchoolRoleTeacher   = "teacher"
	SchoolRolePrincipal = "principal"
	SchoolRoleStudent   = "student"
)

var (
	ErrSchoolNotFound            = errors.New("sekolah tidak ditemukan")
	ErrSchoolAccessDenied        = errors.New("akses sekolah ditolak")
	ErrSchoolMemberExists        = errors.New("pengguna sudah menjadi anggota sekolah")
	ErrSchoolExists              = errors.New("NPSN sekolah sudah digunakan")
	ErrInvalidSchoolRequest      = errors.New("data sekolah tidak valid")
	ErrAcademicYearExists        = errors.New("tahun ajaran sudah ada")
	ErrAcademicYearNotFound      = errors.New("tahun ajaran tidak ditemukan")
	ErrInvalidAcademicYear       = errors.New("data tahun ajaran tidak valid")
	ErrSchoolClassExists         = errors.New("kelas/rombel sudah ada")
	ErrInvalidSchoolClass        = errors.New("data kelas/rombel tidak valid")
	ErrSchoolSubjectExists       = errors.New("kode mata pelajaran sudah digunakan")
	ErrInvalidSchoolSubject      = errors.New("data mata pelajaran tidak valid")
	ErrInvalidAssignment         = errors.New("data penugasan tidak valid atau tidak tersedia di sekolah")
	ErrAssignmentExists          = errors.New("penugasan sudah ada")
	ErrSchoolCapacityExceeded    = errors.New("kapasitas anggota sekolah terlampaui atau langganan berakhir")
	ErrInvalidSchoolSubscription = errors.New("data langganan sekolah tidak valid")
	ErrSchoolMembershipNotFound  = errors.New("keanggotaan sekolah tidak ditemukan")
	ErrInvalidSchoolInvoice      = errors.New("data invoice sekolah tidak valid")
	ErrSchoolInvoiceNotFound     = errors.New("invoice sekolah tidak ditemukan")
	ErrSchoolInvoiceConflict     = errors.New("invoice sekolah belum selesai atau tidak dapat diubah")
	ErrInvalidSchoolSlug         = errors.New("slug sekolah tidak valid atau sudah digunakan")
	ErrInvalidSchoolStatus       = errors.New("status sekolah tidak valid")
	ErrSchoolDomainPlanRequired  = errors.New("domain kustom memerlukan langganan sekolah yang aktif")
	ErrSchoolBrandingLocked      = errors.New("branding sekolah dikunci oleh platform")
	ErrInvalidSchoolDomain       = errors.New("domain sekolah tidak valid atau sudah digunakan")
	ErrSchoolDomainNotFound      = errors.New("domain sekolah tidak ditemukan")
	ErrSchoolPackageNotFound     = errors.New("paket langganan tidak ditemukan")
	ErrSchoolPackageInactive     = errors.New("paket langganan tidak aktif")
	ErrInvalidSchoolPackage      = errors.New("data paket langganan tidak valid")
	ErrSchoolOrderNotFound       = errors.New("pesanan langganan sekolah tidak ditemukan")
	ErrSchoolOrderNotPending     = errors.New("pesanan langganan sekolah tidak lagi berstatus menunggu")
	ErrSchoolRegistrationPending = errors.New("sekolah masih menunggu persetujuan admin")
)

const (
	SchoolInvoiceIssued = "issued"
	SchoolInvoicePaid   = "paid"
	SchoolInvoiceVoid   = "void"
)

type School struct {
	ID                     string    `json:"id"`
	Name                   string    `json:"name"`
	Slug                   string    `json:"slug,omitempty"`
	Status                 string    `json:"status,omitempty"`
	QuestionBankTenantOnly bool      `json:"question_bank_tenant_only,omitempty"`
	BrandingLocked         bool      `json:"branding_locked,omitempty"`
	NPSN                   string    `json:"npsn,omitempty"`
	Address                string    `json:"address"`
	Phone                  string    `json:"phone"`
	Email                  string    `json:"email"`
	LogoURL                string    `json:"logo_url"`
	PrimaryColor           string    `json:"primary_color"`
	IsStudent              bool      `json:"is_student,omitempty"`
	MembershipRoles        []string  `json:"membership_roles,omitempty"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

type SchoolMembership struct {
	ID        string    `json:"id"`
	SchoolID  string    `json:"school_id"`
	UserID    string    `json:"user_id"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Name      string    `json:"name,omitempty"`
	Email     string    `json:"email,omitempty"`
}

type ClassStudent struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Status string `json:"status"`
}

type ClassTeacher struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	SubjectID   string `json:"subject_id"`
	SubjectName string `json:"subject_name"`
}

type ClassAssignments struct {
	Students []ClassStudent `json:"students"`
	Teachers []ClassTeacher `json:"teachers"`
}

type ClassStudentRequest struct {
	UserID string `json:"user_id"`
}

type ClassTeacherRequest struct {
	UserID    string `json:"user_id"`
	SubjectID string `json:"subject_id"`
}

type CreateSchoolRequest struct {
	Name    string `json:"name"`
	NPSN    string `json:"npsn"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
}

type UpdateSchoolBrandingRequest struct {
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	LogoURL      string `json:"logo_url"`
	PrimaryColor string `json:"primary_color"`
}

type SchoolDomain struct {
	ID        string    `json:"id"`
	SchoolID  string    `json:"school_id"`
	Domain    string    `json:"domain"`
	CreatedAt time.Time `json:"created_at"`
}

type SchoolOnboardingStep struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Done  bool   `json:"done"`
	Count int    `json:"count"`
}

type SchoolOnboarding struct {
	Steps     []SchoolOnboardingStep `json:"steps"`
	Completed int                    `json:"completed"`
	Total     int                    `json:"total"`
}

// SchoolBranding adalah identitas publik yang aman untuk portal login bermerek.
type SchoolBranding struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	LogoURL      string `json:"logo_url"`
	PrimaryColor string `json:"primary_color"`
	MatchedBy    string `json:"matched_by"`
}

type AcademicYear struct {
	ID        string    `json:"id"`
	SchoolID  string    `json:"school_id"`
	Name      string    `json:"name"`
	StartsOn  string    `json:"starts_on"`
	EndsOn    string    `json:"ends_on"`
	IsCurrent bool      `json:"is_current"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateAcademicYearRequest struct {
	Name      string `json:"name"`
	StartsOn  string `json:"starts_on"`
	EndsOn    string `json:"ends_on"`
	IsCurrent bool   `json:"is_current"`
}

type SchoolClass struct {
	ID             string    `json:"id"`
	SchoolID       string    `json:"school_id"`
	AcademicYearID string    `json:"academic_year_id"`
	Name           string    `json:"name"`
	GradeLevel     string    `json:"grade_level"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateSchoolClassRequest struct {
	AcademicYearID string `json:"academic_year_id"`
	Name           string `json:"name"`
	GradeLevel     string `json:"grade_level"`
}

type SchoolSubject struct {
	ID        string    `json:"id"`
	SchoolID  string    `json:"school_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateSchoolSubjectRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type AddSchoolMemberRequest struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

// SchoolRegistrationRequest adalah isian formulir pendaftaran sekolah mandiri
// (self-service). Sekolah dibuat berstatus "pending" sampai disetujui owner.
type SchoolRegistrationRequest struct {
	SchoolName  string `json:"school_name"`
	NPSN        string `json:"npsn"`
	Address     string `json:"address"`
	Phone       string `json:"phone"`
	SchoolEmail string `json:"school_email"`
	ContactName string `json:"contact_name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	SchoolLevel string `json:"school_level"`
}

// SchoolRegistrationRecord adalah hasil validasi + hash kata sandi yang
// siap dieksekusi repository dalam satu transaksi.
type SchoolRegistrationRecord struct {
	SchoolName   string
	NPSN         string
	Address      string
	Phone        string
	SchoolEmail  string
	ContactName  string
	Email        string
	PasswordHash string
	SchoolLevel  string
}

// SchoolRegistrationResult menandai keberhasilan pendaftaran yang menunggu
// persetujuan operator platform.
type SchoolRegistrationResult struct {
	SchoolID string `json:"school_id"`
	Status   string `json:"status"`
}

// SchoolPackage adalah paket langganan yang dapat dibeli sendiri oleh
// operator sekolah (alur B2C). "Akun" dalam model harga = akun guru;
// kind addon menambah kuota guru paket dasar.
type SchoolPackage struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	PriceAmount  int64     `json:"price_amount"`
	Currency     string    `json:"currency"`
	ValidityDays int       `json:"validity_days"`
	StudentLimit int       `json:"student_limit"`
	TeacherLimit int       `json:"teacher_limit"`
	PackageKind  string    `json:"package_kind"`
	Active       bool      `json:"active"`
	SortOrder    int       `json:"sort_order"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type SchoolPackageInput struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	PriceAmount  int64  `json:"price_amount"`
	Currency     string `json:"currency"`
	ValidityDays int    `json:"validity_days"`
	StudentLimit int    `json:"student_limit"`
	TeacherLimit int    `json:"teacher_limit"`
	PackageKind  string `json:"package_kind"`
	Active       *bool  `json:"active"`
	SortOrder    int    `json:"sort_order"`
}

// SchoolOrder adalah transaksi pembelian/perpanjangan langganan sekolah.
type SchoolOrder struct {
	ID                string     `json:"id"`
	SchoolID          string     `json:"school_id"`
	PackageID         string     `json:"package_id,omitempty"`
	ActorUserID       string     `json:"actor_user_id"`
	PackageName       string     `json:"package_name"`
	PackageKind       string     `json:"package_kind"`
	InvoiceNumber     string     `json:"invoice_number"`
	Amount            int64      `json:"amount"`
	Currency          string     `json:"currency"`
	ValidityDays      int        `json:"validity_days"`
	Status            string     `json:"status"`
	PaymentURL        string     `json:"payment_url,omitempty"`
	ProviderSessionID string     `json:"-"`
	PaymentMethod     string     `json:"payment_method,omitempty"`
	ExpiresAt         *time.Time `json:"expires_at,omitempty"`
	PaidAt            *time.Time `json:"paid_at,omitempty"`
	PeriodStart       *time.Time `json:"period_start,omitempty"`
	PeriodEnd         *time.Time `json:"period_end,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

type SchoolBillingStatus struct {
	SchoolID     string     `json:"school_id"`
	SchoolStatus string     `json:"school_status"`
	PlanName     string     `json:"plan_name"`
	StudentLimit int        `json:"student_limit"`
	TeacherLimit int        `json:"teacher_limit"`
	ExpiresAt    *time.Time `json:"expires_at"`
	Students     int        `json:"students"`
	Teachers     int        `json:"teachers"`
	Active       bool       `json:"active"`
}

// SchoolBillingRepository memisahkan akses data modul billing sekolah.
type SchoolBillingRepository interface {
	ListPackages(ctx context.Context, activeOnly bool) ([]SchoolPackage, error)
	GetPackage(ctx context.Context, id string) (*SchoolPackage, error)
	CreatePackage(ctx context.Context, input SchoolPackageInput) (*SchoolPackage, error)
	UpdatePackage(ctx context.Context, id string, input SchoolPackageInput) (*SchoolPackage, error)
	CreateOrder(ctx context.Context, order SchoolOrder) (*SchoolOrder, error)
	GetOrder(ctx context.Context, id string) (*SchoolOrder, error)
	GetOrderByInvoice(ctx context.Context, invoice string) (*SchoolOrder, error)
	ListOrders(ctx context.Context, schoolID string) ([]SchoolOrder, error)
	AttachOrderSession(ctx context.Context, id, url, sessionID string, expiresAt time.Time) (*SchoolOrder, error)
	SetOrderStatus(ctx context.Context, invoice string, amount int64, status string, paidAt time.Time) (*SchoolOrder, bool, error)
	RecordOrderEvent(ctx context.Context, eventID, orderID, invoice, payloadSHA, status string) (bool, error)
	GetBillingStatus(ctx context.Context, actorID, schoolID string) (*SchoolBillingStatus, error)
}

// SchoolBillingService menangani pembelian langganan mandiri oleh sekolah.
type SchoolBillingService interface {
	ListPackages(ctx context.Context) ([]SchoolPackage, error)
	ListAdminPackages(ctx context.Context) ([]SchoolPackage, error)
	CreatePackage(ctx context.Context, input SchoolPackageInput) (*SchoolPackage, error)
	UpdatePackage(ctx context.Context, id string, input SchoolPackageInput) (*SchoolPackage, error)
	Status(ctx context.Context, actorID, schoolID string) (*SchoolBillingStatus, error)
	ListOrders(ctx context.Context, actorID, schoolID string) ([]SchoolOrder, error)
	Checkout(ctx context.Context, actorID, schoolID string, packageID string) (*SchoolOrder, error)
	HandleGatewayPayment(ctx context.Context, event PaymentWebhookRequest) (bool, error)
}

// SchoolRegistrationEntry adalah baris antrean pendaftaran sekolah untuk
// panel admin: identitas sekolah, pengelola, dan isi saat ini.
type SchoolRegistrationEntry struct {
	SchoolID       string    `json:"school_id"`
	SchoolName     string    `json:"school_name"`
	NPSN           string    `json:"npsn"`
	Slug           string    `json:"slug"`
	Address        string    `json:"address"`
	Phone          string    `json:"phone"`
	SchoolEmail    string    `json:"school_email"`
	SchoolLevel    string    `json:"school_level"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	OperatorID     string    `json:"operator_id"`
	OperatorName   string    `json:"operator_name"`
	OperatorEmail  string    `json:"operator_email"`
	OperatorPhone  string    `json:"operator_phone"`
	Students       int       `json:"students"`
	Teachers       int       `json:"teachers"`
	SubscriptionOn bool      `json:"subscription_configured"`
}

type SchoolSubscription struct {
	SchoolID       string     `json:"school_id"`
	SchoolName     string     `json:"school_name"`
	Status         string     `json:"status"`
	BrandingLocked bool       `json:"branding_locked"`
	Configured     bool       `json:"configured"`
	PlanName       string     `json:"plan_name"`
	StudentLimit   int        `json:"student_limit"`
	TeacherLimit   int        `json:"teacher_limit"`
	ExpiresAt      *time.Time `json:"expires_at"`
	Students       int        `json:"students"`
	Teachers       int        `json:"teachers"`
}

type SchoolSubscriptionInput struct {
	PlanName     string    `json:"plan_name"`
	StudentLimit *int      `json:"student_limit"`
	TeacherLimit *int      `json:"teacher_limit"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// SchoolSubscriptionEvent mencatat perubahan paket/kapasitas per sekolah.
type SchoolSubscriptionEvent struct {
	ID           string     `json:"id"`
	SchoolID     string     `json:"school_id"`
	Action       string     `json:"action"`
	PlanName     string     `json:"plan_name"`
	StudentLimit *int       `json:"student_limit"`
	TeacherLimit *int       `json:"teacher_limit"`
	ExpiresAt    *time.Time `json:"expires_at"`
	ChangedAt    time.Time  `json:"changed_at"`
}

type SchoolInvoice struct {
	ID               string     `json:"id"`
	SchoolID         string     `json:"school_id"`
	SchoolName       string     `json:"school_name"`
	InvoiceNumber    string     `json:"invoice_number"`
	PlanName         string     `json:"plan_name"`
	StudentLimit     int        `json:"student_limit"`
	TeacherLimit     int        `json:"teacher_limit"`
	AmountIDR        int64      `json:"amount_idr"`
	PeriodEnd        time.Time  `json:"period_end"`
	Status           string     `json:"status"`
	PaymentReference string     `json:"payment_reference"`
	Note             string     `json:"note"`
	IssuedAt         time.Time  `json:"issued_at"`
	ReconciledAt     *time.Time `json:"reconciled_at"`
}

type IssueSchoolInvoiceInput struct {
	AmountIDR *int64 `json:"amount_idr"`
	Note      string `json:"note"`
}

type ReconcileSchoolInvoiceInput struct {
	Status           string `json:"status"`
	PaymentReference string `json:"payment_reference"`
	Note             string `json:"note"`
}

type SchoolRepository interface {
	Create(ctx context.Context, input CreateSchoolRequest, operatorID string) (*School, error)
	RegisterSchool(ctx context.Context, record SchoolRegistrationRecord) (*School, error)
	ListForUser(ctx context.Context, userID string) ([]School, error)
	GetMembership(ctx context.Context, userID, schoolID string) (*SchoolMembership, error)
	ListAcademicYears(ctx context.Context, actorID, schoolID string) ([]AcademicYear, error)
	CreateAcademicYear(ctx context.Context, actorID, schoolID string, input CreateAcademicYearRequest) (*AcademicYear, error)
	SetCurrentAcademicYear(ctx context.Context, actorID, schoolID, yearID string) error
	ListSchoolClasses(ctx context.Context, actorID, schoolID, academicYearID string) ([]SchoolClass, error)
	CreateSchoolClass(ctx context.Context, actorID, schoolID string, input CreateSchoolClassRequest) (*SchoolClass, error)
	ListSchoolSubjects(ctx context.Context, actorID, schoolID string) ([]SchoolSubject, error)
	CreateSchoolSubject(ctx context.Context, actorID, schoolID string, input CreateSchoolSubjectRequest) (*SchoolSubject, error)
	ListClassAssignments(ctx context.Context, actorID, schoolID, classID string) (*ClassAssignments, error)
	AssignClassStudent(ctx context.Context, actorID, schoolID, classID, userID string) error
	AssignClassTeacher(ctx context.Context, actorID, schoolID, classID, userID, subjectID string) error
	UpdateBranding(ctx context.Context, actorID, schoolID string, input UpdateSchoolBrandingRequest) (*School, error)
	ResolveBranding(ctx context.Context, hostname, slug, schoolID string) (*SchoolBranding, error)
	UserSchoolBranding(ctx context.Context, userID string) (*SchoolBranding, error)
	ListDomains(ctx context.Context, actorID, schoolID string) ([]SchoolDomain, error)
	AddDomain(ctx context.Context, actorID, schoolID, hostname string) (*SchoolDomain, error)
	RemoveDomain(ctx context.Context, actorID, domainID string) error
	OnboardingStatus(ctx context.Context, actorID, schoolID string) (*SchoolOnboarding, error)
	AddMember(ctx context.Context, actorID, schoolID string, input AddSchoolMemberRequest) (*SchoolMembership, error)
	ListMembers(ctx context.Context, actorID, schoolID string, includeSuspended bool) ([]SchoolMembership, error)
	SetMemberStatus(ctx context.Context, actorID, schoolID, membershipID, status string) error
	ListAuditLogs(ctx context.Context, actorID, schoolID string, limit int) ([]AuditLogEntry, error)
	CanManage(ctx context.Context, actorID, schoolID string) (bool, error)
	ListSubscriptions(ctx context.Context) ([]SchoolSubscription, error)
	ListRegistrations(ctx context.Context) ([]SchoolRegistrationEntry, error)
	SetSubscription(ctx context.Context, actorID, schoolID string, input SchoolSubscriptionInput) error
	SetSchoolStatus(ctx context.Context, actorID, schoolID, status string) error
	SetSchoolBrandingLock(ctx context.Context, actorID, schoolID string, locked bool) error
	SetQuestionBankMode(ctx context.Context, actorID, schoolID string, tenantOnly bool) error
	HasActivePlan(ctx context.Context, schoolID string) (bool, error)
	ListSubscriptionEvents(ctx context.Context, schoolID string) ([]SchoolSubscriptionEvent, error)
	ListInvoices(ctx context.Context, schoolID string) ([]SchoolInvoice, error)
	IssueInvoice(ctx context.Context, actorID, schoolID string, input IssueSchoolInvoiceInput) (*SchoolInvoice, error)
	GetInvoice(ctx context.Context, invoiceID string) (*SchoolInvoice, error)
	ReconcileInvoice(ctx context.Context, actorID, invoiceID string, input ReconcileSchoolInvoiceInput) (*SchoolInvoice, error)
}

type SchoolService interface {
	Create(ctx context.Context, actorID string, input CreateSchoolRequest) (*School, error)
	RegisterSchool(ctx context.Context, input SchoolRegistrationRequest) (*SchoolRegistrationResult, error)
	List(ctx context.Context, actorID string) ([]School, error)
	GetMembership(ctx context.Context, actorID, schoolID string) (*SchoolMembership, error)
	ListAcademicYears(ctx context.Context, actorID, schoolID string) ([]AcademicYear, error)
	CreateAcademicYear(ctx context.Context, actorID, schoolID string, input CreateAcademicYearRequest) (*AcademicYear, error)
	SetCurrentAcademicYear(ctx context.Context, actorID, schoolID, yearID string) error
	ListSchoolClasses(ctx context.Context, actorID, schoolID, academicYearID string) ([]SchoolClass, error)
	CreateSchoolClass(ctx context.Context, actorID, schoolID string, input CreateSchoolClassRequest) (*SchoolClass, error)
	ListSchoolSubjects(ctx context.Context, actorID, schoolID string) ([]SchoolSubject, error)
	CreateSchoolSubject(ctx context.Context, actorID, schoolID string, input CreateSchoolSubjectRequest) (*SchoolSubject, error)
	ListClassAssignments(ctx context.Context, actorID, schoolID, classID string) (*ClassAssignments, error)
	AssignClassStudent(ctx context.Context, actorID, schoolID, classID, userID string) error
	AssignClassTeacher(ctx context.Context, actorID, schoolID, classID, userID, subjectID string) error
	UpdateBranding(ctx context.Context, actorID, schoolID string, input UpdateSchoolBrandingRequest) (*School, error)
	Branding(ctx context.Context, hostname, slug, schoolID string) (*SchoolBranding, error)
	UserSchoolBranding(ctx context.Context, userID string) (*SchoolBranding, error)
	ListDomains(ctx context.Context, actorID, schoolID string) ([]SchoolDomain, error)
	AddDomain(ctx context.Context, actorID, schoolID, hostname string) (*SchoolDomain, error)
	RemoveDomain(ctx context.Context, actorID, domainID string) error
	OnboardingStatus(ctx context.Context, actorID, schoolID string) (*SchoolOnboarding, error)
	AddMember(ctx context.Context, actorID, schoolID string, input AddSchoolMemberRequest) (*SchoolMembership, error)
	ListMembers(ctx context.Context, actorID, schoolID string, includeSuspended bool) ([]SchoolMembership, error)
	SetMemberStatus(ctx context.Context, actorID, schoolID, membershipID, status string) error
	ListAuditLogs(ctx context.Context, actorID, schoolID string, limit int) ([]AuditLogEntry, error)
	CanManage(ctx context.Context, actorID, schoolID string) (bool, error)
	ListSubscriptions(ctx context.Context) ([]SchoolSubscription, error)
	ListRegistrations(ctx context.Context) ([]SchoolRegistrationEntry, error)
	SetSubscription(ctx context.Context, actorID, schoolID string, input SchoolSubscriptionInput) error
	SetSchoolStatus(ctx context.Context, actorID, schoolID, status string) error
	SetSchoolBrandingLock(ctx context.Context, actorID, schoolID string, locked bool) error
	SetQuestionBankMode(ctx context.Context, actorID, schoolID string, tenantOnly bool) error
	ListSubscriptionEvents(ctx context.Context, schoolID string) ([]SchoolSubscriptionEvent, error)
	ListInvoices(ctx context.Context, schoolID string) ([]SchoolInvoice, error)
	IssueInvoice(ctx context.Context, actorID, schoolID string, input IssueSchoolInvoiceInput) (*SchoolInvoice, error)
	ReconcileInvoice(ctx context.Context, actorID, invoiceID string, input ReconcileSchoolInvoiceInput) (*SchoolInvoice, error)
	InvoicePDF(ctx context.Context, invoiceID string) ([]byte, string, error)
}
