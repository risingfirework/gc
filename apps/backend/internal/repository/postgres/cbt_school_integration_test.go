//go:build integration

package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	deliveryhttp "tka/apps/backend/internal/delivery/http"
	"tka/apps/backend/internal/domain"
	"tka/apps/backend/internal/service"
)

func TestIntegrationCBTCapacityAtomicStart(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()
	users := NewUserRepository(pool)
	user := func(email string) string {
		t.Helper()
		u := &domain.User{Email: email, PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
		return u.ID
	}
	teacher := user("capacity-teacher@example.com")
	student := user("capacity-student@example.com")
	other := user("capacity-other@example.com")
	invalid := user("capacity-invalid@example.com")
	expired := user("capacity-expired@example.com")
	paused := user("capacity-paused@example.com")
	unlimited := user("capacity-unlimited@example.com")
	withoutEntitlement := user("capacity-no-entitlement@example.com")
	otherTeacher := user("capacity-other-teacher@example.com")
	concurrentA := user("capacity-concurrent-a@example.com")
	concurrentB := user("capacity-concurrent-b@example.com")
	wrongDevice := user("capacity-wrong-device@example.com")
	platformOwnedExamStudent := user("capacity-platform-owned-exam@example.com")
	_, examID, _ := seedExamPackage(t, ctx, pool)
	now := time.Now().UTC()
	if _, err := pool.Exec(ctx, `INSERT INTO teacher_cbt_entitlements
				(user_id, status, daily_student_limit, total_student_limit)
				VALUES ($1, 'active', 1, 1)`, teacher); err != nil {
		t.Fatal(err)
	}
	exams := NewExamRepository(pool)
	start := func(studentID, teacherID, device string, choice ...string) (*domain.UserExam, error) {
		return exams.StartOrGetCBTUserExam(ctx, studentID, examID, teacherID, device, 30, now, choice...)
	}
	if _, err := start(platformOwnedExamStudent, "", "", "personal"); err != nil {
		t.Fatalf("platform-owned CBT with no teacher: %v", err)
	}
	count := func(query string, args ...any) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	usageCount := func(studentID string) int {
		return count(`SELECT count(*) FROM teacher_cbt_student_usage WHERE teacher_id=$1 AND student_id=$2`, teacher, studentID)
	}

	type result struct {
		attempt *domain.UserExam
		err     error
	}
	results := make(chan result, 2)
	gate := make(chan struct{})
	for _, device := range []string{"device-a", "device-b"} {
		go func(device string) {
			<-gate
			a, err := start(student, teacher, device, "personal")
			results <- result{a, err}
		}(device)
	}
	close(gate)
	first, second := <-results, <-results
	if first.err != nil {
		first, second = second, first
	}
	if first.err != nil || first.attempt == nil || !errors.Is(second.err, domain.ErrExamDeviceMismatch) {
		t.Fatalf("concurrent device starts: %+v, %+v", first, second)
	}
	if got := usageCount(student); got != 1 {
		t.Fatalf("successful concurrent start must retain one usage row, got %d", got)
	}
	resumed, err := start(student, teacher, first.attempt.DeviceID, "resume")
	if err != nil || resumed.ID != first.attempt.ID || usageCount(student) != 1 {
		t.Fatalf("resume: %+v, %v", resumed, err)
	}
	if _, err := start(other, teacher, "", "personal"); !errors.Is(err, domain.ErrCBTCapacityExceeded) {
		t.Fatalf("capacity exceeded: %v", err)
	}
	if got := count(`SELECT count(*) FROM user_exams WHERE user_id=$1 AND exam_id=$2`, other, examID); got != 0 || usageCount(other) != 0 {
		t.Fatalf("failed capacity must roll back attempt and usage: %d attempts", got)
	}
	if _, err := start(invalid, teacher, "", "11111111-1111-4111-8111-111111111111"); !errors.Is(err, domain.ErrCBTSchoolInvalid) {
		t.Fatalf("invalid school: %v", err)
	}
	if usageCount(invalid) != 0 {
		t.Fatal("invalid school consumed capacity")
	}
	old, err := exams.StartOrGetUserExam(ctx, expired, examID, now.Add(-time.Hour), "personal")
	if err != nil {
		t.Fatal(err)
	}
	gotExpired, err := start(expired, teacher, "", "resume")
	if err != nil || gotExpired.ID != old.ID || usageCount(expired) != 0 {
		t.Fatalf("expired attempt must not consume capacity: %+v, %v", gotExpired, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE teacher_cbt_entitlements SET daily_student_limit=2, total_student_limit=2 WHERE user_id=$1`, teacher); err != nil {
		t.Fatal(err)
	}
	pausedAttempt, err := exams.StartOrGetUserExam(ctx, paused, examID, now.Add(-time.Hour), "personal")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE user_exams SET paused_at=$2, paused_seconds=7 WHERE id=$1`, pausedAttempt.ID, now.Add(-45*time.Minute)); err != nil {
		t.Fatal(err)
	}
	gotPaused, err := start(paused, teacher, "", "resume")
	if err != nil || gotPaused.PausedAt == nil || gotPaused.PausedSeconds != 7 || usageCount(paused) != 1 {
		t.Fatalf("paused attempt: %+v, %v", gotPaused, err)
	}
	if _, err := start(unlimited, withoutEntitlement, "", "personal"); err != nil {
		t.Fatalf("publisher without active entitlement: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO teacher_cbt_entitlements
		(user_id, status, daily_student_limit, total_student_limit) VALUES ($1, 'active', 1, 1)`, otherTeacher); err != nil {
		t.Fatal(err)
	}
	deviceAttempt, err := exams.StartOrGetUserExam(ctx, wrongDevice, examID, now, "personal")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE user_exams SET device_id='original' WHERE id=$1`, deviceAttempt.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := start(wrongDevice, otherTeacher, "different", "resume"); !errors.Is(err, domain.ErrExamDeviceMismatch) {
		t.Fatalf("wrong device: %v", err)
	}
	if got := count(`SELECT count(*) FROM teacher_cbt_student_usage WHERE teacher_id=$1`, otherTeacher); got != 0 {
		t.Fatalf("wrong device consumed capacity: %d", got)
	}
	results = make(chan result, 2)
	gate = make(chan struct{})
	for _, studentID := range []string{concurrentA, concurrentB} {
		go func(studentID string) {
			<-gate
			a, err := start(studentID, otherTeacher, "", "personal")
			results <- result{a, err}
		}(studentID)
	}
	close(gate)
	first, second = <-results, <-results
	if first.err != nil {
		first, second = second, first
	}
	if first.err != nil || first.attempt == nil || !errors.Is(second.err, domain.ErrCBTCapacityExceeded) {
		t.Fatalf("concurrent students at capacity: %+v, %+v", first, second)
	}
	if got := count(`SELECT count(*) FROM teacher_cbt_student_usage WHERE teacher_id=$1`, otherTeacher); got != 1 {
		t.Fatalf("concurrent students used %d capacity slots", got)
	}
	if got := count(`SELECT count(*) FROM user_exams WHERE exam_id=$1 AND user_id IN ($2, $3)`, examID, concurrentA, concurrentB); got != 1 {
		t.Fatalf("concurrent students created %d attempts", got)
	}
}

func TestIntegrationCBTSchoolContext(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()
	users := &UserRepository{db: pool}
	user := func(email string) *domain.User {
		t.Helper()
		u := &domain.User{Email: email, PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
		return u
	}
	operatorA, operatorB, student, outsider := user("cbt-op-a@example.com"), user("cbt-op-b@example.com"), user("cbt-student@example.com"), user("cbt-outsider@example.com")
	schools := NewSchoolRepository(pool)
	schoolA, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "School A"}, operatorA.ID)
	if err != nil {
		t.Fatal(err)
	}
	schoolB, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "School B"}, operatorB.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range []struct{ actor, school string }{{operatorA.ID, schoolA.ID}, {operatorB.ID, schoolB.ID}} {
		if _, err := schools.AddMember(ctx, entry.actor, entry.school, domain.AddSchoolMemberRequest{UserID: student.ID, Role: domain.SchoolRoleStudent}); err != nil {
			t.Fatal(err)
		}
	}
	memberSchools, err := schools.ListForUser(ctx, student.ID)
	if err != nil || len(memberSchools) != 2 || !memberSchools[0].IsStudent || !memberSchools[1].IsStudent {
		t.Fatalf("student school choices: %+v, %v", memberSchools, err)
	}
	year, err := schools.CreateAcademicYear(ctx, operatorA.ID, schoolA.ID, domain.CreateAcademicYearRequest{
		Name: "2026/2027", StartsOn: "2026-07-01", EndsOn: "2027-06-30", IsCurrent: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	class := func(name string) *domain.SchoolClass {
		t.Helper()
		item, err := schools.CreateSchoolClass(ctx, operatorA.ID, schoolA.ID, domain.CreateSchoolClassRequest{AcademicYearID: year.ID, Name: name, GradeLevel: "SMA"})
		if err != nil {
			t.Fatal(err)
		}
		return item
	}
	first, second := class("A"), class("B")
	if err := schools.AssignClassStudent(ctx, operatorA.ID, schoolA.ID, first.ID, student.ID); err != nil {
		t.Fatal(err)
	}
	_, examID, _ := seedExamPackage(t, ctx, pool)
	exams := NewExamRepository(pool)
	reports := NewEReportCardRepository(pool)
	if err := exams.ValidateCBTSchoolContext(ctx, outsider.ID, examID, schoolA.ID, time.Now().UTC()); !errors.Is(err, domain.ErrCBTSchoolInvalid) {
		t.Fatalf("validate non-member school selection: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE school_memberships SET status='suspended' WHERE school_id=$1 AND user_id=$2 AND role='student'`, schoolB.ID, student.ID); err != nil {
		t.Fatal(err)
	}
	if err := exams.ValidateCBTSchoolContext(ctx, student.ID, examID, schoolB.ID, time.Now().UTC()); !errors.Is(err, domain.ErrCBTSchoolInvalid) {
		t.Fatalf("validate suspended membership: %v", err)
	}
	if _, err := exams.StartOrGetUserExam(ctx, student.ID, examID, time.Now().UTC(), schoolB.ID); !errors.Is(err, domain.ErrCBTSchoolInvalid) {
		t.Fatalf("start with suspended membership: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE school_memberships SET status='active' WHERE school_id=$1 AND user_id=$2 AND role='student'`, schoolB.ID, student.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := exams.StartOrGetUserExam(ctx, student.ID, examID, time.Now().UTC(), "resume"); !errors.Is(err, domain.ErrUserExamNotFound) {
		t.Fatalf("resume must not create an attempt: %v", err)
	}
	if _, err := exams.StartOrGetUserExam(ctx, student.ID, examID, time.Now().UTC().Add(-time.Hour), schoolA.ID); !errors.Is(err, domain.ErrCBTSchoolInvalid) {
		t.Fatalf("start before joining school: %v", err)
	}
	finish := func(attemptID string, score float64) {
		t.Helper()
		if _, err := pool.Exec(ctx, `UPDATE user_exams SET status='submitted', finished_at=started_at + interval '1 minute', total_score=$2 WHERE id=$1`, attemptID, score); err != nil {
			t.Fatal(err)
		}
	}

	personal, err := exams.StartOrGetUserExam(ctx, student.ID, examID, time.Now().UTC(), "personal")
	if err != nil {
		t.Fatal(err)
	}
	finish(personal.ID, 100)
	attemptA, err := exams.StartOrGetCBTUserExam(ctx, student.ID, examID, operatorA.ID, "", 60, time.Now().UTC(), schoolA.ID)
	if err != nil {
		t.Fatal(err)
	}
	membershipA, err := schools.GetMembership(ctx, student.ID, schoolA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := schools.SetMemberStatus(ctx, operatorA.ID, schoolA.ID, membershipA.ID, "suspended"); err != nil {
		t.Fatal(err)
	}
	if err := exams.ValidateCBTSchoolContext(ctx, student.ID, examID, "resume", time.Now().UTC()); err != nil {
		t.Fatalf("validate ongoing attempt after suspension: %v", err)
	}
	resumedSuspended, err := exams.StartOrGetCBTUserExam(ctx, student.ID, examID, operatorA.ID, "", 60, time.Now().UTC(), "resume")
	if err != nil || resumedSuspended.ID != attemptA.ID {
		t.Fatalf("resume ongoing attempt after suspension: %+v, %v", resumedSuspended, err)
	}
	if err := schools.SetMemberStatus(ctx, operatorA.ID, schoolA.ID, membershipA.ID, "active"); err != nil {
		t.Fatal(err)
	}
	if err := exams.ValidateCBTSchoolContext(ctx, student.ID, examID, schoolB.ID, time.Now().UTC()); !errors.Is(err, domain.ErrCBTSchoolMismatch) {
		t.Fatalf("validate changed active school: %v", err)
	}
	if _, err := exams.StartOrGetUserExam(ctx, student.ID, examID, time.Now().UTC(), schoolB.ID); !errors.Is(err, domain.ErrCBTSchoolMismatch) {
		t.Fatalf("switch active attempt to another school: %v", err)
	}
	if _, err := exams.StartOrGetUserExam(ctx, student.ID, examID, time.Now().UTC(), "personal"); !errors.Is(err, domain.ErrCBTSchoolMismatch) {
		t.Fatalf("switch active attempt to personal: %v", err)
	}
	resumed, err := exams.StartOrGetUserExam(ctx, student.ID, examID, time.Now().UTC())
	if err != nil || resumed.ID != attemptA.ID {
		t.Fatalf("legacy resume: %+v, %v", resumed, err)
	}
	finish(attemptA.ID, 75)
	secondAttemptA, err := exams.StartOrGetUserExam(ctx, student.ID, examID, time.Now().UTC(), schoolA.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := schools.AssignClassStudent(ctx, operatorA.ID, schoolA.ID, second.ID, student.ID); err != nil {
		t.Fatal(err)
	}
	finish(secondAttemptA.ID, 25)
	attemptB, err := exams.StartOrGetUserExam(ctx, student.ID, examID, time.Now().UTC(), schoolB.ID)
	if err != nil {
		t.Fatal(err)
	}
	finish(attemptB.ID, 95)
	if _, err := exams.StartOrGetUserExam(ctx, outsider.ID, examID, time.Now().UTC(), schoolA.ID); !errors.Is(err, domain.ErrCBTSchoolInvalid) {
		t.Fatalf("non-member school selection: %v", err)
	}
	schoolAResults, err := reports.CBTSummary(ctx, operatorA.ID, schoolA.ID)
	if err != nil || len(schoolAResults) != 1 || schoolAResults[0].Count != 2 ||
		schoolAResults[0].AverageScore != 50 || schoolAResults[0].ClassID != first.ID {
		t.Fatalf("school A summary or class snapshot: %+v, %v", schoolAResults, err)
	}
	schoolBResults, err := reports.CBTSummary(ctx, operatorB.ID, schoolB.ID)
	if err != nil || len(schoolBResults) != 1 || schoolBResults[0].Count != 1 ||
		schoolBResults[0].AverageScore != 95 || schoolBResults[0].ClassID != "" {
		t.Fatalf("school B summary: %+v, %v", schoolBResults, err)
	}
	if _, err := reports.CBTSummary(ctx, student.ID, schoolA.ID); !errors.Is(err, domain.ErrReportCardAccessDenied) {
		t.Fatalf("student institutional report access: %v", err)
	}
	if _, err := reports.CBTSummary(ctx, operatorB.ID, schoolA.ID); !errors.Is(err, domain.ErrReportCardAccessDenied) {
		t.Fatalf("cross-school institutional report access: %v", err)
	}
	router := deliveryhttp.NewRouter(reportHTTPTestAuth{}, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "", deliveryhttp.RouterOptions{
		School: service.NewSchoolService(schools), EReportCard: service.NewEReportCardService(reports),
	})
	request := func(actor, schoolID string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/schools/"+schoolID+"/report-cards/cbt-summary", nil)
		req.Header.Set("Authorization", "Bearer "+actor)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	rec := request(operatorA.ID, schoolA.ID)
	var response struct {
		Items []domain.SchoolCBTSummary `json:"summary"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); rec.Code != http.StatusOK || err != nil || len(response.Items) != 1 || response.Items[0].Count != 2 || response.Items[0].AverageScore != 50 {
		t.Fatalf("HTTP school CBT summary: status=%d response=%s err=%v", rec.Code, rec.Body.String(), err)
	}
	if rec := request(student.ID, schoolA.ID); rec.Code != http.StatusForbidden {
		t.Fatalf("HTTP student CBT summary: status=%d", rec.Code)
	}

	student2 := user("cbt-student-concurrent@example.com")
	for _, entry := range []struct{ actor, school string }{{operatorA.ID, schoolA.ID}, {operatorB.ID, schoolB.ID}} {
		if _, err := schools.AddMember(ctx, entry.actor, entry.school, domain.AddSchoolMemberRequest{UserID: student2.ID, Role: domain.SchoolRoleStudent}); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, schoolID := range []string{schoolA.ID, schoolB.ID} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_, err := exams.StartOrGetUserExam(ctx, student2.ID, examID, time.Now().UTC(), id)
			errs <- err
		}(schoolID)
	}
	wg.Wait()
	close(errs)
	successes, mismatches := 0, 0
	for err := range errs {
		if err == nil {
			successes++
		} else if errors.Is(err, domain.ErrCBTSchoolMismatch) {
			mismatches++
		} else {
			t.Fatalf("concurrent school selection: %v", err)
		}
	}
	if successes != 1 || mismatches != 1 {
		t.Fatalf("concurrent selections: successes=%d mismatches=%d", successes, mismatches)
	}
}
