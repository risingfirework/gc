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
		// Turunkan dependensi terbaru lebih dahulu: 000083 mengikat
		// class_students.school_id, sementara 000082 menautkan kelas ke
		// tahun ajaran. Setelah itu 000079 dapat dirotasi, lalu naikan lagi
		// berurutan.
		{name: "down", file: "000083_cbt_school_context.down.sql"},
		{name: "down", file: "000082_class_student_academic_year.down.sql"},
		{name: "down", file: "000079_school_tenant_integrity.down.sql"},
		{name: "up", file: "000079_school_tenant_integrity.up.sql"},
		{name: "up", file: "000082_class_student_academic_year.up.sql"},
		{name: "up", file: "000083_cbt_school_context.up.sql"},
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

func TestIntegrationEReportMutationsWriteTenantAuditLogs(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()

	var schoolID, academicYearID, classID, subjectID string
	if err := pool.QueryRow(ctx, `INSERT INTO schools (name) VALUES ('Audit e-Rapor School') RETURNING id`).Scan(&schoolID); err != nil {
		t.Fatalf("create school: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO academic_years (school_id, name, starts_on, ends_on)
		VALUES ($1, '2026/2027', '2026-07-01', '2027-06-30')
		RETURNING id
	`, schoolID).Scan(&academicYearID); err != nil {
		t.Fatalf("create academic year: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO school_classes (school_id, academic_year_id, name, grade_level)
		VALUES ($1, $2, 'Class Audit', 'SMA')
		RETURNING id
	`, schoolID, academicYearID).Scan(&classID); err != nil {
		t.Fatalf("create class: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO school_subjects (school_id, code, name)
		VALUES ($1, 'AUDIT', 'Audit Subject')
		RETURNING id
	`, schoolID).Scan(&subjectID); err != nil {
		t.Fatalf("create subject: %v", err)
	}

	users := &UserRepository{db: pool}
	createUser := func(email string) *domain.User {
		t.Helper()
		user := &domain.User{Email: email, PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
		if err := users.Create(ctx, user); err != nil {
			t.Fatalf("create user %s: %v", email, err)
		}
		return user
	}
	operator := createUser("eraport-audit-operator@example.com")
	teacher := createUser("eraport-audit-teacher@example.com")
	principal := createUser("eraport-audit-principal@example.com")
	student := createUser("eraport-audit-student@example.com")
	for _, membership := range []struct {
		userID string
		role   string
	}{
		{userID: operator.ID, role: domain.SchoolRoleOperator},
		{userID: teacher.ID, role: domain.SchoolRoleTeacher},
		{userID: principal.ID, role: domain.SchoolRolePrincipal},
		{userID: student.ID, role: domain.SchoolRoleStudent},
	} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO school_memberships (school_id, user_id, role, status)
			VALUES ($1, $2, $3, 'active')
		`, schoolID, membership.userID, membership.role); err != nil {
			t.Fatalf("create %s membership: %v", membership.role, err)
		}
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO class_subject_teachers (school_id, class_id, subject_id, teacher_user_id)
		VALUES ($1, $2, $3, $4)
	`, schoolID, classID, subjectID, teacher.ID); err != nil {
		t.Fatalf("assign teacher: %v", err)
	}

	var classStudentID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO class_students (school_id, class_id, student_user_id)
		VALUES ($1, $2, $3)
		RETURNING id
	`, schoolID, classID, student.ID).Scan(&classStudentID); err != nil {
		t.Fatalf("create class student: %v", err)
	}
	period, err := NewEReportRepository(pool).CreatePeriod(ctx, operator.ID, schoolID, domain.CreateReportPeriodRequest{
		AcademicYearID: academicYearID,
		Name:           "Semester audit",
		Semester:       "ganjil",
	})
	if err != nil {
		t.Fatalf("create report period: %v", err)
	}
	var reportCardID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO report_cards (report_period_id, class_student_id)
		VALUES ($1, $2)
		RETURNING id
	`, period.ID, classStudentID).Scan(&reportCardID); err != nil {
		t.Fatalf("create report card: %v", err)
	}

	score := 85.0
	if _, err := NewEReportGradeRepository(pool).Upsert(ctx, teacher.ID, schoolID, reportCardID, domain.UpsertReportCardGradeRequest{
		SubjectID: subjectID,
		Score:     &score,
	}); err != nil {
		t.Fatalf("upsert grade: %v", err)
	}
	common := NewEReportCommonRepository(pool)
	if _, err := common.UpsertAttendance(ctx, teacher.ID, schoolID, reportCardID, domain.UpsertAttendanceRequest{
		SickDays: 1,
		Note:     "SENSITIVE_ATTENDANCE_NOTE",
	}); err != nil {
		t.Fatalf("upsert attendance: %v", err)
	}
	if _, err := common.UpsertExtracurricular(ctx, teacher.ID, schoolID, reportCardID, domain.UpsertExtracurricularRequest{
		Name:        "Audit club",
		Description: "SENSITIVE_EXTRACURRICULAR_DESCRIPTION",
	}); err != nil {
		t.Fatalf("upsert extracurricular: %v", err)
	}
	if _, err := common.UpsertNote(ctx, teacher.ID, schoolID, reportCardID, domain.UpsertReportNoteRequest{
		NoteType: "attitude",
		Content:  "SENSITIVE_REPORT_NOTE",
	}); err != nil {
		t.Fatalf("upsert report note: %v", err)
	}
	approvals := NewEReportApprovalRepository(pool)
	if _, err := approvals.Approve(ctx, teacher.ID, schoolID, reportCardID, domain.ApproveReportCardRequest{
		Role: domain.SchoolRoleTeacher, Status: "approved", Comment: "SENSITIVE_APPROVAL_COMMENT",
	}); err != nil {
		t.Fatalf("approve as teacher: %v", err)
	}
	if _, err := approvals.Approve(ctx, principal.ID, schoolID, reportCardID, domain.ApproveReportCardRequest{
		Role: domain.SchoolRolePrincipal, Status: "approved", Comment: "SENSITIVE_APPROVAL_COMMENT",
	}); err != nil {
		t.Fatalf("approve as principal: %v", err)
	}
	if _, err := NewEReportDocumentRepository(pool).IssueReportCard(ctx, principal.ID, schoolID, reportCardID, domain.IssueReportDocumentRequest{
		DocumentNumber: "SENSITIVE_DOCUMENT_NUMBER",
		Title:          "Report card",
		SchoolLevel:    "SMA",
		BarcodeToken:   "SENSITIVE_BARCODE_TOKEN",
		ContentHash:    "SENSITIVE_CONTENT_HASH",
		Payload: domain.ReportDocumentPayload{
			StudentName: "SENSITIVE_STUDENT_NAME",
			NISN:        "SENSITIVE_STUDENT_NISN",
		},
	}); err != nil {
		t.Fatalf("issue report card document: %v", err)
	}

	entries, err := NewSchoolRepository(pool).ListAuditLogs(ctx, operator.ID, schoolID, 100)
	if err != nil {
		t.Fatalf("list e-Rapor audit logs: %v", err)
	}
	wantActions := map[string]int{
		"report_period_created":                1,
		"report_card_grade_upserted":           1,
		"report_card_attendance_updated":       1,
		"report_card_extracurricular_upserted": 1,
		"report_card_note_upserted":            1,
		"report_card_approval_updated":         2,
		"report_card_document_issued":          1,
	}
	gotActions := make(map[string]int, len(wantActions))
	for _, entry := range entries {
		if entry.SchoolID != schoolID {
			t.Fatalf("audit log school_id = %q, want %q", entry.SchoolID, schoolID)
		}
		gotActions[entry.Action]++
		for _, sensitive := range []string{
			"SENSITIVE_ATTENDANCE_NOTE",
			"SENSITIVE_EXTRACURRICULAR_DESCRIPTION",
			"SENSITIVE_REPORT_NOTE",
			"SENSITIVE_APPROVAL_COMMENT",
			"SENSITIVE_DOCUMENT_NUMBER",
			"SENSITIVE_BARCODE_TOKEN",
			"SENSITIVE_CONTENT_HASH",
			"SENSITIVE_STUDENT_NAME",
			"SENSITIVE_STUDENT_NISN",
		} {
			if strings.Contains(string(entry.Detail), sensitive) {
				t.Fatalf("sensitive e-Rapor value %q was written to audit detail %s", sensitive, entry.Detail)
			}
		}
	}
	if len(entries) != 8 {
		t.Fatalf("e-Rapor audit log count = %d, want 8", len(entries))
	}
	for action, wantCount := range wantActions {
		if gotActions[action] != wantCount {
			t.Errorf("audit action %q count = %d, want %d", action, gotActions[action], wantCount)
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
	membership, err := schools.GetMembership(ctx, member.ID, schoolA.ID)
	if err != nil {
		t.Fatalf("get active school membership: %v", err)
	}
	if membership.UserID != member.ID || membership.SchoolID != schoolA.ID || membership.Status != "active" {
		t.Fatalf("active school membership = %+v", membership)
	}
	if _, err := schools.GetMembership(ctx, operatorB.ID, schoolA.ID); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("cross-school membership error = %v, want ErrSchoolAccessDenied", err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE school_memberships SET status = 'suspended'
		WHERE user_id = $1 AND school_id = $2
	`, member.ID, schoolA.ID); err != nil {
		t.Fatalf("suspend school membership: %v", err)
	}
	if _, err := schools.GetMembership(ctx, member.ID, schoolA.ID); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("suspended membership error = %v, want ErrSchoolAccessDenied", err)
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

func TestIntegrationSchoolBrandingRequiresOperatorAndPersists(t *testing.T) {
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
	operator := createUser("branding-operator@example.com")
	teacher := createUser("branding-teacher@example.com")
	schools := NewSchoolRepository(pool)
	school, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Initial School"}, operator.ID)
	if err != nil {
		t.Fatalf("create school: %v", err)
	}
	if _, err := schools.AddMember(ctx, operator.ID, school.ID, domain.AddSchoolMemberRequest{
		UserID: teacher.ID,
		Role:   domain.SchoolRoleTeacher,
	}); err != nil {
		t.Fatalf("add teacher: %v", err)
	}

	input := domain.UpdateSchoolBrandingRequest{
		Name:         "Branded School",
		LogoURL:      "/api/v1/media/01234567-89ab-cdef-0123-456789abcdef",
		PrimaryColor: "#00a894",
	}
	if _, err := schools.UpdateBranding(ctx, teacher.ID, school.ID, input); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("teacher branding update error = %v, want ErrSchoolAccessDenied", err)
	}
	updated, err := schools.UpdateBranding(ctx, operator.ID, school.ID, input)
	if err != nil {
		t.Fatalf("update school branding: %v", err)
	}
	if updated.Name != input.Name || updated.LogoURL != input.LogoURL || updated.PrimaryColor != input.PrimaryColor {
		t.Fatalf("updated school branding = %+v", updated)
	}

	memberships, err := schools.ListForUser(ctx, teacher.ID)
	if err != nil {
		t.Fatalf("list teacher schools: %v", err)
	}
	if len(memberships) != 1 || memberships[0].Name != input.Name ||
		memberships[0].LogoURL != input.LogoURL || memberships[0].PrimaryColor != input.PrimaryColor {
		t.Fatalf("teacher school list branding = %+v", memberships)
	}
	entries, err := schools.ListAuditLogs(ctx, operator.ID, school.ID, 10)
	if err != nil {
		t.Fatalf("list branding audit logs: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("branding audit log count = %d, want 3", len(entries))
	}
	foundBrandingAudit := false
	for _, entry := range entries {
		foundBrandingAudit = foundBrandingAudit || entry.Action == "school_branding_updated"
	}
	if !foundBrandingAudit {
		t.Fatalf("branding audit logs = %+v, want school_branding_updated", entries)
	}

	for _, migration := range []struct {
		file string
	}{
		{file: "000081_school_branding.down.sql"},
		{file: "000081_school_branding.up.sql"},
	} {
		raw, err := os.ReadFile(filepath.Join("../../../db/migrations", migration.file))
		if err != nil {
			t.Fatalf("read migration %s: %v", migration.file, err)
		}
		if _, err := pool.Exec(ctx, string(raw)); err != nil {
			t.Fatalf("apply migration %s: %v", migration.file, err)
		}
	}
	var defaultColor string
	if err := pool.QueryRow(ctx, `SELECT primary_color FROM schools WHERE id = $1`, school.ID).Scan(&defaultColor); err != nil {
		t.Fatalf("read branding default after migration rollback: %v", err)
	}
	if defaultColor != "#00a894" {
		t.Fatalf("primary color after migration rollback = %q, want #00a894", defaultColor)
	}
}

func TestIntegrationSchoolAcademicYearsAreTenantScopedAndOperatorManaged(t *testing.T) {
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
	operator := createUser("academic-year-operator@example.com")
	teacher := createUser("academic-year-teacher@example.com")
	schools := NewSchoolRepository(pool)
	school, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Academic Year School"}, operator.ID)
	if err != nil {
		t.Fatalf("create school: %v", err)
	}
	if _, err := schools.AddMember(ctx, operator.ID, school.ID, domain.AddSchoolMemberRequest{
		UserID: teacher.ID,
		Role:   domain.SchoolRoleTeacher,
	}); err != nil {
		t.Fatalf("add teacher: %v", err)
	}

	first, err := schools.CreateAcademicYear(ctx, operator.ID, school.ID, domain.CreateAcademicYearRequest{
		Name: "2025/2026", StartsOn: "2025-07-01", EndsOn: "2026-06-30", IsCurrent: true,
	})
	if err != nil {
		t.Fatalf("create first academic year: %v", err)
	}
	if !first.IsCurrent {
		t.Fatalf("first academic year = %+v, want current", first)
	}
	if _, err := schools.CreateAcademicYear(ctx, operator.ID, school.ID, domain.CreateAcademicYearRequest{
		Name: "2025/2026", StartsOn: "2025-07-01", EndsOn: "2026-06-30",
	}); !errors.Is(err, domain.ErrAcademicYearExists) {
		t.Fatalf("duplicate academic year error = %v, want ErrAcademicYearExists", err)
	}
	if _, err := schools.CreateAcademicYear(ctx, teacher.ID, school.ID, domain.CreateAcademicYearRequest{
		Name: "2026/2027", StartsOn: "2026-07-01", EndsOn: "2027-06-30",
	}); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("teacher academic year create error = %v, want ErrSchoolAccessDenied", err)
	}

	second, err := schools.CreateAcademicYear(ctx, operator.ID, school.ID, domain.CreateAcademicYearRequest{
		Name: "2026/2027", StartsOn: "2026-07-01", EndsOn: "2027-06-30",
	})
	if err != nil {
		t.Fatalf("create second academic year: %v", err)
	}
	if err := schools.SetCurrentAcademicYear(ctx, teacher.ID, school.ID, second.ID); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("teacher set-current error = %v, want ErrSchoolAccessDenied", err)
	}
	if err := schools.SetCurrentAcademicYear(ctx, operator.ID, school.ID, second.ID); err != nil {
		t.Fatalf("set current academic year: %v", err)
	}

	years, err := schools.ListAcademicYears(ctx, teacher.ID, school.ID)
	if err != nil {
		t.Fatalf("list academic years as teacher: %v", err)
	}
	if len(years) != 2 {
		t.Fatalf("academic year count = %d, want 2", len(years))
	}
	currentCount := 0
	for _, year := range years {
		if year.IsCurrent {
			currentCount++
			if year.ID != second.ID {
				t.Errorf("current academic year = %s, want %s", year.ID, second.ID)
			}
		}
	}
	if currentCount != 1 {
		t.Fatalf("current academic year count = %d, want 1", currentCount)
	}
}

func TestIntegrationSchoolClassesAreTenantScopedAndOperatorManaged(t *testing.T) {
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
	operatorA := createUser("class-operator-a@example.com")
	operatorB := createUser("class-operator-b@example.com")
	teacher := createUser("class-teacher@example.com")
	schools := NewSchoolRepository(pool)
	schoolA, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Class School A"}, operatorA.ID)
	if err != nil {
		t.Fatalf("create school A: %v", err)
	}
	schoolB, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Class School B"}, operatorB.ID)
	if err != nil {
		t.Fatalf("create school B: %v", err)
	}
	if _, err := schools.AddMember(ctx, operatorA.ID, schoolA.ID, domain.AddSchoolMemberRequest{
		UserID: teacher.ID,
		Role:   domain.SchoolRoleTeacher,
	}); err != nil {
		t.Fatalf("add teacher to school A: %v", err)
	}
	yearA, err := schools.CreateAcademicYear(ctx, operatorA.ID, schoolA.ID, domain.CreateAcademicYearRequest{
		Name: "2026/2027", StartsOn: "2026-07-01", EndsOn: "2027-06-30",
	})
	if err != nil {
		t.Fatalf("create academic year A: %v", err)
	}
	yearB, err := schools.CreateAcademicYear(ctx, operatorB.ID, schoolB.ID, domain.CreateAcademicYearRequest{
		Name: "2026/2027", StartsOn: "2026-07-01", EndsOn: "2027-06-30",
	})
	if err != nil {
		t.Fatalf("create academic year B: %v", err)
	}

	classA, err := schools.CreateSchoolClass(ctx, operatorA.ID, schoolA.ID, domain.CreateSchoolClassRequest{
		AcademicYearID: yearA.ID, Name: "X-A", GradeLevel: "SMA",
	})
	if err != nil {
		t.Fatalf("create class A: %v", err)
	}
	if _, err := schools.CreateSchoolClass(ctx, operatorA.ID, schoolA.ID, domain.CreateSchoolClassRequest{
		AcademicYearID: yearA.ID, Name: "X-A", GradeLevel: "SMA",
	}); !errors.Is(err, domain.ErrSchoolClassExists) {
		t.Fatalf("duplicate class error = %v, want ErrSchoolClassExists", err)
	}
	if _, err := schools.CreateSchoolClass(ctx, teacher.ID, schoolA.ID, domain.CreateSchoolClassRequest{
		AcademicYearID: yearA.ID, Name: "X-B", GradeLevel: "SMA",
	}); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("teacher class create error = %v, want ErrSchoolAccessDenied", err)
	}
	if _, err := schools.CreateSchoolClass(ctx, operatorA.ID, schoolA.ID, domain.CreateSchoolClassRequest{
		AcademicYearID: yearB.ID, Name: "Foreign", GradeLevel: "SMA",
	}); !errors.Is(err, domain.ErrAcademicYearNotFound) {
		t.Fatalf("cross-school academic year error = %v, want ErrAcademicYearNotFound", err)
	}
	if _, err := schools.CreateSchoolClass(ctx, operatorB.ID, schoolB.ID, domain.CreateSchoolClassRequest{
		AcademicYearID: yearB.ID, Name: "X-A", GradeLevel: "SMA",
	}); err != nil {
		t.Fatalf("same class name in another tenant: %v", err)
	}

	classes, err := schools.ListSchoolClasses(ctx, teacher.ID, schoolA.ID, yearA.ID)
	if err != nil {
		t.Fatalf("list school A classes as teacher: %v", err)
	}
	if len(classes) != 1 || classes[0].ID != classA.ID {
		t.Fatalf("school A classes = %+v, want only class %s", classes, classA.ID)
	}
	if _, err := schools.ListSchoolClasses(ctx, operatorB.ID, schoolA.ID, ""); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("cross-tenant class list error = %v, want ErrSchoolAccessDenied", err)
	}
	entries, err := schools.ListAuditLogs(ctx, operatorA.ID, schoolA.ID, 10)
	if err != nil {
		t.Fatalf("list school A audit logs: %v", err)
	}
	foundClassAudit := false
	for _, entry := range entries {
		foundClassAudit = foundClassAudit || entry.Action == "school_class_created"
	}
	if !foundClassAudit {
		t.Fatalf("school class audit logs = %+v, want school_class_created", entries)
	}
}

func TestIntegrationSchoolSubjectsAreTenantScopedAndOperatorManaged(t *testing.T) {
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
	operatorA := createUser("subject-operator-a@example.com")
	operatorB := createUser("subject-operator-b@example.com")
	teacher := createUser("subject-teacher@example.com")
	schools := NewSchoolRepository(pool)
	schoolA, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Subject School A"}, operatorA.ID)
	if err != nil {
		t.Fatalf("create school A: %v", err)
	}
	schoolB, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Subject School B"}, operatorB.ID)
	if err != nil {
		t.Fatalf("create school B: %v", err)
	}
	if _, err := schools.AddMember(ctx, operatorA.ID, schoolA.ID, domain.AddSchoolMemberRequest{
		UserID: teacher.ID,
		Role:   domain.SchoolRoleTeacher,
	}); err != nil {
		t.Fatalf("add teacher to school A: %v", err)
	}

	subjectA, err := schools.CreateSchoolSubject(ctx, operatorA.ID, schoolA.ID, domain.CreateSchoolSubjectRequest{
		Code: "MAT", Name: "Matematika",
	})
	if err != nil {
		t.Fatalf("create school A subject: %v", err)
	}
	if _, err := schools.CreateSchoolSubject(ctx, operatorA.ID, schoolA.ID, domain.CreateSchoolSubjectRequest{
		Code: "MAT", Name: "Matematika",
	}); !errors.Is(err, domain.ErrSchoolSubjectExists) {
		t.Fatalf("duplicate subject code error = %v, want ErrSchoolSubjectExists", err)
	}
	if _, err := schools.CreateSchoolSubject(ctx, teacher.ID, schoolA.ID, domain.CreateSchoolSubjectRequest{
		Code: "SCI", Name: "IPA",
	}); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("teacher subject create error = %v, want ErrSchoolAccessDenied", err)
	}
	if _, err := schools.CreateSchoolSubject(ctx, operatorB.ID, schoolB.ID, domain.CreateSchoolSubjectRequest{
		Code: "MAT", Name: "Matematika",
	}); err != nil {
		t.Fatalf("same subject code in another tenant: %v", err)
	}

	subjects, err := schools.ListSchoolSubjects(ctx, teacher.ID, schoolA.ID)
	if err != nil {
		t.Fatalf("list school A subjects as teacher: %v", err)
	}
	if len(subjects) != 1 || subjects[0].ID != subjectA.ID || !subjects[0].IsActive {
		t.Fatalf("school A subjects = %+v, want active subject %s", subjects, subjectA.ID)
	}
	if _, err := schools.ListSchoolSubjects(ctx, operatorB.ID, schoolA.ID); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("cross-tenant subject list error = %v, want ErrSchoolAccessDenied", err)
	}
	entries, err := schools.ListAuditLogs(ctx, operatorA.ID, schoolA.ID, 10)
	if err != nil {
		t.Fatalf("list school A audit logs: %v", err)
	}
	foundSubjectAudit := false
	for _, entry := range entries {
		foundSubjectAudit = foundSubjectAudit || entry.Action == "school_subject_created"
	}
	if !foundSubjectAudit {
		t.Fatalf("school subject audit logs = %+v, want school_subject_created", entries)
	}
}

func TestIntegrationSchoolImportsPreserveSharedProfiles(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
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
