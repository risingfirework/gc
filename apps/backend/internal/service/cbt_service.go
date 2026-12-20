package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"tka/apps/backend/internal/domain"
)

const autoSubmitBatchSize = 500
const maxAnswerLength = 10000

// ScreenLockSeconds adalah durasi default layar kunci otomatis setiap siswa
// terdeteksi keluar aplikasi atau berpindah tab di tengah ujian CBT.
const ScreenLockSeconds = 5

// maxScreenLockSeconds membatasi durasi kunci yang bisa diatur pengawas agar
// kesalahan input tidak menahan siswa terlalu lama.
const maxScreenLockSeconds = 300

// maxLockEventLength membatasi panjang event lifecycle yang disimpan ke database.
const maxLockEventLength = 64

// lockSecondsFor menormalkan durasi kunci per ujian menjadi 1..300 detik.
// Nilai tidak wajar dikembalikan ke default.
func lockSecondsFor(value int) int {
	if value < 1 {
		return ScreenLockSeconds
	}
	if value > maxScreenLockSeconds {
		return maxScreenLockSeconds
	}
	return value
}

type CBTService struct {
	exams    domain.ExamRepository
	cache    domain.CBTRepository
	logger   *slog.Logger
	access   domain.ExamAccessRepository
	capacity domain.CBTCapacityRepository
	locks    domain.ExamScreenLockRepository
	now      func() time.Time
}

func (s *CBTService) WithCapacityRepository(capacity domain.CBTCapacityRepository) *CBTService {
	s.capacity = capacity
	return s
}

func NewCBTService(exams domain.ExamRepository, cache domain.CBTRepository, logger *slog.Logger, access ...domain.ExamAccessRepository) *CBTService {
	service := &CBTService{exams: exams, cache: cache, logger: logger, now: time.Now}
	if len(access) > 0 {
		service.access = access[0]
	}
	return service
}

// WithScreenLockRepository mengaktifkan penguncian layar untuk mode CBT.
// Tanpa repository ini ReportViolation selalu melaporkan Enforced false, sehingga
// bank soal mode sell dan deployment lama tetap berperilaku seperti semula.
func (s *CBTService) WithScreenLockRepository(locks domain.ExamScreenLockRepository) *CBTService {
	s.locks = locks
	return s
}

func (s *CBTService) LookupCBT(ctx context.Context, userID, token string) ([]domain.CBTLookupPackage, error) {
	provided := strings.ToUpper(strings.TrimSpace(token))
	if provided == "" {
		return nil, domain.ErrCBTTokenRequired
	}
	return s.exams.LookupCBTByToken(ctx, provided, userID)
}

func (s *CBTService) StartExam(ctx context.Context, userID, examID, token, deviceID string, schoolContext ...string) (*domain.ExamStartResponse, error) {
	if !validUUID(userID) || !validUUID(examID) {
		return nil, domain.ErrExamNotFound
	}
	exam, questions, err := s.exams.GetExamWithQuestions(ctx, examID)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	// Status paket/ujian dan jadwal adalah kontrol akses, bukan sekadar
	// metadata: tanpa ini siswa bisa membuka ujian sebelum/sesudah jadwal.
	if exam.Status != "active" || exam.PackageStatus != "active" {
		return nil, domain.ErrExamNotFound
	}
	if exam.StartDate != nil && now.Before(*exam.StartDate) {
		return nil, domain.ErrExamNotOpen
	}
	if exam.EndDate != nil && now.After(*exam.EndDate) {
		return nil, domain.ErrExamClosed
	}
	// Mode CBT cukup bermodal token rahasia: siswa langsung bisa mengerjakan
	// tanpa harus claim paket. Mode sell tetap wajib memiliki paket aktif.
	if s.access != nil && !strings.EqualFold(strings.TrimSpace(exam.PackageExamType), "cbt") {
		allowed, accessErr := s.access.HasActivePackage(ctx, userID, exam.PackageID, now)
		if accessErr != nil {
			return nil, accessErr
		}
		if !allowed {
			return nil, domain.ErrExamForbidden
		}
	}
	if len(schoolContext) > 0 {
		choice := strings.TrimSpace(schoolContext[0])
		if exam.PackageExamType != "cbt" {
			return nil, domain.ErrCBTSchoolInvalid
		}
		if choice != "personal" && choice != "resume" {
			parsed, err := uuid.Parse(choice)
			if err != nil {
				return nil, domain.ErrCBTSchoolInvalid
			}
			choice = parsed.String()
		}
		schoolContext = []string{choice}
	}
	var attempt *domain.UserExam
	var reserved bool
	if exam.PackageExamType == "cbt" {
		provided := strings.ToUpper(strings.TrimSpace(token))
		if provided == "" {
			return nil, domain.ErrCBTTokenRequired
		}
		if provided != exam.PackageCBTToken {
			return nil, domain.ErrCBTTokenInvalid
		}
		if len(schoolContext) > 0 {
			if err := s.exams.ValidateCBTSchoolContext(ctx, userID, examID, schoolContext[0], now); err != nil {
				return nil, err
			}
		}
		if s.capacity != nil {
			reserved, err = s.capacity.ReserveCBTStudentUsage(ctx, exam.PublisherID, userID, now)
			if err != nil {
				return nil, err
			}
		}
		attempt, err = s.exams.StartOrGetUserExam(ctx, userID, examID, now, schoolContext...)
		if err != nil {
			if reserved {
				if releaseErr := s.capacity.ReleaseCBTStudentUsage(ctx, exam.PublisherID, userID, now); releaseErr != nil {
					s.logger.Error("release cbt student usage", "error", releaseErr)
				}
			}
			return nil, err
		}
	} else {
		attempt, err = s.exams.StartOrGetUserExam(ctx, userID, examID, now, schoolContext...)
		if err != nil {
			return nil, err
		}
	}
	// Binding perangkat: attempt yang sudah dimulai di perangkat lain ditolak.
	if strings.TrimSpace(deviceID) != "" {
		if attempt.DeviceID != "" && attempt.DeviceID != deviceID {
			if reserved {
				_ = s.capacity.ReleaseCBTStudentUsage(ctx, exam.PublisherID, userID, now)
			}
			return nil, domain.ErrExamDeviceMismatch
		}
		if attempt.DeviceID == "" {
			_ = s.exams.SetUserExamDevice(ctx, attempt.ID, deviceID)
			attempt.DeviceID = deviceID
		}
	}
	if attempt.Status == "submitted" {
		if reserved {
			_ = s.capacity.ReleaseCBTStudentUsage(ctx, exam.PublisherID, userID, now)
		}
		return nil, domain.ErrExamAlreadySubmitted
	}
	expiresAt := attempt.StartedAt.Add(time.Duration(exam.DurationMinutes) * time.Minute).Add(time.Duration(attempt.PausedSeconds) * time.Second)
	paused := attempt.PausedAt != nil
	if !paused && !now.Before(expiresAt) {
		_, _ = s.SubmitExam(ctx, userID, attempt.ID)
		if reserved {
			_ = s.capacity.ReleaseCBTStudentUsage(ctx, exam.PublisherID, userID, now)
		}
		return nil, domain.ErrExamExpired
	}
	timer := domain.ExamTimer{UserExamID: attempt.ID, UserID: userID, ExamID: examID, StartedAt: attempt.StartedAt, ExpiresAt: expiresAt, PausedAt: attempt.PausedAt, PausedSeconds: attempt.PausedSeconds}
	if err := s.cache.SetTimer(ctx, timer); err != nil {
		s.logger.WarnContext(ctx, "Redis timer unavailable; using database fallback", "user_exam_id", attempt.ID, "error", err)
	}
	// Hidrasi jawaban tersimpan.
	answers := map[string]string{}
	if pgAnswers, dbErr := s.exams.GetPersistedAnswers(ctx, attempt.ID, userID); dbErr == nil {
		for q, a := range pgAnswers {
			answers[q] = a
		}
	}
	if cached, cErr := s.cache.GetAnswers(ctx, attempt.ID); cErr == nil {
		for q, a := range cached {
			answers[q] = a
		}
	}
	publicQuestions := applyDisplayShuffle(questions, s.userExamShuffle(ctx, attempt.ID))
	if exam.TotalQuestions > 0 && len(publicQuestions) > exam.TotalQuestions {
		s.logger.WarnContext(ctx, "exam question count exceeds total_questions", "exam_id", exam.ID, "total_questions", exam.TotalQuestions, "loaded", len(publicQuestions))
		publicQuestions = publicQuestions[:exam.TotalQuestions]
	}
	remaining := remainingSeconds(expiresAt, now)
	if paused && attempt.PausedAt != nil {
		remaining = remainingSeconds(expiresAt, *attempt.PausedAt)
	}
	return &domain.ExamStartResponse{
		UserExamID: attempt.ID, ExamID: exam.ID, Title: exam.Title, Status: attempt.Status,
		ServerTime: now, StartedAt: attempt.StartedAt, EndsAt: expiresAt,
		RemainingSeconds: remaining, DurationMinutes: exam.DurationMinutes,
		ExamType:          exam.PackageExamType,
		ScreenLockEnabled: s.screenLockEnforced(exam.PackageExamType, exam.ScreenLockEnabled),
		Paused:            paused,
		PausedAt:          attempt.PausedAt,
		Answers:           answers,
		Questions:         publicQuestions,
	}, nil
}

// screenLockEnforced menentukan apakah penguncian layar berlaku untuk mode bank
// soal. Hanya mode CBT yang dikunci dan hanya bila pengaturan ujian
// mengaktifkannya; mode sell dan mode lain tidak tersentuh.
func (s *CBTService) screenLockEnforced(examType string, enabled bool) bool {
	return s.locks != nil && enabled && strings.EqualFold(strings.TrimSpace(examType), "cbt")
}

// normalizeLockEvent memangkas dan membersihkan label lifecycle dari klien
// sebelum disimpan, karena kolomnya dibatasi 64 karakter.
func normalizeLockEvent(event string) string {
	event = strings.TrimSpace(event)
	event = strings.Map(func(r rune) rune {
		if r <= 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, event)
	if len(event) > maxLockEventLength {
		return event[:maxLockEventLength]
	}
	return event
}

// ReportViolation mencatat bahwa siswa keluar aplikasi atau berpindah tab di
// tengah ujian, lalu mengembalikan apakah layar harus dikunci. Pembulatan waktu
// memakai jam server supaya hitung mundur klien tidak bisa dimanipulasi.
func (s *CBTService) ReportViolation(ctx context.Context, userID, userExamID, event string) (*domain.ReportViolationResponse, error) {
	if !validUUID(userID) || !validUUID(userExamID) {
		return nil, domain.ErrUserExamNotFound
	}
	examType, enabled, seconds, err := s.attemptExamConfig(ctx, userID, userExamID)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	if !s.screenLockEnforced(examType, enabled) {
		return &domain.ReportViolationResponse{Enforced: false, ServerTime: now}, nil
	}
	lock, err := s.locks.UpsertExamScreenLock(ctx, userExamID, normalizeLockEvent(event), now, time.Duration(seconds)*time.Second)
	if err != nil {
		return nil, err
	}
	return lockResponse(lock, now, seconds), nil
}

// GetScreenLock mengembalikan status kunci terkini untuk polling klien, tanpa
// menambah penghitung pelanggaran.
func (s *CBTService) GetScreenLock(ctx context.Context, userID, userExamID string) (*domain.ReportViolationResponse, error) {
	if !validUUID(userID) || !validUUID(userExamID) {
		return nil, domain.ErrUserExamNotFound
	}
	examType, enabled, seconds, err := s.attemptExamConfig(ctx, userID, userExamID)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	if !s.screenLockEnforced(examType, enabled) {
		return &domain.ReportViolationResponse{Enforced: false, ServerTime: now}, nil
	}
	lock, err := s.locks.GetExamScreenLock(ctx, userExamID, now)
	if err != nil {
		return nil, err
	}
	if lock == nil {
		return &domain.ReportViolationResponse{Enforced: true, LockSeconds: seconds, ServerTime: now}, nil
	}
	return lockResponse(lock, now, seconds), nil
}

func lockResponse(lock *domain.ExamScreenLock, now time.Time, lockSeconds int) *domain.ReportViolationResponse {
	response := &domain.ReportViolationResponse{
		Enforced:       true,
		Locked:         lock.IsActiveAt(now),
		LockSeconds:    lockSeconds,
		ViolationCount: lock.ViolationCount,
		ServerTime:     now,
	}
	if response.Locked {
		until := lock.UnlockUntil.UTC()
		response.UnlockUntil = &until
	}
	return response
}

// attemptExamConfig memvalidasi kepemilikan attempt dan mengembalikan mode bank
// soal, status aktif blokir, dan durasi kunci induknya. Hanya attempt milik
// siswa sendiri yang bisa diproses.
func (s *CBTService) attemptExamConfig(ctx context.Context, userID, userExamID string) (string, bool, int, error) {
	attempt, exam, err := s.exams.GetUserExam(ctx, userExamID, userID)
	if err != nil {
		return "", false, 0, err
	}
	if attempt == nil || exam == nil {
		return "", false, 0, domain.ErrUserExamNotFound
	}
	return exam.PackageExamType, exam.ScreenLockEnabled, lockSecondsFor(exam.ScreenLockSeconds), nil
}

func (s *CBTService) ListPackageExams(ctx context.Context, userID, packageID string) ([]domain.ExamSummary, error) {
	if !validUUID(userID) || !validUUID(packageID) {
		return nil, domain.ErrExamForbidden
	}
	now := s.now().UTC()
	if s.access != nil {
		allowed, err := s.access.HasActivePackage(ctx, userID, packageID, now)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, domain.ErrExamForbidden
		}
	}
	return s.exams.ListExamsByPackage(ctx, userID, packageID)
}

func (s *CBTService) SyncAnswer(ctx context.Context, userID string, input domain.SyncAnswerRequest) (*domain.SyncAnswerResponse, error) {
	if !validUUID(userID) || !validUUID(input.ExamID) || !validUUID(input.QuestionID) {
		return nil, domain.ErrInvalidAnswer
	}
	input.SelectedOption = strings.TrimSpace(input.SelectedOption)
	if input.SelectedOption == "" || len(input.SelectedOption) > maxAnswerLength {
		return nil, domain.ErrInvalidAnswer
	}
	now := s.now().UTC()
	// Cek jeda.
	if t, err := s.cache.GetTimer(ctx, input.ExamID); err == nil && t != nil && t.UserID == userID && t.PausedAt != nil {
		return nil, domain.ErrExamPaused
	}
	remaining, err := s.cache.SaveAnswer(ctx, input.ExamID, userID, input.QuestionID, input.SelectedOption, now)
	if err == nil {
		return &domain.SyncAnswerResponse{Saved: true, SyncedAt: now, RemainingSeconds: int64(math.Ceil(remaining.Seconds()))}, nil
	}
	if errors.Is(err, domain.ErrExamForbidden) {
		return nil, err
	}
	if errors.Is(err, domain.ErrExamSubmissionInProgress) {
		return nil, err
	}
	if errors.Is(err, domain.ErrExamExpired) {
		_, _ = s.SubmitExam(ctx, userID, input.ExamID)
		return nil, domain.ErrExamExpired
	}

	// Redis disconnect or a missing timer degrades to a durable PostgreSQL write.
	attempt, exam, dbErr := s.exams.GetUserExam(ctx, input.ExamID, userID)
	if dbErr != nil {
		return nil, dbErr
	}
	if attempt.Status == "submitted" {
		return nil, domain.ErrExamAlreadySubmitted
	}
	if attempt.PausedAt != nil {
		return nil, domain.ErrExamPaused
	}
	expiresAt := attempt.StartedAt.Add(time.Duration(exam.DurationMinutes) * time.Minute).Add(time.Duration(attempt.PausedSeconds) * time.Second)
	if !now.Before(expiresAt) {
		_, _ = s.SubmitExam(ctx, userID, input.ExamID)
		return nil, domain.ErrExamExpired
	}
	if dbErr := s.exams.UpsertAnswerFallback(ctx, input.ExamID, userID, input.QuestionID, input.SelectedOption); dbErr != nil {
		return nil, dbErr
	}
	// Best effort restoration makes following answers fast again after Redis recovers.
	_ = s.cache.SetTimer(ctx, domain.ExamTimer{UserExamID: input.ExamID, UserID: userID, ExamID: exam.ID, StartedAt: attempt.StartedAt, ExpiresAt: expiresAt})
	s.logger.WarnContext(ctx, "answer saved through PostgreSQL fallback", "user_exam_id", input.ExamID, "redis_error", err)
	return &domain.SyncAnswerResponse{Saved: true, SyncedAt: now, RemainingSeconds: remainingSeconds(expiresAt, now)}, nil
}

func (s *CBTService) SubmitExam(ctx context.Context, userID, userExamID string) (*domain.SubmitExamResponse, error) {
	if !validUUID(userID) || !validUUID(userExamID) {
		return nil, domain.ErrUserExamNotFound
	}
	attempt, exam, err := s.exams.GetUserExam(ctx, userExamID, userID)
	if err != nil {
		return nil, err
	}
	if attempt.Status == "submitted" {
		if err := s.cache.DeleteState(ctx, userExamID); err != nil {
			s.logger.WarnContext(ctx, "failed to clean state for an existing submission", "user_exam_id", userExamID, "error", err)
		}
		s.grantPackageAccess(ctx, userID, exam.PackageID)
		return submitResponse(attempt, exam), nil
	}
	_, questions, err := s.exams.GetExamWithQuestions(ctx, exam.ID)
	if err != nil {
		return nil, err
	}

	answers, err := s.exams.GetPersistedAnswers(ctx, userExamID, userID)
	if err != nil {
		return nil, err
	}
	cachedAnswers, err := s.cache.LockAnswersForSubmit(ctx, userExamID, userID)
	if err != nil {
		if errors.Is(err, domain.ErrTimerNotFound) {
			// Timer Redis bisa hilang karena TTL/flush. Jawaban yang sudah
			// tersinkron ke PostgreSQL tetap final; jangan biarkan attempt
			// menggantung selamanya karena auto-submit terus gagal.
			s.logger.WarnContext(ctx, "exam timer missing; finalizing from persisted answers", "user_exam_id", userExamID)
			cachedAnswers = nil
		} else {
			// Do not finalize while potentially newer Redis answers are inaccessible.
			return nil, fmt.Errorf("read Redis answers before submit: %w", err)
		}
	}
	for questionID, selectedOption := range cachedAnswers {
		answers[questionID] = selectedOption
	}
	locked := true
	defer func() {
		if locked {
			s.releaseSubmitLock(ctx, userExamID, userID)
		}
	}()

	questionByID := make(map[string]domain.Question, len(questions))
	for _, question := range questions {
		questionByID[question.ID] = question
	}
	mapping := s.userExamShuffle(ctx, userExamID)
	batch := make([]domain.UserAnswer, 0, len(answers))
	normalizedAnswers := make(map[string]string, len(answers))
	for questionID, selectedOption := range answers {
		question, exists := questionByID[questionID]
		if !exists {
			continue
		}
		display := selectedOption
		if translated, ok := translateDisplayFrame(mapping, question, display); ok {
			display = translated
		}
		canonical, valid := canonicalAnswer(question.QuestionType, question.Options, question.CategoryLabels, display, false)
		if !valid {
			continue
		}
		if question.QuestionType == domain.QuestionTypeEssay {
			// Jawaban esai disimpan untuk dinilai manual dan tidak dihitung dalam skor otomatis.
			batch = append(batch, domain.UserAnswer{UserExamID: userExamID, QuestionID: questionID, SelectedOption: canonical, IsCorrect: false})
			continue
		}
		normalizedAnswers[questionID] = canonical
		correct := canonical == question.CorrectAnswer
		batch = append(batch, domain.UserAnswer{UserExamID: userExamID, QuestionID: questionID, SelectedOption: canonical, IsCorrect: correct})
	}
	score := CalculateExamScore(exam.ScoringMethod, questions, normalizedAnswers)
	finishedAt := s.now().UTC()
	finished, err := s.exams.SubmitUserExam(ctx, userExamID, userID, batch, score, finishedAt)
	if err != nil {
		return nil, err
	}
	locked = false
	if err := s.cache.DeleteState(ctx, userExamID); err != nil {
		// The database commit is authoritative. Redis keys are bounded by TTL and may be retried safely.
		s.logger.WarnContext(ctx, "submitted exam but failed to delete Redis state", "user_exam_id", userExamID, "error", err)
	}
	s.grantPackageAccess(ctx, userID, exam.PackageID)
	return submitResponse(finished, exam), nil
}

// grantPackageAccess memastikan paket yang baru diselesaikan muncul di "Paket
// belajar saya". Kegagalan di sini tidak boleh membatalkan submission yang
// sudah ter-commit, jadi hanya dicatat sebagai peringatan.
func (s *CBTService) grantPackageAccess(ctx context.Context, userID, packageID string) {
	if s.access == nil || strings.TrimSpace(packageID) == "" {
		return
	}
	if err := s.access.GrantPackage(ctx, userID, packageID, s.now().UTC()); err != nil {
		s.logger.WarnContext(ctx, "failed to grant package access after submit", "package_id", packageID, "error", err)
	}
}

func (s *CBTService) GetTimerStatus(ctx context.Context, userID, userExamID string) (*domain.ExamTimerStatus, error) {
	if !validUUID(userID) || !validUUID(userExamID) {
		return nil, domain.ErrUserExamNotFound
	}
	attempt, exam, err := s.exams.GetUserExam(ctx, userExamID, userID)
	if err != nil {
		return nil, err
	}
	if attempt.Status == "submitted" {
		return nil, domain.ErrExamAlreadySubmitted
	}
	now := s.now().UTC()
	expiresAt := attempt.StartedAt.Add(time.Duration(exam.DurationMinutes) * time.Minute).Add(time.Duration(attempt.PausedSeconds) * time.Second)
	paused := attempt.PausedAt != nil
	remaining := remainingSeconds(expiresAt, now)
	if paused && attempt.PausedAt != nil {
		remaining = remainingSeconds(expiresAt, *attempt.PausedAt)
	}
	// refresh timer cache
	_ = s.cache.SetTimer(ctx, domain.ExamTimer{UserExamID: attempt.ID, UserID: userID, ExamID: exam.ID, StartedAt: attempt.StartedAt, ExpiresAt: expiresAt, PausedAt: attempt.PausedAt, PausedSeconds: attempt.PausedSeconds})
	return &domain.ExamTimerStatus{UserExamID: userExamID, RemainingSeconds: remaining, Paused: paused, PausedAt: attempt.PausedAt, ServerTime: now, ExpiresAt: expiresAt}, nil
}

func (s *CBTService) PauseUserExam(ctx context.Context, userExamID string) error {
	if !validUUID(userExamID) {
		return domain.ErrUserExamNotFound
	}
	attempt, exam, err := s.exams.GetUserExamByID(ctx, userExamID)
	if err != nil {
		return err
	}
	if attempt.Status == "submitted" {
		return domain.ErrExamAlreadySubmitted
	}
	now := s.now().UTC()
	if err := s.exams.PauseUserExam(ctx, userExamID, now); err != nil {
		return err
	}
	// update cache
	expiresAt := attempt.StartedAt.Add(time.Duration(exam.DurationMinutes) * time.Minute).Add(time.Duration(attempt.PausedSeconds) * time.Second)
	pausedAt := now
	_ = s.cache.SetTimer(ctx, domain.ExamTimer{UserExamID: attempt.ID, UserID: attempt.UserID, ExamID: exam.ID, StartedAt: attempt.StartedAt, ExpiresAt: expiresAt, PausedAt: &pausedAt, PausedSeconds: attempt.PausedSeconds})
	return nil
}

func (s *CBTService) ResumeUserExam(ctx context.Context, userExamID string) error {
	if !validUUID(userExamID) {
		return domain.ErrUserExamNotFound
	}
	attempt, exam, err := s.exams.GetUserExamByID(ctx, userExamID)
	if err != nil {
		return err
	}
	if attempt.Status == "submitted" {
		return domain.ErrExamAlreadySubmitted
	}
	now := s.now().UTC()
	newPaused, err := s.exams.ResumeUserExam(ctx, userExamID, now)
	if err != nil {
		return err
	}
	expiresAt := attempt.StartedAt.Add(time.Duration(exam.DurationMinutes) * time.Minute).Add(time.Duration(newPaused) * time.Second)
	_ = s.cache.SetTimer(ctx, domain.ExamTimer{UserExamID: attempt.ID, UserID: attempt.UserID, ExamID: exam.ID, StartedAt: attempt.StartedAt, ExpiresAt: expiresAt, PausedSeconds: newPaused})
	return nil
}

func (s *CBTService) ResetUserExamDevice(ctx context.Context, userExamID string) error {
	if !validUUID(userExamID) {
		return domain.ErrUserExamNotFound
	}
	return s.exams.ClearUserExamDevice(ctx, userExamID)
}

func (s *CBTService) GetUserExamAnswers(ctx context.Context, userExamID, userID string) (map[string]string, error) {
	attempt, _, err := s.exams.GetUserExam(ctx, userExamID, userID)
	if err != nil {
		return nil, err
	}
	answers := map[string]string{}
	if pg, err := s.exams.GetPersistedAnswers(ctx, attempt.ID, userID); err == nil {
		for k, v := range pg {
			answers[k] = v
		}
	}
	if cached, err := s.cache.GetAnswers(ctx, attempt.ID); err == nil {
		for k, v := range cached {
			answers[k] = v
		}
	}
	return answers, nil
}

func (s *CBTService) AutoSubmitTask(ctx context.Context) error {
	items, err := s.exams.ListExpiredUserExams(ctx, autoSubmitBatchSize)
	if err != nil {
		return err
	}
	var failures []error
	for _, item := range items {
		if _, err := s.SubmitExam(ctx, item.UserID, item.UserExamID); err != nil {
			failures = append(failures, fmt.Errorf("auto-submit %s: %w", item.UserExamID, err))
		}
	}
	return errors.Join(failures...)
}

func submitResponse(attempt *domain.UserExam, exam *domain.Exam) *domain.SubmitExamResponse {
	response := &domain.SubmitExamResponse{UserExamID: attempt.ID, ExamID: attempt.ExamID, Status: attempt.Status, PassingScore: exam.PassingScore}
	if attempt.FinishedAt != nil {
		response.FinishedAt = *attempt.FinishedAt
	}
	if attempt.TotalScore != nil {
		response.TotalScore = *attempt.TotalScore
	}
	response.Passed = response.TotalScore >= response.PassingScore
	return response
}

func (s *CBTService) releaseSubmitLock(ctx context.Context, userExamID, userID string) {
	releaseCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	if err := s.cache.ReleaseSubmitLock(releaseCtx, userExamID, userID); err != nil {
		s.logger.WarnContext(releaseCtx, "failed to release Redis submit lock", "user_exam_id", userExamID, "error", err)
	}
}

// userExamShuffle mengambil permutasi attempt yang di-persistenkan untuk
// menyusun tampilan dan menerjemahkan jawaban peserta. Bila repository tidak
// menyediakannya atau gagal, urutan kanonis digunakan (perilaku lama).
func (s *CBTService) userExamShuffle(ctx context.Context, userExamID string) *domain.UserExamShuffle {
	shuffler, ok := s.exams.(domain.ExamShuffleRepository)
	if !ok {
		return &domain.UserExamShuffle{}
	}
	mapping, err := shuffler.EnsureUserExamShuffle(ctx, userExamID)
	if err != nil {
		s.logger.WarnContext(ctx, "shuffle mapping unavailable; using canonical order", "user_exam_id", userExamID, "error", err)
		return &domain.UserExamShuffle{}
	}
	return mapping
}

func validUUID(value string) bool { _, err := uuid.Parse(value); return err == nil }
func remainingSeconds(expiresAt, now time.Time) int64 {
	remaining := time.Until(expiresAt)
	if !now.IsZero() {
		remaining = expiresAt.Sub(now)
	}
	if remaining <= 0 {
		return 0
	}
	return int64(math.Ceil(remaining.Seconds()))
}

var _ domain.CBTService = (*CBTService)(nil)
