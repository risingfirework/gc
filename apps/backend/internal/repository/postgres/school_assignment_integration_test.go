//go:build integration

package postgres

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"tka/apps/backend/internal/domain"
)

func assignmentTestDatabase(t *testing.T) string {
	t.Helper()
	adminURL := os.Getenv("TKA_TEST_ADMIN_URL")
	if adminURL == "" {
		adminURL = defaultAdminURLPrefix + "postgres?sslmode=disable"
	}
	parsed, err := url.Parse(adminURL)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") {
		t.Fatal("TKA_TEST_ADMIN_URL must be a PostgreSQL URL")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect test administrator: %v", err)
	}
	name := "assignment_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	identifier := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+identifier); err != nil {
		_ = admin.Close(ctx)
		t.Fatalf("create isolated test database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP DATABASE "+identifier); err != nil {
			t.Errorf("drop isolated test database: %v", err)
		}
		if err := admin.Close(ctx); err != nil {
			t.Errorf("close test administrator: %v", err)
		}
	})
	parsed.Path = "/" + name
	return parsed.String()
}

func TestIntegrationClassAssignments(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()
	users := &UserRepository{db: pool}
	createUser := func(email string) *domain.User {
		t.Helper()
		u := &domain.User{Email: email, PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
		return u
	}
	operator := createUser("assign-operator@example.com")
	otherOperator := createUser("assign-operator-other@example.com")
	student := createUser("assign-student@example.com")
	teacher := createUser("assign-teacher@example.com")
	schools := NewSchoolRepository(pool)
	school, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Assignment school"}, operator.ID)
	if err != nil {
		t.Fatal(err)
	}
	other, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Other school"}, otherOperator.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range []domain.AddSchoolMemberRequest{
		{UserID: student.ID, Role: domain.SchoolRoleStudent},
		{UserID: teacher.ID, Role: domain.SchoolRoleTeacher},
	} {
		if _, err := schools.AddMember(ctx, operator.ID, school.ID, member); err != nil {
			t.Fatal(err)
		}
	}
	year, err := schools.CreateAcademicYear(ctx, operator.ID, school.ID, domain.CreateAcademicYearRequest{
		Name: "2026/2027", StartsOn: "2026-07-01", EndsOn: "2027-06-30",
	})
	if err != nil {
		t.Fatal(err)
	}
	createClass := func(name string) *domain.SchoolClass {
		t.Helper()
		item, err := schools.CreateSchoolClass(ctx, operator.ID, school.ID, domain.CreateSchoolClassRequest{
			AcademicYearID: year.ID, Name: name, GradeLevel: "SMA",
		})
		if err != nil {
			t.Fatal(err)
		}
		return item
	}
	first, second := createClass("X-A"), createClass("X-B")
	subject, err := schools.CreateSchoolSubject(ctx, operator.ID, school.ID, domain.CreateSchoolSubjectRequest{Code: "MAT", Name: "Matematika"})
	if err != nil {
		t.Fatal(err)
	}
	foreignSubject, err := schools.CreateSchoolSubject(ctx, otherOperator.ID, other.ID, domain.CreateSchoolSubjectRequest{Code: "MAT", Name: "Other"})
	if err != nil {
		t.Fatal(err)
	}

	if err := schools.AssignClassStudent(ctx, teacher.ID, school.ID, first.ID, student.ID); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("teacher assigning student: %v", err)
	}
	if err := schools.AssignClassStudent(ctx, operator.ID, school.ID, first.ID, teacher.ID); !errors.Is(err, domain.ErrInvalidAssignment) {
		t.Fatalf("non-student assignment: %v", err)
	}
	if err := schools.AssignClassStudent(ctx, operator.ID, school.ID, first.ID, student.ID); err != nil {
		t.Fatal(err)
	}
	if err := schools.AssignClassStudent(ctx, operator.ID, school.ID, first.ID, student.ID); !errors.Is(err, domain.ErrAssignmentExists) {
		t.Fatalf("duplicate student: %v", err)
	}
	// A direct write must not bypass the single-active-class rule.
	if _, err := pool.Exec(ctx, `INSERT INTO class_students (school_id, class_id, student_user_id) VALUES ($1,$2,$3)`, school.ID, second.ID, student.ID); err == nil {
		t.Fatal("duplicate active placement was accepted")
	}
	var oldID string
	if err := pool.QueryRow(ctx, `SELECT id FROM class_students WHERE class_id=$1 AND student_user_id=$2`, first.ID, student.ID).Scan(&oldID); err != nil {
		t.Fatal(err)
	}
	period, err := NewEReportRepository(pool).CreatePeriod(ctx, operator.ID, school.ID, domain.CreateReportPeriodRequest{
		AcademicYearID: year.ID, Name: "Ganjil", Semester: "ganjil",
	})
	if err != nil {
		t.Fatal(err)
	}
	cards := NewEReportCardRepository(pool)
	generation := domain.GenerateReportCardsRequest{PeriodID: period.ID, ClassID: first.ID}
	if _, err := cards.GenerateCards(ctx, teacher.ID, school.ID, generation); !errors.Is(err, domain.ErrReportCardAccessDenied) {
		t.Fatalf("teacher generating cards: %v", err)
	}
	if _, err := cards.GenerateCards(ctx, otherOperator.ID, other.ID, generation); !errors.Is(err, domain.ErrReportCardAccessDenied) {
		t.Fatalf("cross-school generation: %v", err)
	}
	otherYear, err := schools.CreateAcademicYear(ctx, operator.ID, school.ID, domain.CreateAcademicYearRequest{
		Name: "2027/2028", StartsOn: "2027-07-01", EndsOn: "2028-06-30",
	})
	if err != nil {
		t.Fatal(err)
	}
	otherYearClass, err := schools.CreateSchoolClass(ctx, operator.ID, school.ID, domain.CreateSchoolClassRequest{
		AcademicYearID: otherYear.ID, Name: "Other year", GradeLevel: "SMA",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cards.GenerateCards(ctx, operator.ID, school.ID, domain.GenerateReportCardsRequest{PeriodID: period.ID, ClassID: otherYearClass.ID}); !errors.Is(err, domain.ErrReportCardAccessDenied) {
		t.Fatalf("cross-year generation: %v", err)
	}
	result, err := cards.GenerateCards(ctx, operator.ID, school.ID, generation)
	if err != nil || result.Created != 1 || result.Skipped != 0 {
		t.Fatalf("generate cards: %+v, %v", result, err)
	}
	result, err = cards.GenerateCards(ctx, operator.ID, school.ID, generation)
	if err != nil || result.Created != 0 || result.Skipped != 1 {
		t.Fatalf("repeat generation: %+v, %v", result, err)
	}
	var cardID string
	if err := pool.QueryRow(ctx, `SELECT id FROM report_cards WHERE report_period_id=$1 AND class_student_id=$2`, period.ID, oldID).Scan(&cardID); err != nil {
		t.Fatal(err)
	}
	if err := schools.AssignClassStudent(ctx, operator.ID, school.ID, second.ID, student.ID); err != nil {
		t.Fatal(err)
	}
	result, err = cards.GenerateCards(ctx, operator.ID, school.ID, domain.GenerateReportCardsRequest{PeriodID: period.ID, ClassID: second.ID})
	if err != nil || result.Created != 0 || result.Skipped != 1 {
		t.Fatalf("generation after transfer: %+v, %v", result, err)
	}
	var oldStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM class_students WHERE id=$1`, oldID).Scan(&oldStatus); err != nil || oldStatus != "transferred" {
		t.Fatalf("previous placement status = %q, err = %v", oldStatus, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE class_students SET status='graduated' WHERE id=$1`, oldID); err != nil {
		t.Fatal(err)
	}
	if err := schools.AssignClassStudent(ctx, operator.ID, school.ID, first.ID, student.ID); !errors.Is(err, domain.ErrInvalidAssignment) {
		t.Fatalf("graduated placement was reactivated: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE class_students SET status='transferred' WHERE id=$1`, oldID); err != nil {
		t.Fatal(err)
	}
	card, err := NewEReportCardRepository(pool).GetCard(ctx, operator.ID, school.ID, cardID)
	if err != nil || card.ClassID != first.ID {
		t.Fatalf("original report card after transfer: %+v, err=%v", card, err)
	}
	if err := schools.AssignClassTeacher(ctx, operator.ID, school.ID, second.ID, teacher.ID, foreignSubject.ID); !errors.Is(err, domain.ErrInvalidAssignment) {
		t.Fatalf("foreign subject assignment: %v", err)
	}
	if err := schools.AssignClassTeacher(ctx, operator.ID, school.ID, second.ID, student.ID, subject.ID); !errors.Is(err, domain.ErrInvalidAssignment) {
		t.Fatalf("non-teacher assignment: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE school_memberships SET status='suspended' WHERE school_id=$1 AND user_id=$2 AND role='teacher'`, school.ID, teacher.ID); err != nil {
		t.Fatal(err)
	}
	if err := schools.AssignClassTeacher(ctx, operator.ID, school.ID, second.ID, teacher.ID, subject.ID); !errors.Is(err, domain.ErrInvalidAssignment) {
		t.Fatalf("suspended teacher assignment: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE school_memberships SET status='active' WHERE school_id=$1 AND user_id=$2 AND role='teacher'`, school.ID, teacher.ID); err != nil {
		t.Fatal(err)
	}
	if err := schools.AssignClassTeacher(ctx, operator.ID, school.ID, second.ID, teacher.ID, subject.ID); err != nil {
		t.Fatal(err)
	}
	if err := schools.AssignClassTeacher(ctx, operator.ID, school.ID, second.ID, teacher.ID, subject.ID); !errors.Is(err, domain.ErrAssignmentExists) {
		t.Fatalf("duplicate teacher assignment: %v", err)
	}
	if _, err := schools.ListClassAssignments(ctx, otherOperator.ID, school.ID, second.ID); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("foreign operator access: %v", err)
	}
	assignments, err := schools.ListClassAssignments(ctx, operator.ID, school.ID, second.ID)
	if err != nil || len(assignments.Students) != 1 || assignments.Students[0].UserID != student.ID ||
		len(assignments.Teachers) != 1 || assignments.Teachers[0].SubjectID != subject.ID {
		t.Fatalf("assignments = %+v, err = %v", assignments, err)
	}
	entries, err := schools.ListAuditLogs(ctx, operator.ID, school.ID, 100)
	if err != nil {
		t.Fatal(err)
	}
	var studentEvents, teacherEvents int
	for _, entry := range entries {
		switch entry.Action {
		case "class_student_assigned":
			studentEvents++
		case "class_teacher_assigned":
			teacherEvents++
		}
	}
	if studentEvents != 2 || teacherEvents != 1 {
		t.Fatalf("audit events: students=%d teachers=%d", studentEvents, teacherEvents)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, classID := range []string{first.ID, second.ID} {
		wg.Add(1)
		go func(classID string) {
			defer wg.Done()
			errs <- schools.AssignClassStudent(ctx, operator.ID, school.ID, classID, student.ID)
		}(classID)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil && !errors.Is(err, domain.ErrAssignmentExists) {
			t.Fatalf("concurrent assignment: %v", err)
		}
	}
	var activeCount int
	var currentClassID string
	if err := pool.QueryRow(ctx, `
		SELECT count(*), max(class_id::text) FROM class_students
		WHERE academic_year_id=$1 AND student_user_id=$2 AND status='active'
	`, year.ID, student.ID).Scan(&activeCount, &currentClassID); err != nil || activeCount != 1 {
		t.Fatalf("active count=%d, err=%v", activeCount, err)
	}
	if _, err := pool.Exec(ctx, `
		CREATE FUNCTION reject_assignment_audit() RETURNS trigger AS $$
		BEGIN
			IF NEW.action = 'class_student_assigned' THEN RAISE EXCEPTION 'test audit failure'; END IF;
			RETURN NEW;
		END; $$ LANGUAGE plpgsql;
		CREATE TRIGGER reject_assignment_audit BEFORE INSERT ON audit_logs
		FOR EACH ROW EXECUTE FUNCTION reject_assignment_audit();
	`); err != nil {
		t.Fatal(err)
	}
	target := first.ID
	if target == currentClassID {
		target = second.ID
	}
	if err := schools.AssignClassStudent(ctx, operator.ID, school.ID, target, student.ID); err == nil {
		t.Fatal("transfer unexpectedly succeeded when audit insert failed")
	}
	var afterFailure string
	if err := pool.QueryRow(ctx, `
		SELECT class_id FROM class_students WHERE academic_year_id=$1 AND student_user_id=$2 AND status='active'
	`, year.ID, student.ID).Scan(&afterFailure); err != nil || afterFailure != currentClassID {
		t.Fatalf("assignment after audit failure=%s, want %s, err=%v", afterFailure, currentClassID, err)
	}

	down, err := os.ReadFile(filepath.Join("../../../db/migrations", "000082_class_student_academic_year.down.sql"))
	if err != nil {
		t.Fatal(err)
	}
	up, err := os.ReadFile(filepath.Join("../../../db/migrations", "000082_class_student_academic_year.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(down)); err != nil {
		t.Fatalf("rollback migration: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE class_students SET status='active' WHERE class_id=$1 AND student_user_id=$2`, target, student.ID); err != nil {
		t.Fatal(err)
	}
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, string(up)); err == nil {
		conn.Release()
		t.Fatal("migration accepted duplicate active placements")
	}
	if _, err := conn.Exec(ctx, "ROLLBACK"); err != nil {
		conn.Release()
		t.Fatal(err)
	}
	conn.Release()
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM class_students
		WHERE student_user_id=$1 AND status='active'
	`, student.ID).Scan(&activeCount); err != nil || activeCount != 2 {
		t.Fatalf("conflicting records changed by failed migration: count=%d, err=%v", activeCount, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE class_students SET status='transferred' WHERE class_id=$1 AND student_user_id=$2`, target, student.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(up)); err != nil {
		t.Fatalf("reapply migration: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM class_students
		WHERE academic_year_id=$1 AND student_user_id=$2 AND status='active'
	`, year.ID, student.ID).Scan(&activeCount); err != nil || activeCount != 1 {
		t.Fatalf("active count after migration round trip=%d, err=%v", activeCount, err)
	}
}
