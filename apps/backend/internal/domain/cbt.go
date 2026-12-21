package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrExamNotFound             = errors.New("exam not found")
	ErrUserExamNotFound         = errors.New("user exam not found")
	ErrQuestionNotFound         = errors.New("question not found")
	ErrExamExpired              = errors.New("exam time has expired")
	ErrExamAlreadySubmitted     = errors.New("exam already submitted")
	ErrExamSubmissionInProgress = errors.New("exam submission is in progress")
	ErrExamStillRunning         = errors.New("exam is still running")
	ErrExamForbidden            = errors.New("exam does not belong to user")
	ErrExamNotOpen              = errors.New("ujian belum dibuka sesuai jadwal")
	ErrExamClosed               = errors.New("ujian sudah ditutup sesuai jadwal")
	ErrCBTTokenRequired         = errors.New("ujian CBT memerlukan kode rahasia (token)")
	ErrCBTTokenInvalid          = errors.New("kode rahasia (token) CBT salah")
	ErrCBTSchoolInvalid         = errors.New("sekolah tidak tersedia untuk siswa ini")
	ErrCBTSchoolMismatch        = errors.New("ujian yang sedang berlangsung sudah memiliki pilihan sekolah lain")
	ErrInvalidAnswer            = errors.New("invalid selected option")
	ErrTimerNotFound            = errors.New("exam timer not found")
	ErrPembahasanNotPublished   = errors.New("pembahasan belum dipublikasikan oleh penyelenggara")
	ErrScoreNotReleased         = errors.New("nilai ujian belum dirilis oleh penyelenggara")
	ErrScreenLockNotCBT         = errors.New("penguncian layar hanya berlaku untuk mode ujian CBT")
	ErrScreenLockNotLocked      = errors.New("layar siswa tidak sedang terkunci")
	ErrExamPaused               = errors.New("ujian sedang dijeda oleh pengawas")
	ErrExamDeviceMismatch       = errors.New("ujian sedang dibuka di perangkat lain")
	ErrDeviceConflict           = errors.New("akun sedang digunakan di perangkat lain")
	ErrAccountInExam            = errors.New("akun sedang digunakan di perangkat lain dan sedang mengerjakan ujian")
)

// Mode rilis nilai ujian CBT.
const (
	// ScoreReleaseAfterFinish merilis nilai begitu siswa selesai mengerjakan.
	ScoreReleaseAfterFinish = "after_finish"
	// ScoreReleaseWithPembahasan merilis nilai bersamaan pembahasan dipublikasikan.
	ScoreReleaseWithPembahasan = "with_pembahasan"
)

type SyncAnswerRequest struct {
	// ExamID is the active attempt ID (user_exams.id), retained as exam_id for the public API contract.
	ExamID         string `json:"exam_id"`
	QuestionID     string `json:"question_id"`
	SelectedOption string `json:"selected_option"`
}

type SyncAnswerResponse struct {
	Saved            bool      `json:"saved"`
	SyncedAt         time.Time `json:"synced_at"`
	RemainingSeconds int64     `json:"remaining_seconds"`
}

type SubmitExamRequest struct {
	// ClientFinishedAt is audit metadata only; server time remains authoritative.
	ClientFinishedAt *time.Time `json:"client_finished_at,omitempty"`
}

type SubmitExamResponse struct {
	UserExamID   string    `json:"user_exam_id"`
	ExamID       string    `json:"exam_id"`
	Status       string    `json:"status"`
	FinishedAt   time.Time `json:"finished_at"`
	TotalScore   float64   `json:"total_score"`
	PassingScore float64   `json:"passing_score"`
	Passed       bool      `json:"passed"`
}

type ExamTimer struct {
	UserExamID    string
	UserID        string
	ExamID        string
	StartedAt     time.Time
	ExpiresAt     time.Time
	PausedAt      *time.Time
	PausedSeconds int
}

type ExamTimerStatus struct {
	UserExamID       string     `json:"user_exam_id"`
	RemainingSeconds int64      `json:"remaining_seconds"`
	Paused           bool       `json:"paused"`
	PausedAt         *time.Time `json:"paused_at,omitempty"`
	ServerTime       time.Time  `json:"server_time"`
	ExpiresAt        time.Time  `json:"expires_at"`
}

type ExpiredUserExam struct {
	UserExamID string
	UserID     string
}

type CBTLookupExam struct {
	ExamID            string  `json:"exam_id"`
	Title             string  `json:"title"`
	DurationMinutes   int     `json:"duration_minutes"`
	TotalQuestions    int     `json:"total_questions"`
	PassingScore      float64 `json:"passing_score"`
	Submitted         bool    `json:"submitted"`
	PublishPembahasan bool    `json:"publish_pembahasan"`
	// ScoreRelease adalah mode rilis nilai: "after_finish" atau "with_pembahasan".
	ScoreRelease string `json:"score_release"`
	// ScoreReleased true berarti nilai total boleh ditampilkan ke siswa.
	ScoreReleased bool `json:"score_released"`
	// ReviewAvailable true berarti rincian/pembahasan boleh dibuka.
	ReviewAvailable bool   `json:"review_available"`
	UserExamID      string `json:"user_exam_id,omitempty"`
}

// CBTLookupPackage is the public result of a student searching a CBT token.
// It exposes the matching active CBT package and its active exams.
type CBTLookupPackage struct {
	ID      string          `json:"id"`
	Title   string          `json:"title"`
	Kode    string          `json:"kode"`
	Jenjang string          `json:"jenjang"`
	Price   float64         `json:"price"`
	Exams   []CBTLookupExam `json:"exams"`
}

// CBTPublishSetting adalah baris pengaturan publish pembahasan sebuah ujian
// CBT beserta jumlah siswa yang sudah mengerjakan (submitted).
type CBTPublishSetting struct {
	ExamID            string  `json:"exam_id"`
	PackageID         string  `json:"package_id"`
	PackageTitle      string  `json:"package_title"`
	PackageKode       string  `json:"package_kode"`
	Jenjang           string  `json:"jenjang"`
	ExamTitle         string  `json:"exam_title"`
	DurationMinutes   int     `json:"duration_minutes"`
	TotalQuestions    int     `json:"total_questions"`
	PassingScore      float64 `json:"passing_score"`
	PassingMode       string  `json:"passing_mode"`
	ShuffleQuestions  bool    `json:"shuffle_questions"`
	ShuffleOptions    bool    `json:"shuffle_options"`
	PublishPembahasan bool    `json:"publish_pembahasan"`
	ScoreRelease      string  `json:"score_release"`
	ScreenLockEnabled bool    `json:"screen_lock_enabled"`
	ScreenLockSeconds int     `json:"screen_lock_seconds"`
	Participated      int     `json:"participated"`
	PublisherEmail    string  `json:"publisher_email,omitempty"`
}

// CBTParticipant adalah satu siswa yang mengikuti ujian CBT, baik yang sedang
// mengerjakan (ongoing) maupun yang sudah menyelesaikan (submitted), ditampilkan
// pada daftar peserta ujian di Pengaturan CBT.
type CBTParticipant struct {
	UserExamID      string     `json:"user_exam_id"`
	UserID          string     `json:"user_id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	SchoolLevel     string     `json:"school_level"`
	Status          string     `json:"status"` // "ongoing" | "submitted"
	StartedAt       *time.Time `json:"started_at"`
	FinishedAt      *time.Time `json:"finished_at"`
	TotalQuestions  int        `json:"total_questions"`
	CurrentQuestion *int       `json:"current_question"` // 1-based, hanya untuk status "ongoing"
	TotalScore      float64    `json:"total_score"`
	PassingScore    float64    `json:"passing_score"`
	Passed          bool       `json:"passed"`
	// Status layar kunci; hanya terisi untuk mode CBT.
	ScreenLocked bool       `json:"screen_locked"`
	LockUntil    *time.Time `json:"lock_until,omitempty"`
	LockCount    int        `json:"lock_count"`
	LastLockAt   *time.Time `json:"last_lock_at,omitempty"`
}

// ExamScreenLock adalah status layar kunci untuk satu attempt ujian. Baris ini
// hanya ada untuk mode CBT: saat siswa terdeteksi keluar aplikasi/tab, klien
// mengunci layar selama ScreenLockSeconds dan guru/admin bisa melepasnya lebih
// awal lewat ReleaseExamScreenLock.
type ExamScreenLock struct {
	UserExamID string
	// Locked bernilai true selama masih terkunci, yaitu belum released dan
	// belum melewati UnlockUntil.
	Locked         bool
	ViolationCount int
	LockedAt       time.Time
	UnlockUntil    time.Time
	ReleasedAt     *time.Time
	LastEvent      string
}

// IsActiveAt melaporkan apakah kunci masih berlaku pada waktu tertentu.
func (l ExamScreenLock) IsActiveAt(now time.Time) bool {
	return l.ReleasedAt == nil && now.Before(l.UnlockUntil)
}

// ReportViolationRequest adalah laporan dari klien saat siswa keluar
// aplikasi/tab di tengah ujian CBT.
type ReportViolationRequest struct {
	// UserExamID adalah attempt aktif (user_exams.id).
	UserExamID string `json:"user_exam_id"`
	// Event adalah label lifecycle singkat, dipangkas server sebelum disimpan.
	Event string `json:"event"`
}

// ReportViolationResponse memberi tahu klien apakah layar harus dikunci,
// sudah dilepas guru, atau penguncian tidak berlaku untuk mode paket ini.
type ReportViolationResponse struct {
	// Locked true berarti klien harus menampilkan layar kunci.
	Locked bool `json:"locked"`
	// Enforced false untuk mode non-CBT agar klien tidak pernah mengunci.
	Enforced       bool       `json:"enforced"`
	UnlockUntil    *time.Time `json:"unlock_until,omitempty"`
	LockSeconds    int        `json:"lock_seconds"`
	ViolationCount int        `json:"violation_count"`
	ServerTime     time.Time  `json:"server_time"`
}

// ExamSummary is the public, student-facing exam card for an owned package.
// It includes the latest submitted attempt of the requesting user when present.
type ExamSummary struct {
	ID                string     `json:"id"`
	PackageID         string     `json:"package_id"`
	Title             string     `json:"title"`
	DurationMinutes   int        `json:"duration_minutes"`
	TotalQuestions    int        `json:"total_questions"`
	PassingScore      float64    `json:"passing_score"`
	ScoringMethod     string     `json:"scoring_method"`
	PublishPembahasan bool       `json:"publish_pembahasan"`
	ScoreRelease      string     `json:"score_release"`
	ScoreReleased     bool       `json:"score_released"`
	ReviewAvailable   bool       `json:"review_available"`
	ExamType          string     `json:"exam_type"`
	UserExamID        string     `json:"user_exam_id,omitempty"`
	TotalScore        *float64   `json:"total_score,omitempty"`
	FinishedAt        *time.Time `json:"finished_at,omitempty"`
}

type ExamRepository interface {
	GetExamWithQuestions(ctx context.Context, examID string) (*Exam, []Question, error)
	LookupCBTByToken(ctx context.Context, token, userID string) ([]CBTLookupPackage, error)
	ListExamsByPackage(ctx context.Context, userID, packageID string) ([]ExamSummary, error)
	ValidateCBTSchoolContext(ctx context.Context, userID, examID, schoolContext string, now time.Time) error
	StartOrGetUserExam(ctx context.Context, userID, examID string, startedAt time.Time, schoolContext ...string) (*UserExam, error)
	StartOrGetCBTUserExam(ctx context.Context, userID, examID, teacherID, deviceID string, durationMinutes int, startedAt time.Time, schoolContext ...string) (*UserExam, error)
	GetUserExam(ctx context.Context, userExamID, userID string) (*UserExam, *Exam, error)
	UpsertAnswerFallback(ctx context.Context, userExamID, userID, questionID, selectedOption string) error
	GetPersistedAnswers(ctx context.Context, userExamID, userID string) (map[string]string, error)
	SubmitUserExam(ctx context.Context, userExamID, userID string, answers []UserAnswer, score float64, finishedAt time.Time) (*UserExam, error)
	ListExpiredUserExams(ctx context.Context, limit int) ([]ExpiredUserExam, error)
	PauseUserExam(ctx context.Context, userExamID string, now time.Time) error
	ResumeUserExam(ctx context.Context, userExamID string, now time.Time) (int, error)
	SetUserExamDevice(ctx context.Context, userExamID, deviceID string) error
	ClearUserExamDevice(ctx context.Context, userExamID string) error
	GetUserExamByID(ctx context.Context, userExamID string) (*UserExam, *Exam, error)
	HasOngoingExam(ctx context.Context, userID string) (bool, error)
}

type ExamAccessRepository interface {
	HasActivePackage(ctx context.Context, userID, packageID string, now time.Time) (bool, error)
	// GrantPackage memberikan (atau memperpanjang) akses paket untuk pengguna.
	// Dipakai mode CBT agar attempt yang sudah selesai/timeout tetap muncul di
	// "Paket belajar saya" meski siswa tidak pernah melakukan claim.
	GrantPackage(ctx context.Context, userID, packageID string, now time.Time) error
}

// ExamShuffleRepository menyediakan permutasi acak soal/opsi yang stabil per
// attempt. Implementasi opsional: service memakainya bila tersedia, dan
// jatuh kembali ke urutan kanonis bila tidak.
type ExamShuffleRepository interface {
	EnsureUserExamShuffle(ctx context.Context, userExamID string) (*UserExamShuffle, error)
}

// ExamScreenLockRepository menyimpan dan membaca status layar kunci satu
// attempt ujian. Implementasi opsional: bila service tidak memilikinya,
// seluruh fitur penguncian dilewati dan ujian berjalan seperti biasa.
type ExamScreenLockRepository interface {
	// UpsertExamScreenLock merekam satu pelanggaran baru dan mengembalikan
	// status kunci terbaru setelah increment.
	UpsertExamScreenLock(ctx context.Context, userExamID, event string, now time.Time, lockFor time.Duration) (*ExamScreenLock, error)
	GetExamScreenLock(ctx context.Context, userExamID string, now time.Time) (*ExamScreenLock, error)
	// ReleaseExamScreenLock menandai kunci sudah dilepas guru/admin.
	ReleaseExamScreenLock(ctx context.Context, userExamID string, now time.Time) (*ExamScreenLock, error)
}

type CBTRepository interface {
	SetTimer(ctx context.Context, timer ExamTimer) error
	GetTimer(ctx context.Context, userExamID string) (*ExamTimer, error)
	SaveAnswer(ctx context.Context, userExamID, userID, questionID, selectedOption string, now time.Time) (time.Duration, error)
	LockAnswersForSubmit(ctx context.Context, userExamID, userID string) (map[string]string, error)
	ReleaseSubmitLock(ctx context.Context, userExamID, userID string) error
	DeleteState(ctx context.Context, userExamID string) error
	GetAnswers(ctx context.Context, userExamID string) (map[string]string, error)
}

type CBTService interface {
	LookupCBT(ctx context.Context, userID, token string) ([]CBTLookupPackage, error)
	StartExam(ctx context.Context, userID, examID, token, deviceID string, schoolContext ...string) (*ExamStartResponse, error)
	ListPackageExams(ctx context.Context, userID, packageID string) ([]ExamSummary, error)
	SyncAnswer(ctx context.Context, userID string, input SyncAnswerRequest) (*SyncAnswerResponse, error)
	SubmitExam(ctx context.Context, userID, userExamID string) (*SubmitExamResponse, error)
	AutoSubmitTask(ctx context.Context) error
	// ReportViolation mencatat siswa keluar aplikasi/tab dan mengembalikan
	// apakah layar harus dikunci. Enforced false bila mode bukan CBT.
	ReportViolation(ctx context.Context, userID, userExamID, event string) (*ReportViolationResponse, error)
	// GetScreenLock mengembalikan status kunci terkini untuk polling klien.
	GetScreenLock(ctx context.Context, userID, userExamID string) (*ReportViolationResponse, error)
	// GetTimerStatus mengembalikan sisa waktu dan status jeda untuk polling siswa.
	GetTimerStatus(ctx context.Context, userID, userExamID string) (*ExamTimerStatus, error)
	// PauseUserExam menjeda timer seorang peserta (dipanggil pengawas).
	PauseUserExam(ctx context.Context, userExamID string) error
	// ResumeUserExam melanjutkan timer seorang peserta yang dijeda.
	ResumeUserExam(ctx context.Context, userExamID string) error
	// ResetUserExamDevice menghapus binding perangkat sebuah attempt.
	ResetUserExamDevice(ctx context.Context, userExamID string) error
	// GetUserExamAnswers mengembalikan jawaban tersimpan (display frame).
	GetUserExamAnswers(ctx context.Context, userExamID, userID string) (map[string]string, error)
}
