package domain

import (
	"context"
	"errors"
	"time"
)

// ErrTeacherNotVerified dikembalikan saat akun guru belum disetujui operator
// tetapi mencoba mempublikasikan konten atau mengubah bank soal.
var ErrTeacherNotVerified = errors.New("akun guru belum diverifikasi operator")

// TeacherVerification adalah baris data guru yang sedang/belum disetujui dan
// tampil pada panel verifikasi operator/admin.
type TeacherVerification struct {
	ID              string    `json:"id"`
	Email           string    `json:"email"`
	Name            string    `json:"name"`
	TeacherKTP      string    `json:"teacher_ktp"`
	SchoolLevel     string    `json:"school_level"`
	Status          string    `json:"status"`
	RejectionReason string    `json:"rejection_reason"`
	AppealImage     string    `json:"appeal_image"`
	SIMPKBStatus    string    `json:"simpkb_status"`
	SIMPKBImage     string    `json:"simpkb_image"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// TeacherSIMPKBJob adalah data minimum guru pending yang menunggu dicek ke SIMPKB.
type TeacherSIMPKBJob struct {
	UserID     string
	TeacherKTP string
}

// TeacherAppealRequest berisi bukti sanggah guru saat pendaftarannya ditolak.
// AppealImageDataURL berupa data-URI gambar (atau URL jika disediakan klien).
type TeacherAppealRequest struct {
	AppealImageDataURL string `json:"appeal_image_data_url"`
}

type TeacherOverview struct {
	TotalPackages  int64   `json:"total_packages"`
	TotalExams     int64   `json:"total_exams"`
	TotalQuestions int64   `json:"total_questions"`
	TotalSales     int64   `json:"total_sales"`
	TotalRevenue   float64 `json:"total_revenue"`
}

type TeacherDashboard struct {
	Overview          TeacherOverview            `json:"overview"`
	Levels            []string                   `json:"levels"`
	Mapels            []MasterItem               `json:"mapels"`
	AcademicYears     []MasterItem               `json:"academic_years"`
	Kategoris         []MasterItem               `json:"kategoris"`
	Kelas             []MasterItem               `json:"kelas"`
	Packages          []AdminPackage             `json:"packages"`
	Exams             []AdminExam                `json:"exams"`
	Questions         []AdminQuestion            `json:"questions"`
	Transactions      []AdminTransaction         `json:"transactions"`
	CommissionSummary TeacherCommissionSummary   `json:"commission_summary"`
	Commissions       []TeacherCommission        `json:"commissions"`
	Payouts           []TeacherPayout            `json:"payouts"`
	PayoutAccount     TeacherPayoutAccount       `json:"payout_account"`
	FinanceSettings   FinanceSettings            `json:"finance_settings"`
	PayoutRequests    []TeacherWithdrawalRequest `json:"payout_requests"`
	ScoreCategories   []ScoreCategory            `json:"score_categories"`
}

type TeacherRepository interface {
	GetDashboard(ctx context.Context, publisherID string) (*TeacherDashboard, error)
	ListScoreCategories(ctx context.Context) ([]ScoreCategory, error)
	// VerificationStatus mengembalikan status verifikasi guru untuk membatasi
	// publikasi konten sebelum disetujui operator.
	VerificationStatus(ctx context.Context, userID string) (string, error)
	CreatePackage(ctx context.Context, publisherID string, input AdminPackageRequest) (*AdminPackage, error)
	CreatePackageBundle(ctx context.Context, publisherID string, input PackageBundle) (*AdminPackage, error)
	GetPackage(ctx context.Context, publisherID, id string) (*AdminPackage, error)
	UpdatePackage(ctx context.Context, publisherID, id string, input AdminPackageRequest) (*AdminPackage, error)
	DeletePackage(ctx context.Context, publisherID, id string) error
	CreateExam(ctx context.Context, publisherID string, input AdminExamRequest) (*AdminExam, error)
	UpdateExam(ctx context.Context, publisherID, id string, input AdminExamRequest) (*AdminExam, error)
	DeleteExam(ctx context.Context, publisherID, id string) error
	CreateQuestion(ctx context.Context, publisherID string, input AdminQuestionRequest) (*AdminQuestion, error)
	UpdateQuestion(ctx context.Context, publisherID, id string, input AdminQuestionRequest) (*AdminQuestion, error)
	DeleteQuestion(ctx context.Context, publisherID, id string) error
	BulkDeleteQuestions(ctx context.Context, publisherID string, ids []string, packageID string) (int, error)
	ListCBTPublishSettings(ctx context.Context, publisherID string) ([]CBTPublishSetting, error)
	SetExamPublishPembahasan(ctx context.Context, publisherID, examID string, publish bool) (*CBTPublishSetting, error)
	SetExamShuffle(ctx context.Context, publisherID, examID string, shuffleQuestions, shuffleOptions bool) (*CBTPublishSetting, error)
	SetExamScreenLock(ctx context.Context, publisherID, examID string, enabled bool, seconds int) (*CBTPublishSetting, error)
	SetExamScoreRelease(ctx context.Context, publisherID, examID, release string) (*CBTPublishSetting, error)
	ListCBTParticipants(ctx context.Context, publisherID, examID string) ([]CBTParticipant, error)
	// ReleaseParticipantScreenLock membuka blokir layar seorang siswa. Repo
	// wajib memverifikasi examID milik publisher dan attempt masih ongoing.
	ReleaseParticipantScreenLock(ctx context.Context, publisherID, examID, userExamID string, now time.Time) (*ExamScreenLock, error)
	// ResetParticipantScreenLock menghapus catatan pelanggaran layar seorang
	// siswa pada ujian milik publisher ini.
	ResetParticipantScreenLock(ctx context.Context, publisherID, examID, userExamID string) error
	UpdatePayoutAccount(ctx context.Context, publisherID string, input TeacherPayoutAccount) (*TeacherPayoutAccount, error)
	CreatePayoutRequest(ctx context.Context, publisherID string, amount float64) (*TeacherWithdrawalRequest, error)
	CancelPayoutRequest(ctx context.Context, publisherID, requestID string) (*TeacherWithdrawalRequest, error)
	Appeal(ctx context.Context, userID, appealImageDataURL string) error
}

type TeacherService interface {
	GetDashboard(ctx context.Context, publisherID string) (*TeacherDashboard, error)
	CreatePackage(ctx context.Context, publisherID string, input AdminPackageRequest) (*AdminPackage, error)
	CreatePackageBundle(ctx context.Context, publisherID string, input PackageBundle) (*AdminPackage, error)
	UpdatePackage(ctx context.Context, publisherID, id string, input AdminPackageRequest) (*AdminPackage, error)
	DeletePackage(ctx context.Context, publisherID, id string) error
	CreateExam(ctx context.Context, publisherID string, input AdminExamRequest) (*AdminExam, error)
	UpdateExam(ctx context.Context, publisherID, id string, input AdminExamRequest) (*AdminExam, error)
	DeleteExam(ctx context.Context, publisherID, id string) error
	CreateQuestion(ctx context.Context, publisherID string, input AdminQuestionRequest) (*AdminQuestion, error)
	UpdateQuestion(ctx context.Context, publisherID, id string, input AdminQuestionRequest) (*AdminQuestion, error)
	DeleteQuestion(ctx context.Context, publisherID, id string) error
	BulkDeleteQuestions(ctx context.Context, publisherID string, ids []string, packageID string) (int, error)
	ListCBTPublishSettings(ctx context.Context, publisherID string) ([]CBTPublishSetting, error)
	SetExamPublishPembahasan(ctx context.Context, publisherID, examID string, publish bool) (*CBTPublishSetting, error)
	SetExamShuffle(ctx context.Context, publisherID, examID string, shuffleQuestions, shuffleOptions bool) (*CBTPublishSetting, error)
	SetExamScreenLock(ctx context.Context, publisherID, examID string, enabled bool, seconds int) (*CBTPublishSetting, error)
	SetExamScoreRelease(ctx context.Context, publisherID, examID, release string) (*CBTPublishSetting, error)
	ListCBTParticipants(ctx context.Context, publisherID, examID string) ([]CBTParticipant, error)
	// ReleaseParticipantScreenLock membuka blokir layar seorang siswa milik
	// ujian pada request ini.
	ReleaseParticipantScreenLock(ctx context.Context, publisherID, examID, userExamID string) (*ExamScreenLock, error)
	// ResetParticipantScreenLock menghapus catatan pelanggaran layar seorang
	// siswa pada ujian milik publisher ini.
	ResetParticipantScreenLock(ctx context.Context, publisherID, examID, userExamID string) error
	PauseParticipantExam(ctx context.Context, publisherID, examID, userExamID string) error
	ResumeParticipantExam(ctx context.Context, publisherID, examID, userExamID string) error
	ResetParticipantDevice(ctx context.Context, publisherID, examID, userExamID string) error
	GetParticipantExamResult(ctx context.Context, publisherID, examID, userExamID string) (*ExamResultResponse, error)
	UpdatePayoutAccount(ctx context.Context, publisherID string, input TeacherPayoutAccount) (*TeacherPayoutAccount, error)
	CreatePayoutRequest(ctx context.Context, publisherID string, amount float64) (*TeacherWithdrawalRequest, error)
	CancelPayoutRequest(ctx context.Context, publisherID, requestID string) (*TeacherWithdrawalRequest, error)
	Appeal(ctx context.Context, userID string, input TeacherAppealRequest) error
}
