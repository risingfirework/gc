//go:build integration

package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

// Integration test terhadap Postgres sungguhan.
// Cara menjalankan (butuh container tka-postgres, lihat docker-compose.yml):
//
//	go test -tags integration ./internal/repository/postgres/ -v
//
// Test membuat database throwaway `tka_integration_test`, menerapkan seluruh
// migrasi naik, lalu menjalankan skenario repository. Database di-drop ulang
// pada tiap run sehingga aman terhadap data development.

const (
	integrationDBName     = "tka_integration_test"
	defaultAdminURLPrefix = "postgres://tka:tka_local_password@127.0.0.1:55432/"
	defaultTestURLPrefix  = "postgres://tka:tka_local_password@127.0.0.1:55432/" + integrationDBName + "?sslmode=disable"
)

func waitForTestDatabase(t *testing.T) (adminConn *pgx.Conn, testURL string) {
	t.Helper()
	adminURL := os.Getenv("TKA_TEST_ADMIN_URL")
	if adminURL == "" {
		adminURL = defaultAdminURLPrefix + "postgres?sslmode=disable"
	}
	if os.Getenv("TKA_TEST_DATABASE_URL") != "" {
		testURL = os.Getenv("TKA_TEST_DATABASE_URL")
	} else {
		testURL = defaultTestURLPrefix
	}

	ctx := context.Background()
	config, err := pgx.ParseConfig(adminURL)
	if err != nil {
		t.Fatalf("parse admin url: %v", err)
	}
	config.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	conn, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		t.Fatalf("connect admin postgres: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close(ctx) })

	for _, stmt := range []string{
		"DROP DATABASE IF EXISTS " + integrationDBName + " WITH (FORCE)",
		"CREATE DATABASE " + integrationDBName,
	} {
		if _, err := conn.Exec(ctx, stmt); err != nil {
			t.Fatalf("reset integration database (%q): %v", stmt, err)
		}
	}
	return conn, testURL
}

func applyMigrations(t *testing.T, testURL string) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	config, err := pgx.ParseConfig(testURL)
	if err != nil {
		t.Fatalf("parse test url: %v", err)
	}
	config.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	conn, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		t.Fatalf("connect integration database: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close(ctx) })

	dir := os.Getenv("TKA_MIGRATIONS_DIR")
	if dir == "" {
		dir = "../../../db/migrations"
	}
	upPaths, err := filepath.Glob(filepath.Join(dir, "*.up.sql"))
	if err != nil {
		t.Fatalf("glob migrations: %v", err)
	}
	sort.Strings(upPaths)
	for _, path := range upPaths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read migration %s: %v", path, err)
		}
		if _, err := conn.Exec(ctx, string(raw)); err != nil {
			t.Fatalf("apply migration %s: %v", filepath.Base(path), err)
		}
	}

	pool, err := pgxpool.New(ctx, testURL)
	if err != nil {
		t.Fatalf("open test pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestIntegrationMigrateUpDownRoundTrip(t *testing.T) {
	_, testURL := waitForTestDatabase(t)
	pool := applyMigrations(t, testURL)
	ctx := context.Background()

	// Terapkan down lalu up lagi pada 000048 (index housekeeping) untuk
	// memastikan index benar-benar bisa dibalik.
	down, err := os.ReadFile(filepath.Join("../../../db/migrations/000048_index_housekeeping.down.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(down)); err != nil {
		t.Fatalf("apply 000048 down: %v", err)
	}
	assertIndexExists(t, ctx, pool, "package_views_package_idx", true)

	up, err := os.ReadFile(filepath.Join("../../../db/migrations/000048_index_housekeeping.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(up)); err != nil {
		t.Fatalf("re-apply 000048 up: %v", err)
	}
	assertIndexExists(t, ctx, pool, "package_views_package_idx", false)
	assertIndexExists(t, ctx, pool, "user_exams_submitted_rank_idx", true)
	assertIndexExists(t, ctx, pool, "users_school_level_idx", true)
	assertIndexExists(t, ctx, pool, "packages_exam_type_status_idx", true)
	assertIndexExists(t, ctx, pool, "notifications_unread_idx", true)
	assertIndexExists(t, ctx, pool, "idx_issued_documents_active_report_card", true)
}

func assertIndexExists(t *testing.T, ctx context.Context, pool *pgxpool.Pool, name string, want bool) {
	t.Helper()
	var exists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = $1)`, name).Scan(&exists); err != nil {
		t.Fatalf("query index %s: %v", name, err)
	}
	if exists != want {
		t.Fatalf("index %s existence = %v, want %v", name, exists, want)
	}
}

func TestIntegrationUserRepositorySmoke(t *testing.T) {
	_, testURL := waitForTestDatabase(t)
	pool := applyMigrations(t, testURL)
	ctx := context.Background()
	repos := &ExamRepository{db: pool}
	userRepo := &UserRepository{db: pool}

	user := &domain.User{Email: "Ngara.TKA@Example.COM", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := userRepo.Create(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if user.ID == "" {
		t.Fatal("create user did not return id")
	}

	// Login lookup case-insensitive memakai index LOWER(email).
	found, err := userRepo.FindByEmail(ctx, "ngara.tka@example.com")
	if err != nil {
		t.Fatalf("find by email: %v", err)
	}
	if found.ID != user.ID {
		t.Fatalf("find by email returned different user")
	}

	// Email duplikat di-tolak via index unik LOWER(email).
	dup := &domain.User{Email: strings.ToUpper(user.Email), PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := userRepo.Create(ctx, dup); !errors.Is(err, domain.ErrEmailAlreadyExists) {
		t.Fatalf("duplicate email error = %v, want ErrEmailAlreadyExists", err)
	}

	if repos == nil {
		t.Fatal("unreachable")
	}
}

func seedExamPackage(t *testing.T, ctx context.Context, pool *pgxpool.Pool) (packageID, examID string, questionIDs []string) {
	t.Helper()
	if err := pool.QueryRow(ctx, `INSERT INTO packages (title, description, price, validity_days, status, exam_type, jenjang) VALUES ('Paket TKA', '', 50000, 7, 'active', 'cbt', 'SMA') RETURNING id`).Scan(&packageID); err != nil {
		t.Fatalf("insert package: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO exams (package_id, title, duration_minutes, total_questions, passing_score, status) VALUES ($1, 'Tryout UTBK', 60, 2, 50, 'active') RETURNING id`, packageID).Scan(&examID); err != nil {
		t.Fatalf("insert exam: %v", err)
	}
	for i, answer := range []string{"A", "B"} {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO questions (exam_id, subject_name, content_text, question_type, presentation_type, options_json, correct_answer, score_weight, status) VALUES ($1, 'Matematika', $2, 'single_choice', 'single', $3, $4, 1, 'active') RETURNING id`,
			examID, fmt.Sprintf("Soal %d", i+1), `[{"key":"A","content":"satu"},{"key":"B","content":"dua"}]`, answer).Scan(&id); err != nil {
			t.Fatalf("insert question %d: %v", i, err)
		}
		questionIDs = append(questionIDs, id)
	}
	return packageID, examID, questionIDs
}

func TestIntegrationExamLifecycleAndShuffle(t *testing.T) {
	_, testURL := waitForTestDatabase(t)
	pool := applyMigrations(t, testURL)
	ctx := context.Background()

	repos := &ExamRepository{db: pool}
	userRepo := &UserRepository{db: pool}
	user := &domain.User{Email: "siswa@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := userRepo.Create(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	packageID, examID, questionIDs := seedExamPackage(t, ctx, pool)

	now := time.Now().UTC()

	// StartOrGetUserExam: attempt ongoing, idempotent pada okupansi yang sama.
	attempt, err := repos.StartOrGetUserExam(ctx, user.ID, examID, now)
	if err != nil {
		t.Fatalf("start exam: %v", err)
	}
	attemptAgain, err := repos.StartOrGetUserExam(ctx, user.ID, examID, now.Add(time.Second))
	if err != nil {
		t.Fatalf("restart same exam: %v", err)
	}
	if attempt.ID != attemptAgain.ID || attempt.Status != "ongoing" {
		t.Fatalf("same ongoing attempt expected, got %s vs %s", attempt.ID, attemptAgain.ID)
	}

	// Shuffle nonaktif -> tidak ada permutasi, dan kolom JSON tetap NULL.
	shuffle, err := repos.EnsureUserExamShuffle(ctx, attempt.ID)
	if err != nil {
		t.Fatalf("ensure shuffle off: %v", err)
	}
	if len(shuffle.QuestionOrder) != 0 || len(shuffle.OptionOrder) != 0 {
		t.Fatalf("shuffle must be empty when flags off: %+v", shuffle)
	}
	var storedJSON []byte
	if err := pool.QueryRow(ctx, `SELECT question_order_json FROM user_exams WHERE id = $1`, attempt.ID).Scan(&storedJSON); err != nil {
		t.Fatalf("read question_order_json: %v", err)
	}
	if storedJSON != nil {
		t.Fatalf("question_order_json must be NULL when shuffle is off")
	}

	// Aktifkan shuffle. Attempt yang sudah berjalan mempertahankan snapshot
	// nonaktif; attempt baru menghasilkan permutasi yang stabil.
	if _, err := pool.Exec(ctx, `UPDATE exams SET shuffle_questions = TRUE, shuffle_options = TRUE WHERE id = $1`, examID); err != nil {
		t.Fatalf("enable shuffle: %v", err)
	}
	unchanged, err := repos.EnsureUserExamShuffle(ctx, attempt.ID)
	if err != nil {
		t.Fatalf("ensure existing attempt remains unshuffled: %v", err)
	}
	if len(unchanged.QuestionOrder) != 0 || len(unchanged.OptionOrder) != 0 {
		t.Fatalf("existing attempt must retain its shuffle snapshot: %+v", unchanged)
	}
	secondUser := &domain.User{Email: "siswa-shuffle@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := userRepo.Create(ctx, secondUser); err != nil {
		t.Fatalf("create shuffled user: %v", err)
	}
	shuffledAttempt, err := repos.StartOrGetUserExam(ctx, secondUser.ID, examID, now)
	if err != nil {
		t.Fatalf("start shuffled exam: %v", err)
	}
	first, err := repos.EnsureUserExamShuffle(ctx, shuffledAttempt.ID)
	if err != nil {
		t.Fatalf("ensure shuffle on: %v", err)
	}
	second, err := repos.EnsureUserExamShuffle(ctx, shuffledAttempt.ID)
	if err != nil {
		t.Fatalf("ensure shuffle repeated: %v", err)
	}
	if !sameShuffle(first, second) {
		t.Fatalf("persisted shuffle changed between calls: %+v vs %+v", first, second)
	}
	if len(first.QuestionOrder) != len(questionIDs) {
		t.Fatalf("question order must cover all questions: %+v", first.QuestionOrder)
	}
	for _, id := range questionIDs {
		keys := first.OptionOrder[id]
		if len(keys) != 2 {
			t.Fatalf("option order for %s must cover all keys: %v", id, keys)
		}
		seen := map[string]bool{}
		for _, key := range keys {
			if key != "A" && key != "B" {
				t.Fatalf("unexpected option key %q", key)
			}
			seen[key] = true
		}
		if !seen["A"] || !seen["B"] {
			t.Fatalf("option order for %s missing key: %v", id, keys)
		}
	}
	if err := pool.QueryRow(ctx, `SELECT question_order_json FROM user_exams WHERE id = $1`, shuffledAttempt.ID).Scan(&storedJSON); err != nil {
		t.Fatalf("re-read question_order_json: %v", err)
	}
	if storedJSON == nil {
		t.Fatal("question_order_json must be persisted when shuffle is on")
	}

	// GetUserExam melengkapi data exam; GetExamWithQuestions mengembalikan soal.
	gotAttempt, exam, err := repos.GetUserExam(ctx, attempt.ID, user.ID)
	if err != nil {
		t.Fatalf("get user exam: %v", err)
	}
	if gotAttempt.ID != attempt.ID || exam.ID != examID {
		t.Fatalf("get user exam mismatch: %+v %+v", gotAttempt, exam)
	}
	// device_id belum di-set pada attempt baru; scan harus menerima NULL.
	if gotAttempt.DeviceID != "" {
		t.Fatalf("device_id = %q, want empty for unset device", gotAttempt.DeviceID)
	}
	if exam.PackageExamType != "cbt" {
		t.Fatalf("GetUserExam must load package exam_type, got %q", exam.PackageExamType)
	}
	_, questions, err := repos.GetExamWithQuestions(ctx, examID)
	if err != nil {
		t.Fatalf("get exam with questions: %v", err)
	}
	if len(questions) != 2 {
		t.Fatalf("questions = %d, want 2", len(questions))
	}

	// Submit: satu attempt submitted, idempotent, lalu attempt baru bisa dibuat.
	answers := []domain.UserAnswer{
		{UserExamID: attempt.ID, QuestionID: questionIDs[0], SelectedOption: "A", IsCorrect: true},
		{UserExamID: attempt.ID, QuestionID: questionIDs[1], SelectedOption: "B", IsCorrect: true},
	}
	submitted, err := repos.SubmitUserExam(ctx, attempt.ID, user.ID, answers, 100, now.Add(30*time.Minute))
	if err != nil {
		t.Fatalf("submit exam: %v", err)
	}
	if submitted.Status != "submitted" || submitted.TotalScore == nil || *submitted.TotalScore != 100 {
		t.Fatalf("submitted attempt mismatch: %+v", submitted)
	}
	if _, err := repos.SubmitUserExam(ctx, attempt.ID, user.ID, answers, 100, now.Add(31*time.Minute)); err != nil {
		t.Fatalf("resubmit must be idempotent: %v", err)
	}
	nextAttempt, err := repos.StartOrGetUserExam(ctx, user.ID, examID, now.Add(time.Hour))
	if err != nil {
		t.Fatalf("start new attempt after submit: %v", err)
	}
	if nextAttempt.ID == attempt.ID {
		t.Fatal("new attempt must be distinct from the submitted one")
	}

	// Access: lisensi aktif -> HasActivePackage true, expired -> false.
	if err := pool.QueryRow(ctx, `INSERT INTO user_packages (user_id, package_id, expired_at, status) VALUES ($1, $2, $3, 'active') ON CONFLICT (user_id, package_id) DO UPDATE SET expired_at = EXCLUDED.expired_at, status = 'active'`,
		user.ID, packageID, now.Add(7*24*time.Hour)).Scan(); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("grant package: %v", err)
	}
	active, err := repos.HasActivePackage(ctx, user.ID, packageID, now)
	if err != nil {
		t.Fatalf("has active package: %v", err)
	}
	if !active {
		t.Fatal("HasActivePackage must be true before expiry")
	}
}

func TestIntegrationExamScreenLockSettings(t *testing.T) {
	_, testURL := waitForTestDatabase(t)
	pool := applyMigrations(t, testURL)
	ctx := context.Background()

	exams := &ExamRepository{db: pool}
	users := &UserRepository{db: pool}
	admin := &AdminRepository{db: pool}

	_, examID, _ := seedExamPackage(t, ctx, pool)

	// Default dari migrasi 000053: aktif dengan durasi 5 detik.
	defaults, err := admin.getCBTPublishSetting(ctx, examID)
	if err != nil {
		t.Fatalf("read default cbt setting: %v", err)
	}
	if !defaults.ScreenLockEnabled || defaults.ScreenLockSeconds != 5 {
		t.Fatalf("default screen lock = %v/%d, want true/5", defaults.ScreenLockEnabled, defaults.ScreenLockSeconds)
	}

	updated, err := admin.SetExamScreenLock(ctx, examID, false, 12)
	if err != nil {
		t.Fatalf("set exam screen lock: %v", err)
	}
	if updated.ScreenLockEnabled || updated.ScreenLockSeconds != 12 {
		t.Fatalf("updated screen lock = %v/%d, want false/12", updated.ScreenLockEnabled, updated.ScreenLockSeconds)
	}

	// GetUserExam harus ikut memuat pengaturan blokir agar service CBT
	// mengunci sesuai konfigurasi ujian.
	user := &domain.User{Email: "lock@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := users.Create(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	now := time.Now().UTC()
	attempt, err := exams.StartOrGetUserExam(ctx, user.ID, examID, now)
	if err != nil {
		t.Fatalf("start exam: %v", err)
	}
	_, loaded, err := exams.GetUserExam(ctx, attempt.ID, user.ID)
	if err != nil {
		t.Fatalf("get user exam: %v", err)
	}
	if loaded.ScreenLockEnabled || loaded.ScreenLockSeconds != 12 {
		t.Fatalf("GetUserExam screen lock = %v/%d, want false/12", loaded.ScreenLockEnabled, loaded.ScreenLockSeconds)
	}

	// Reset menghapus catatan pelanggaran sehingga status kembali normal.
	if _, err := pool.Exec(ctx, `INSERT INTO user_exam_screen_locks (user_exam_id, violation_count, locked_at, unlock_until) VALUES ($1, 3, $2, $3)`, attempt.ID, now, now.Add(30*time.Second)); err != nil {
		t.Fatalf("seed screen lock: %v", err)
	}
	if err := admin.ResetParticipantScreenLock(ctx, examID, attempt.ID); err != nil {
		t.Fatalf("reset participant screen lock: %v", err)
	}
	var remaining int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM user_exam_screen_locks WHERE user_exam_id = $1`, attempt.ID).Scan(&remaining); err != nil {
		t.Fatalf("count screen locks: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("screen lock rows after reset = %d, want 0", remaining)
	}

	// Operasi idempoten saat attempt tanpa catatan pelanggaran.
	if err := admin.ResetParticipantScreenLock(ctx, examID, attempt.ID); err != nil {
		t.Fatalf("reset is expected to be idempotent: %v", err)
	}
}

func TestIntegrationExamScoreReleaseSettings(t *testing.T) {
	_, testURL := waitForTestDatabase(t)
	pool := applyMigrations(t, testURL)
	ctx := context.Background()

	exams := &ExamRepository{db: pool}
	users := &UserRepository{db: pool}
	admin := &AdminRepository{db: pool}
	analytics := NewAnalyticsRepository(pool)

	_, examID, _ := seedExamPackage(t, ctx, pool)

	// Default dari migrasi 000054: nilai dirilis setelah siswa selesai.
	defaults, err := admin.getCBTPublishSetting(ctx, examID)
	if err != nil {
		t.Fatalf("read default cbt setting: %v", err)
	}
	if defaults.ScoreRelease != domain.ScoreReleaseAfterFinish {
		t.Fatalf("default score_release = %q, want %q", defaults.ScoreRelease, domain.ScoreReleaseAfterFinish)
	}

	updated, err := admin.SetExamScoreRelease(ctx, examID, domain.ScoreReleaseWithPembahasan)
	if err != nil {
		t.Fatalf("set exam score release: %v", err)
	}
	if updated.ScoreRelease != domain.ScoreReleaseWithPembahasan {
		t.Fatalf("updated score_release = %q, want %q", updated.ScoreRelease, domain.ScoreReleaseWithPembahasan)
	}

	user := &domain.User{Email: "hasil@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := users.Create(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	now := time.Now().UTC()
	attempt, err := exams.StartOrGetUserExam(ctx, user.ID, examID, now)
	if err != nil {
		t.Fatalf("start exam: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE user_exams SET status = 'submitted', total_score = 50, finished_at = $2 WHERE id = $1`, attempt.ID, now); err != nil {
		t.Fatalf("submit attempt: %v", err)
	}

	// score_release=with_pembahasan dan pembahasan belum dipublikasikan ->
	// nilai belum boleh dirilis.
	if _, err := analytics.GetExamResult(ctx, user.ID, attempt.ID); !errors.Is(err, domain.ErrScoreNotReleased) {
		t.Fatalf("err = %v, want ErrScoreNotReleased", err)
	}

	// Publish pembahasan -> nilai dan analitik tersedia.
	if _, err := admin.SetExamPublishPembahasan(ctx, examID, true); err != nil {
		t.Fatalf("publish pembahasan: %v", err)
	}
	withReview, err := analytics.GetExamResult(ctx, user.ID, attempt.ID)
	if err != nil {
		t.Fatalf("get exam result with pembahasan: %v", err)
	}
	if !withReview.ReviewAvailable || len(withReview.Review) != 2 {
		t.Fatalf("review_available=%v review=%d, want true/2", withReview.ReviewAvailable, len(withReview.Review))
	}

	// score_release=after_finish tanpa pembahasan -> nilai tersedia, analitik
	// kosong dan ditandai belum tersedia.
	if _, err := admin.SetExamPublishPembahasan(ctx, examID, false); err != nil {
		t.Fatalf("unpublish pembahasan: %v", err)
	}
	if _, err := admin.SetExamScoreRelease(ctx, examID, domain.ScoreReleaseAfterFinish); err != nil {
		t.Fatalf("set score release after_finish: %v", err)
	}
	scoreOnly, err := analytics.GetExamResult(ctx, user.ID, attempt.ID)
	if err != nil {
		t.Fatalf("get exam result score only: %v", err)
	}
	if scoreOnly.ReviewAvailable {
		t.Fatal("review_available harus false saat pembahasan belum dipublikasikan")
	}
	if len(scoreOnly.Review) != 0 {
		t.Fatalf("review = %d, want 0 saat pembahasan belum dipublikasikan", len(scoreOnly.Review))
	}
	if scoreOnly.TotalScore != 50 {
		t.Fatalf("total_score = %v, want 50", scoreOnly.TotalScore)
	}
	if len(scoreOnly.Subjects) != 1 {
		t.Fatalf("subjects = %d, want 1", len(scoreOnly.Subjects))
	}
}

func TestIntegrationSchoolRelationsAreTenantScoped(t *testing.T) {
	_, testURL := waitForTestDatabase(t)
	pool := applyMigrations(t, testURL)
	ctx := context.Background()

	var schoolIDs [2]string
	for i := range schoolIDs {
		err := pool.QueryRow(ctx, `INSERT INTO schools (name) VALUES ($1) RETURNING id`, fmt.Sprintf("Tenant %d", i+1)).Scan(&schoolIDs[i])
		if err != nil {
			t.Fatalf("create school %d: %v", i+1, err)
		}
	}

	var yearIDs [2]string
	var classIDs [2]string
	var subjectIDs [2]string
	for i := range schoolIDs {
		err := pool.QueryRow(ctx, `
			INSERT INTO academic_years (school_id, name, starts_on, ends_on)
			VALUES ($1, '2026/2027', '2026-07-01', '2027-06-30')
			RETURNING id
		`, schoolIDs[i]).Scan(&yearIDs[i])
		if err != nil {
			t.Fatalf("create academic year %d: %v", i+1, err)
		}
		err = pool.QueryRow(ctx, `
			INSERT INTO school_classes (school_id, academic_year_id, name, grade_level)
			VALUES ($1, $2, 'Class A', 'SMA')
			RETURNING id
		`, schoolIDs[i], yearIDs[i]).Scan(&classIDs[i])
		if err != nil {
			t.Fatalf("create class %d: %v", i+1, err)
		}
		err = pool.QueryRow(ctx, `
			INSERT INTO school_subjects (school_id, code, name)
			VALUES ($1, 'MATH', 'Matematika')
			RETURNING id
		`, schoolIDs[i]).Scan(&subjectIDs[i])
		if err != nil {
			t.Fatalf("create subject %d: %v", i+1, err)
		}
	}

	var periodID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO report_periods (school_id, academic_year_id, name, semester)
		VALUES ($1, $2, 'Semester Ganjil', 'ganjil')
		RETURNING id
	`, schoolIDs[0], yearIDs[0]).Scan(&periodID); err != nil {
		t.Fatalf("create report period: %v", err)
	}

	var userID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, role, school_level)
		VALUES ('tenant-isolation@example.com', 'hash', 'student', 'SMA')
		RETURNING id
	`).Scan(&userID); err != nil {
		t.Fatalf("create user: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO class_subject_teachers (school_id, class_id, subject_id, teacher_user_id)
		VALUES ($1, $2, $3, $4)
	`, schoolIDs[0], classIDs[0], subjectIDs[0], userID); err != nil {
		t.Fatalf("create same-school subject assignment: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO class_students (school_id, class_id, student_user_id)
		VALUES ($1, $2, $3)
	`, schoolIDs[0], classIDs[0], userID); err != nil {
		t.Fatalf("create same-school student assignment: %v", err)
	}

	expectForeignKeyViolation := func(label, query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err == nil {
			t.Fatalf("%s unexpectedly accepted a cross-school relationship", label)
		} else {
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
				t.Fatalf("%s error = %v, want foreign key violation", label, err)
			}
		}
	}

	expectForeignKeyViolation("class and academic year", `
		INSERT INTO school_classes (school_id, academic_year_id, name, grade_level)
		VALUES ($1, $2, 'Foreign year', 'SMA')
	`, schoolIDs[0], yearIDs[1])
	expectForeignKeyViolation("report period and academic year", `
		INSERT INTO report_periods (school_id, academic_year_id, name, semester)
		VALUES ($1, $2, 'Foreign year', 'ganjil')
	`, schoolIDs[0], yearIDs[1])
	expectForeignKeyViolation("class and subject assignment", `
		INSERT INTO class_subject_teachers (school_id, class_id, subject_id, teacher_user_id)
		VALUES ($1, $2, $3, $4)
	`, schoolIDs[0], classIDs[0], subjectIDs[1], userID)
	expectForeignKeyViolation("student and class assignment", `
		INSERT INTO class_students (school_id, class_id, student_user_id)
		VALUES ($1, $2, $3)
	`, schoolIDs[0], classIDs[1], userID)

	for _, migration := range []struct {
		name string
		file string
	}{
		{name: "down", file: "000079_school_tenant_integrity.down.sql"},
		{name: "up", file: "000079_school_tenant_integrity.up.sql"},
	} {
		raw, err := os.ReadFile(filepath.Join("../../../db/migrations", migration.file))
		if err != nil {
			t.Fatalf("read migration %s: %v", migration.name, err)
		}
		if _, err := pool.Exec(ctx, string(raw)); err != nil {
			t.Fatalf("apply migration %s: %v", migration.name, err)
		}
	}
}

func TestIntegrationSchoolAuditLogsAreTenantScoped(t *testing.T) {
	_, testURL := waitForTestDatabase(t)
	pool := applyMigrations(t, testURL)
	ctx := context.Background()

	users := &UserRepository{db: pool}
	createUser := func(email string) *domain.User {
		t.Helper()
		user := &domain.User{Email: email, PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
		if err := users.Create(ctx, user); err != nil {
			t.Fatalf("create user %s: %v", email, err)
		}
		return user
	}
	operatorA := createUser("audit-operator-a@example.com")
	operatorB := createUser("audit-operator-b@example.com")
	member := createUser("audit-member@example.com")

	schools := NewSchoolRepository(pool)
	schoolA, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Audit School A"}, operatorA.ID)
	if err != nil {
		t.Fatalf("create school A: %v", err)
	}
	schoolB, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Audit School B"}, operatorB.ID)
	if err != nil {
		t.Fatalf("create school B: %v", err)
	}
	if _, err := schools.AddMember(ctx, operatorA.ID, schoolA.ID, domain.AddSchoolMemberRequest{
		UserID: member.ID,
		Role:   domain.SchoolRoleTeacher,
	}); err != nil {
		t.Fatalf("add school member: %v", err)
	}

	entries, err := schools.ListAuditLogs(ctx, operatorA.ID, schoolA.ID, 10)
	if err != nil {
		t.Fatalf("list school audit logs: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("school A audit log count = %d, want 2", len(entries))
	}
	actions := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if entry.SchoolID != schoolA.ID {
			t.Fatalf("audit log school_id = %q, want %q", entry.SchoolID, schoolA.ID)
		}
		actions[entry.Action] = true
	}
	if !actions["school_created"] || !actions["school_member_added"] {
		t.Fatalf("school A audit actions = %v, want school_created and school_member_added", actions)
	}

	if _, err := schools.ListAuditLogs(ctx, operatorB.ID, schoolA.ID, 10); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("cross-school audit access error = %v, want ErrSchoolAccessDenied", err)
	}

	globalEntries, err := (&AdminRepository{db: pool}).ListAuditLogs(ctx, 10)
	if err != nil {
		t.Fatalf("list global audit logs: %v", err)
	}
	globalSchoolEntries := 0
	for _, entry := range globalEntries {
		if entry.SchoolID == schoolA.ID || entry.SchoolID == schoolB.ID {
			globalSchoolEntries++
		}
	}
	if globalSchoolEntries != 3 {
		t.Fatalf("global school audit log count = %d, want 3", globalSchoolEntries)
	}

	for _, migration := range []struct {
		name string
		file string
	}{
		{name: "down", file: "000080_school_audit_scope.down.sql"},
		{name: "up", file: "000080_school_audit_scope.up.sql"},
	} {
		raw, err := os.ReadFile(filepath.Join("../../../db/migrations", migration.file))
		if err != nil {
			t.Fatalf("read migration %s: %v", migration.name, err)
		}
		if _, err := pool.Exec(ctx, string(raw)); err != nil {
			t.Fatalf("apply migration %s: %v", migration.name, err)
		}
	}
}

func TestIntegrationSchoolImportsPreserveSharedProfiles(t *testing.T) {
	_, testURL := waitForTestDatabase(t)
	pool := applyMigrations(t, testURL)
	ctx := context.Background()

	users := &UserRepository{db: pool}
	createUser := func(email, name, role, schoolLevel, phone string) *domain.User {
		t.Helper()
		user := &domain.User{
			Email: email, Name: name, Role: role, SchoolLevel: schoolLevel,
			Phone: phone, PasswordHash: "hash",
		}
		if err := users.Create(ctx, user); err != nil {
			t.Fatalf("create user %s: %v", email, err)
		}
		return user
	}
	operatorA := createUser("import-operator-a@example.com", "Operator A", "student", "SMA", "")
	operatorB := createUser("import-operator-b@example.com", "Operator B", "student", "SMA", "")
	existingTeacher := createUser("existing-teacher@example.com", "", "student", "SMP", "")
	existingStudent := createUser("existing-student@example.com", "", "teacher", "SMP", "")
	emailConflict := createUser("1234567891@student.siap.local", "Email Conflict", "student", "SMP", "")
	nisnConflict := createUser("different-student@example.com", "NISN Conflict", "student", "SMP", "")
	if _, err := pool.Exec(ctx, `
		UPDATE users SET name = 'Original Teacher', phone = '0811111111', school_level = 'SMP'
		WHERE id = $1
	`, existingTeacher.ID); err != nil {
		t.Fatalf("set existing teacher profile: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE users SET name = 'Original Student', phone = '0822222222', school_level = 'SMP', nisn = '1234567890'
		WHERE id = $1
	`, existingStudent.ID); err != nil {
		t.Fatalf("set existing student profile: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE users SET nisn = '1234567891' WHERE id = $1`, nisnConflict.ID); err != nil {
		t.Fatalf("set conflicting NISN: %v", err)
	}

	schools := NewSchoolRepository(pool)
	schoolA, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Import School A"}, operatorA.ID)
	if err != nil {
		t.Fatalf("create school A: %v", err)
	}
	schoolB, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Import School B"}, operatorB.ID)
	if err != nil {
		t.Fatalf("create school B: %v", err)
	}

	teacherRecord := domain.TeacherImportRecord{
		Row: 2, Name: "Imported Teacher", Email: existingTeacher.Email, Phone: "0899999999",
	}
	result, err := schools.ImportTeachers(ctx, operatorA.ID, schoolA.ID, "SMA", []domain.TeacherImportRecord{teacherRecord})
	if err != nil {
		t.Fatalf("import teacher into school A: %v", err)
	}
	if result.Imported != 1 || result.Skipped != 0 {
		t.Fatalf("school A teacher import result = %+v, want imported=1 skipped=0", result)
	}
	result, err = schools.ImportTeachers(ctx, operatorA.ID, schoolA.ID, "SMA", []domain.TeacherImportRecord{teacherRecord})
	if err != nil {
		t.Fatalf("repeat teacher import into school A: %v", err)
	}
	if result.Imported != 0 || result.Skipped != 1 {
		t.Fatalf("repeat teacher import result = %+v, want imported=0 skipped=1", result)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE school_memberships SET status = 'suspended'
		WHERE school_id = $1 AND user_id = $2 AND role = 'teacher'
	`, schoolA.ID, existingTeacher.ID); err != nil {
		t.Fatalf("suspend teacher membership: %v", err)
	}
	result, err = schools.ImportTeachers(ctx, operatorA.ID, schoolA.ID, "SMA", []domain.TeacherImportRecord{teacherRecord})
	if err != nil {
		t.Fatalf("import suspended teacher membership: %v", err)
	}
	if result.Imported != 0 || result.Skipped != 1 {
		t.Fatalf("suspended teacher import result = %+v, want imported=0 skipped=1", result)
	}
	result, err = schools.ImportTeachers(ctx, operatorB.ID, schoolB.ID, "SMA", []domain.TeacherImportRecord{teacherRecord})
	if err != nil {
		t.Fatalf("link teacher to school B: %v", err)
	}
	if result.Imported != 1 || result.Skipped != 0 {
		t.Fatalf("school B teacher import result = %+v, want imported=1 skipped=0", result)
	}
	if _, err := schools.ImportTeachers(ctx, operatorB.ID, schoolA.ID, "SMA", []domain.TeacherImportRecord{teacherRecord}); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("unauthorized teacher import error = %v, want ErrSchoolAccessDenied", err)
	}

	result, err = schools.ImportStudents(ctx, operatorA.ID, schoolA.ID, "SMA", []domain.StudentImportRecord{{
		Row: 2, Name: "Imported Student", NISN: "1234567890",
	}})
	if err != nil {
		t.Fatalf("link student by NISN: %v", err)
	}
	if result.Imported != 1 || result.Skipped != 0 {
		t.Fatalf("student import result = %+v, want imported=1 skipped=0", result)
	}
	if _, err := schools.ImportStudents(ctx, operatorA.ID, schoolA.ID, "SMA", []domain.StudentImportRecord{{
		Row: 3, Name: "Conflicting Student", NISN: "1234567891",
	}}); !errors.Is(err, domain.ErrImportIdentityConflict) {
		t.Fatalf("conflicting student import error = %v, want ErrImportIdentityConflict", err)
	}
	var conflictMemberships int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM school_memberships
		WHERE school_id = $1 AND user_id IN ($2, $3)
	`, schoolA.ID, emailConflict.ID, nisnConflict.ID).Scan(&conflictMemberships); err != nil {
		t.Fatalf("count conflicting memberships: %v", err)
	}
	if conflictMemberships != 0 {
		t.Fatalf("conflicting import created %d memberships, want 0", conflictMemberships)
	}

	var teacherName, teacherPhone, teacherRole, teacherLevel string
	if err := pool.QueryRow(ctx, `
		SELECT name, phone, role, school_level FROM users WHERE id = $1
	`, existingTeacher.ID).Scan(&teacherName, &teacherPhone, &teacherRole, &teacherLevel); err != nil {
		t.Fatalf("read existing teacher profile: %v", err)
	}
	if teacherName != "Original Teacher" || teacherPhone != "0811111111" || teacherRole != "student" || teacherLevel != "SMP" {
		t.Fatalf("existing teacher profile changed: name=%q phone=%q role=%q level=%q", teacherName, teacherPhone, teacherRole, teacherLevel)
	}
	var studentName, studentEmail, studentRole, studentLevel, studentNISN string
	if err := pool.QueryRow(ctx, `
		SELECT name, email, role, school_level, nisn FROM users WHERE id = $1
	`, existingStudent.ID).Scan(&studentName, &studentEmail, &studentRole, &studentLevel, &studentNISN); err != nil {
		t.Fatalf("read existing student profile: %v", err)
	}
	if studentName != "Original Student" || studentEmail != existingStudent.Email || studentRole != "teacher" || studentLevel != "SMP" || studentNISN != "1234567890" {
		t.Fatalf("existing student profile changed: name=%q email=%q role=%q level=%q NISN=%q", studentName, studentEmail, studentRole, studentLevel, studentNISN)
	}

	var teacherStatus, studentStatus string
	if err := pool.QueryRow(ctx, `
		SELECT status FROM school_memberships WHERE school_id = $1 AND user_id = $2 AND role = 'teacher'
	`, schoolA.ID, existingTeacher.ID).Scan(&teacherStatus); err != nil {
		t.Fatalf("read suspended teacher membership: %v", err)
	}
	if teacherStatus != "suspended" {
		t.Fatalf("reimport changed suspended membership status to %q", teacherStatus)
	}
	if err := pool.QueryRow(ctx, `
		SELECT status FROM school_memberships WHERE school_id = $1 AND user_id = $2 AND role = 'student'
	`, schoolA.ID, existingStudent.ID).Scan(&studentStatus); err != nil {
		t.Fatalf("read student membership: %v", err)
	}
	if studentStatus != "active" {
		t.Fatalf("student membership status = %q, want active", studentStatus)
	}

	auditEntries, err := schools.ListAuditLogs(ctx, operatorA.ID, schoolA.ID, 10)
	if err != nil {
		t.Fatalf("list school audit logs: %v", err)
	}
	teacherImportAudits, studentImportAudits := 0, 0
	for _, entry := range auditEntries {
		switch entry.Action {
		case "school_teachers_imported":
			teacherImportAudits++
		case "school_students_imported":
			studentImportAudits++
		}
	}
	if teacherImportAudits != 1 || studentImportAudits != 1 {
		t.Fatalf("school import audit counts = teachers:%d students:%d, want 1 each", teacherImportAudits, studentImportAudits)
	}
}

func sameShuffle(a, b *domain.UserExamShuffle) bool {
	if len(a.QuestionOrder) != len(b.QuestionOrder) || len(a.OptionOrder) != len(b.OptionOrder) {
		return false
	}
	for i := range a.QuestionOrder {
		if a.QuestionOrder[i] != b.QuestionOrder[i] {
			return false
		}
	}
	for id, keys := range a.OptionOrder {
		if !equalStrings(b.OptionOrder[id], keys) {
			return false
		}
	}
	return true
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
