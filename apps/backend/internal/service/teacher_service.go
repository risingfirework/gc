package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"tka/apps/backend/internal/domain"
)

var payoutNumberPattern = regexp.MustCompile(`^[0-9]{6,30}$`)
var payoutPhonePattern = regexp.MustCompile(`^(?:\+62|62|0)[0-9]{8,13}$`)

type TeacherService struct {
	repository domain.TeacherRepository
	access     domain.CBTAccessService
	analytics  domain.ExamAnalyticsService
	cbt        domain.CBTService
}

type minimumSellPackagePriceProvider interface {
	GetMinimumSellPackagePrice(ctx context.Context) (int, error)
}

func (s *TeacherService) validateSellPackagePrice(ctx context.Context, input domain.AdminPackageRequest) error {
	if input.ExamType != "sell" {
		return nil
	}
	minimum := 5000.0
	if provider, ok := s.repository.(minimumSellPackagePriceProvider); ok {
		value, err := provider.GetMinimumSellPackagePrice(ctx)
		if err != nil {
			return err
		}
		minimum = float64(value)
	}
	if input.Price < minimum {
		return domain.ErrInvalidInput
	}
	return nil
}

func NewTeacherService(repository domain.TeacherRepository) *TeacherService {
	return &TeacherService{repository: repository}
}

// tenantVisibilityResolver memberi mode bank soal sekolah guru. Opsional:
// repository stub tanpa resolver memperlakukan semua paket sebagai platform.
type tenantVisibilityResolver interface {
	SchoolQuestionBankMode(ctx context.Context, publisherID string) (schoolID string, tenantOnly bool, err error)
}

// applyVisibility menandai paket tenant-only milik guru yang sekolahnya
// mengaktifkan mode bank soal internal.
func (s *TeacherService) applyVisibility(ctx context.Context, publisherID string, input *domain.AdminPackageRequest) error {
	input.Visibility = "platform"
	input.TenantSchoolID = ""
	resolver, ok := s.repository.(tenantVisibilityResolver)
	if !ok {
		return nil
	}
	schoolID, tenantOnly, err := resolver.SchoolQuestionBankMode(ctx, publisherID)
	if err != nil {
		return err
	}
	if tenantOnly && schoolID != "" {
		input.Visibility = "tenant"
		input.TenantSchoolID = schoolID
	}
	return nil
}

// ConfigureCBTAccess memasang layanan kebijakan akses CBT guru. Bila tidak
// dipasang (mis. pada unit test), pembuatan paket CBT berjalan tanpa gate.
func (s *TeacherService) ConfigureCBTAccess(access domain.CBTAccessService) {
	s.access = access
}
func (s *TeacherService) ConfigureAnalytics(analytics domain.ExamAnalyticsService) {
	s.analytics = analytics
}
func (s *TeacherService) ConfigureCBT(cbt domain.CBTService) {
	s.cbt = cbt
}

func (s *TeacherService) beginCBTCreation(ctx context.Context, publisherID string) (string, error) {
	if s.access == nil {
		return "", nil
	}
	return s.access.BeginCBTCreation(ctx, publisherID)
}

func (s *TeacherService) refundCBTCreation(ctx context.Context, publisherID, token string) {
	if s.access != nil && token != "" {
		_ = s.access.RefundCBTCreation(ctx, publisherID, token)
	}
}

// requireVerifiedTeacher memblokir publikasi konten oleh akun guru yang belum
// disetujui operator. Ini menutup celah pendaftaran mandiri sebagai "guru".
func (s *TeacherService) requireVerifiedTeacher(ctx context.Context, publisherID string) error {
	status, err := s.repository.VerificationStatus(ctx, publisherID)
	if err != nil {
		return err
	}
	if status != domain.TeacherVerificationApproved {
		return domain.ErrTeacherNotVerified
	}
	return nil
}
func (s *TeacherService) GetDashboard(ctx context.Context, publisherID string) (*domain.TeacherDashboard, error) {
	return s.repository.GetDashboard(ctx, publisherID)
}
func (s *TeacherService) CreatePackage(ctx context.Context, publisherID string, input domain.AdminPackageRequest) (*domain.AdminPackage, error) {
	if err := s.requireVerifiedTeacher(ctx, publisherID); err != nil {
		return nil, err
	}
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.Kode = strings.ToUpper(strings.TrimSpace(input.Kode))
	input.Status = domain.StatusInactive
	applyPackagePolicies(&input)
	if err := s.applyVisibility(ctx, publisherID, &input); err != nil {
		return nil, err
	}
	if input.ExamType == "cbt" {
		input.Status = domain.StatusActive
	}
	if err := s.validateSellPackagePrice(ctx, input); err != nil {
		return nil, err
	}
	if validateAdminPackage(input) != nil {
		return nil, domain.ErrInvalidInput
	}
	var token string
	if input.ExamType == "cbt" {
		var err error
		token, err = s.beginCBTCreation(ctx, publisherID)
		if err != nil {
			return nil, err
		}
	}
	result, err := s.repository.CreatePackage(ctx, publisherID, input)
	if err != nil {
		s.refundCBTCreation(ctx, publisherID, token)
		return nil, err
	}
	return result, nil
}
func (s *TeacherService) UpdatePackage(ctx context.Context, publisherID, id string, input domain.AdminPackageRequest) (*domain.AdminPackage, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.Kode = strings.ToUpper(strings.TrimSpace(input.Kode))
	input.ExamType = strings.ToLower(strings.TrimSpace(input.ExamType))
	if !validUUID(id) {
		return nil, domain.ErrInvalidInput
	}
	var existing *domain.AdminPackage
	if input.ExamType == "cbt" {
		current, err := s.repository.GetPackage(ctx, publisherID, id)
		if err != nil {
			return nil, err
		}
		existing = current
		if input.StartDate == "" && input.EndDate == "" {
			input.StartDate = strings.TrimSpace(current.StartDate)
			input.EndDate = strings.TrimSpace(current.EndDate)
		}
	}
	input.Status = domain.StatusInactive
	applyPackagePolicies(&input)
	if input.ExamType == "cbt" {
		input.Status = domain.StatusActive
	}
	if err := s.applyVisibility(ctx, publisherID, &input); err != nil {
		return nil, err
	}
	if err := s.validateSellPackagePrice(ctx, input); err != nil {
		return nil, err
	}
	if validateAdminPackage(input) != nil {
		return nil, domain.ErrInvalidInput
	}
	var token string
	if input.ExamType == "cbt" && existing != nil && existing.ExamType != "cbt" {
		var err error
		token, err = s.beginCBTCreation(ctx, publisherID)
		if err != nil {
			return nil, err
		}
	}
	result, err := s.repository.UpdatePackage(ctx, publisherID, id, input)
	if err != nil {
		s.refundCBTCreation(ctx, publisherID, token)
		return nil, err
	}
	return result, nil
}
func (s *TeacherService) CreatePackageBundle(ctx context.Context, publisherID string, input domain.PackageBundle) (*domain.AdminPackage, error) {
	if err := s.requireVerifiedTeacher(ctx, publisherID); err != nil {
		return nil, err
	}
	input.Package.Title = strings.TrimSpace(input.Package.Title)
	input.Package.Description = strings.TrimSpace(input.Package.Description)
	input.Package.Kode = strings.ToUpper(strings.TrimSpace(input.Package.Kode))
	input.Package.Status = domain.StatusInactive
	applyPackagePolicies(&input.Package)
	if input.Package.ExamType == "cbt" {
		input.Package.Status = domain.StatusActive
	}
	if err := s.applyVisibility(ctx, publisherID, &input.Package); err != nil {
		return nil, err
	}
	if err := s.validateSellPackagePrice(ctx, input.Package); err != nil {
		return nil, err
	}
	if input.Exam != nil {
		categories, err := s.repository.ListScoreCategories(ctx)
		if err != nil {
			return nil, fmt.Errorf("list score categories: %w", err)
		}
		if err := normalizeExamInput(categories, input.Exam); err != nil {
			return nil, err
		}
	}
	for index := range input.Questions {
		input.Questions[index] = normalizeQuestion(input.Questions[index])
		input.Questions[index].Status = normalizeAdminStatus(input.Questions[index].Status)
	}
	if validatePackageBundle(input) != nil {
		return nil, domain.ErrInvalidInput
	}
	var token string
	if input.Package.ExamType == "cbt" {
		var err error
		token, err = s.beginCBTCreation(ctx, publisherID)
		if err != nil {
			return nil, err
		}
	}
	result, err := s.repository.CreatePackageBundle(ctx, publisherID, input)
	if err != nil {
		s.refundCBTCreation(ctx, publisherID, token)
		return nil, err
	}
	return result, nil
}
func (s *TeacherService) DeletePackage(ctx context.Context, publisherID, id string) error {
	if !validUUID(id) {
		return domain.ErrInvalidInput
	}
	return s.repository.DeletePackage(ctx, publisherID, id)
}
func (s *TeacherService) CreateExam(ctx context.Context, publisherID string, input domain.AdminExamRequest) (*domain.AdminExam, error) {
	if err := s.requireVerifiedTeacher(ctx, publisherID); err != nil {
		return nil, err
	}
	categories, err := s.repository.ListScoreCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("list score categories: %w", err)
	}
	if normalizeExamInput(categories, &input) != nil {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.CreateExam(ctx, publisherID, input)
}
func (s *TeacherService) UpdateExam(ctx context.Context, publisherID, id string, input domain.AdminExamRequest) (*domain.AdminExam, error) {
	categories, err := s.repository.ListScoreCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("list score categories: %w", err)
	}
	if !validUUID(id) || normalizeExamInput(categories, &input) != nil {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.UpdateExam(ctx, publisherID, id, input)
}
func (s *TeacherService) DeleteExam(ctx context.Context, publisherID, id string) error {
	if !validUUID(id) {
		return domain.ErrInvalidInput
	}
	return s.repository.DeleteExam(ctx, publisherID, id)
}
func (s *TeacherService) ListCBTPublishSettings(ctx context.Context, publisherID string) ([]domain.CBTPublishSetting, error) {
	if !validUUID(publisherID) {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.ListCBTPublishSettings(ctx, publisherID)
}
func (s *TeacherService) SetExamPublishPembahasan(ctx context.Context, publisherID, examID string, publish bool) (*domain.CBTPublishSetting, error) {
	if !validUUID(publisherID) || !validUUID(examID) {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.SetExamPublishPembahasan(ctx, publisherID, examID, publish)
}
func (s *TeacherService) SetExamShuffle(ctx context.Context, publisherID, examID string, shuffleQuestions, shuffleOptions bool) (*domain.CBTPublishSetting, error) {
	if !validUUID(publisherID) || !validUUID(examID) {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.SetExamShuffle(ctx, publisherID, examID, shuffleQuestions, shuffleOptions)
}
func (s *TeacherService) SetExamScreenLock(ctx context.Context, publisherID, examID string, enabled bool, seconds int) (*domain.CBTPublishSetting, error) {
	if !validUUID(publisherID) || !validUUID(examID) || !validScreenLockSeconds(seconds) {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.SetExamScreenLock(ctx, publisherID, examID, enabled, seconds)
}
func (s *TeacherService) SetExamScoreRelease(ctx context.Context, publisherID, examID, release string) (*domain.CBTPublishSetting, error) {
	if !validUUID(publisherID) || !validUUID(examID) || !validScoreRelease(release) {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.SetExamScoreRelease(ctx, publisherID, examID, release)
}
func (s *TeacherService) ListCBTParticipants(ctx context.Context, publisherID, examID string) ([]domain.CBTParticipant, error) {
	if !validUUID(publisherID) || !validUUID(examID) {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.ListCBTParticipants(ctx, publisherID, examID)
}

// ReleaseParticipantScreenLock membuka blokir layar seorang siswa. Repository
// membatasi attempt pada paket milik guru ini.
func (s *TeacherService) ReleaseParticipantScreenLock(ctx context.Context, publisherID, examID, userExamID string) (*domain.ExamScreenLock, error) {
	if !validUUID(publisherID) || !validUUID(examID) || !validUUID(userExamID) {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.ReleaseParticipantScreenLock(ctx, publisherID, examID, userExamID, time.Now().UTC())
}

// ResetParticipantScreenLock menghapus catatan pelanggaran layar seorang siswa
// pada ujian milik guru ini.
func (s *TeacherService) ResetParticipantScreenLock(ctx context.Context, publisherID, examID, userExamID string) error {
	if !validUUID(publisherID) || !validUUID(examID) || !validUUID(userExamID) {
		return domain.ErrInvalidInput
	}
	return s.repository.ResetParticipantScreenLock(ctx, publisherID, examID, userExamID)
}

func (s *TeacherService) verifyParticipantOwnership(ctx context.Context, publisherID, examID, userExamID string) error {
	items, err := s.repository.ListCBTParticipants(ctx, publisherID, examID)
	if err != nil {
		return err
	}
	for _, p := range items {
		if p.UserExamID == userExamID {
			return nil
		}
	}
	return domain.ErrExamForbidden
}

func (s *TeacherService) PauseParticipantExam(ctx context.Context, publisherID, examID, userExamID string) error {
	if !validUUID(publisherID) || !validUUID(examID) || !validUUID(userExamID) || s.cbt == nil {
		return domain.ErrInvalidInput
	}
	if err := s.verifyParticipantOwnership(ctx, publisherID, examID, userExamID); err != nil {
		return err
	}
	return s.cbt.PauseUserExam(ctx, userExamID)
}

func (s *TeacherService) ResumeParticipantExam(ctx context.Context, publisherID, examID, userExamID string) error {
	if !validUUID(publisherID) || !validUUID(examID) || !validUUID(userExamID) || s.cbt == nil {
		return domain.ErrInvalidInput
	}
	if err := s.verifyParticipantOwnership(ctx, publisherID, examID, userExamID); err != nil {
		return err
	}
	return s.cbt.ResumeUserExam(ctx, userExamID)
}

func (s *TeacherService) ResetParticipantDevice(ctx context.Context, publisherID, examID, userExamID string) error {
	if !validUUID(publisherID) || !validUUID(examID) || !validUUID(userExamID) || s.cbt == nil {
		return domain.ErrInvalidInput
	}
	if err := s.verifyParticipantOwnership(ctx, publisherID, examID, userExamID); err != nil {
		return err
	}
	return s.cbt.ResetUserExamDevice(ctx, userExamID)
}

func (s *TeacherService) GetParticipantExamResult(ctx context.Context, publisherID, examID, userExamID string) (*domain.ExamResultResponse, error) {
	if !validUUID(publisherID) || !validUUID(examID) || !validUUID(userExamID) || s.analytics == nil {
		return nil, domain.ErrInvalidInput
	}
	if err := s.verifyParticipantOwnership(ctx, publisherID, examID, userExamID); err != nil {
		return nil, err
	}
	return s.analytics.GetParticipantResult(ctx, userExamID)
}
func (s *TeacherService) CreateQuestion(ctx context.Context, publisherID string, input domain.AdminQuestionRequest) (*domain.AdminQuestion, error) {
	if err := s.requireVerifiedTeacher(ctx, publisherID); err != nil {
		return nil, err
	}
	input = normalizeQuestion(input)
	input.Status = normalizeAdminStatus(input.Status)
	if validateAdminQuestion(input) != nil {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.CreateQuestion(ctx, publisherID, input)
}
func (s *TeacherService) UpdateQuestion(ctx context.Context, publisherID, id string, input domain.AdminQuestionRequest) (*domain.AdminQuestion, error) {
	if err := s.requireVerifiedTeacher(ctx, publisherID); err != nil {
		return nil, err
	}
	input = normalizeQuestion(input)
	input.Status = normalizeAdminStatus(input.Status)
	if !validUUID(id) || validateAdminQuestion(input) != nil {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.UpdateQuestion(ctx, publisherID, id, input)
}
func (s *TeacherService) DeleteQuestion(ctx context.Context, publisherID, id string) error {
	if !validUUID(id) {
		return domain.ErrInvalidInput
	}
	return s.repository.DeleteQuestion(ctx, publisherID, id)
}
func (s *TeacherService) BulkDeleteQuestions(ctx context.Context, publisherID string, ids []string, packageID string) (int, error) {
	for _, id := range ids {
		if !validUUID(id) {
			return 0, domain.ErrInvalidInput
		}
	}
	if len(ids) == 0 && (!validUUID(packageID) || packageID == "") {
		return 0, domain.ErrInvalidInput
	}
	return s.repository.BulkDeleteQuestions(ctx, publisherID, ids, packageID)
}

func (s *TeacherService) UpdatePayoutAccount(ctx context.Context, publisherID string, input domain.TeacherPayoutAccount) (*domain.TeacherPayoutAccount, error) {
	input.Method = strings.ToLower(strings.TrimSpace(input.Method))
	input.Provider = strings.TrimSpace(input.Provider)
	input.AccountNumber = strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(input.AccountNumber), " ", ""), "-", "")
	input.AccountHolderName = strings.Join(strings.Fields(input.AccountHolderName), " ")
	input.Phone = strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(input.Phone), " ", ""), "-", "")
	if (input.Method != "bank_transfer" && input.Method != "e_wallet") || input.Provider == "" || len(input.Provider) > 80 || !payoutNumberPattern.MatchString(input.AccountNumber) || input.AccountHolderName == "" || len(input.AccountHolderName) > 120 || (input.Phone != "" && !payoutPhonePattern.MatchString(input.Phone)) {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.UpdatePayoutAccount(ctx, publisherID, input)
}

func (s *TeacherService) CreatePayoutRequest(ctx context.Context, publisherID string, amount float64) (*domain.TeacherWithdrawalRequest, error) {
	if !validUUID(publisherID) || amount <= 0 {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.CreatePayoutRequest(ctx, publisherID, amount)
}

func (s *TeacherService) CancelPayoutRequest(ctx context.Context, publisherID, requestID string) (*domain.TeacherWithdrawalRequest, error) {
	if !validUUID(publisherID) || !validUUID(requestID) {
		return nil, domain.ErrInvalidInput
	}
	return s.repository.CancelPayoutRequest(ctx, publisherID, requestID)
}

// Appeal memvalidasi bukti sanggah (data-URI gambar) lalu mengeksekusinya.
// Hanya guru dengan status rejected yang bisa mengajukan sanggah.
func (s *TeacherService) Appeal(ctx context.Context, userID string, input domain.TeacherAppealRequest) error {
	image := strings.TrimSpace(input.AppealImageDataURL)
	if !strings.HasPrefix(image, "data:image/") || len(image) > 6<<20 {
		return domain.ErrInvalidInput
	}
	return s.repository.Appeal(ctx, userID, image)
}

var _ domain.TeacherService = (*TeacherService)(nil)
