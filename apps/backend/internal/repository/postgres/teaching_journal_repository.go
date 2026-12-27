package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

// TeachingJournalRepository mencatat jurnal mengajar. Tulis hanya untuk guru
// yang ditugaskan (class_subject_teachers) pada kelas+mapel tersebut; operator
// dan kepala sekolah dapat membaca seluruh jurnal sekolahnya.
type TeachingJournalRepository struct {
	db *pgxpool.Pool
}

func NewTeachingJournalRepository(db *pgxpool.Pool) *TeachingJournalRepository {
	return &TeachingJournalRepository{db: db}
}

const journalColumns = `j.id::text, j.class_id::text, c.name, j.subject_id::text, s.name,
	j.teacher_user_id::text, u.name, to_char(j.lesson_date, 'YYYY-MM-DD'),
	j.period_start, j.period_count, j.material, j.activity, j.note,
	(SELECT COUNT(*) FROM student_attendance a
	 WHERE a.class_id = j.class_id AND a.attendance_date = j.lesson_date AND a.status = 'absent'),
	to_char(j.created_at, 'YYYY-MM-DD"T"HH24:MI:SSOF')`

const journalFrom = ` FROM teaching_journals j
	JOIN school_classes c ON c.id = j.class_id
	JOIN school_subjects s ON s.id = j.subject_id
	JOIN users u ON u.id = j.teacher_user_id`

func scanJournal(row pgx.Row) (domain.TeachingJournal, error) {
	var item domain.TeachingJournal
	err := row.Scan(&item.ID, &item.ClassID, &item.ClassName, &item.SubjectID, &item.SubjectName,
		&item.TeacherID, &item.TeacherName, &item.LessonDate, &item.PeriodStart, &item.PeriodCount,
		&item.Material, &item.Activity, &item.Note, &item.StudentsMiss, &item.CreatedAt)
	return item, err
}

func (r *TeachingJournalRepository) list(ctx context.Context, where string, args ...any) ([]domain.TeachingJournal, error) {
	rows, err := r.db.Query(ctx, `SELECT `+journalColumns+journalFrom+where+` ORDER BY j.lesson_date DESC, j.period_start, c.name LIMIT 500`, args...)
	if err != nil {
		return nil, fmt.Errorf("list teaching journals: %w", err)
	}
	defer rows.Close()
	items := make([]domain.TeachingJournal, 0)
	for rows.Next() {
		item, err := scanJournal(rows)
		if err != nil {
			return nil, fmt.Errorf("scan teaching journal: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *TeachingJournalRepository) ListForTeacher(ctx context.Context, actorID, classID, subjectID, start, end string) ([]domain.TeachingJournal, error) {
	where := ` WHERE j.teacher_user_id = $1`
	args := []any{actorID}
	if classID != "" {
		args = append(args, classID)
		where += fmt.Sprintf(` AND j.class_id = $%d`, len(args))
	}
	if subjectID != "" {
		args = append(args, subjectID)
		where += fmt.Sprintf(` AND j.subject_id = $%d`, len(args))
	}
	if start != "" {
		args = append(args, start)
		where += fmt.Sprintf(` AND j.lesson_date >= $%d::date`, len(args))
	}
	if end != "" {
		args = append(args, end)
		where += fmt.Sprintf(` AND j.lesson_date <= $%d::date`, len(args))
	}
	return r.list(ctx, where, args...)
}

func (r *TeachingJournalRepository) ListForSchool(ctx context.Context, actorID, schoolID, classID, start, end string) ([]domain.TeachingJournal, error) {
	if err := r.requireViewer(ctx, actorID, schoolID); err != nil {
		return nil, err
	}
	where := ` WHERE j.school_id = $1`
	args := []any{schoolID}
	if classID != "" {
		args = append(args, classID)
		where += fmt.Sprintf(` AND j.class_id = $%d`, len(args))
	}
	if start != "" {
		args = append(args, start)
		where += fmt.Sprintf(` AND j.lesson_date >= $%d::date`, len(args))
	}
	if end != "" {
		args = append(args, end)
		where += fmt.Sprintf(` AND j.lesson_date <= $%d::date`, len(args))
	}
	return r.list(ctx, where, args...)
}

func (r *TeachingJournalRepository) requireViewer(ctx context.Context, actorID, schoolID string) error {
	var allowed bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM school_memberships
			WHERE user_id=$1 AND school_id=$2 AND status='active' AND role IN ('operator','principal'))`,
		actorID, schoolID).Scan(&allowed)
	if err != nil {
		return fmt.Errorf("check journal viewer: %w", err)
	}
	if !allowed {
		return domain.ErrSchoolAccessDenied
	}
	return nil
}

func (r *TeachingJournalRepository) TeacherAssignments(ctx context.Context, actorID string) ([]domain.ClassAssignmentOption, error) {
	rows, err := r.db.Query(ctx, `
		SELECT c.id::text, c.name, sc.id::text, sc.name, sub.id::text, sub.name
		FROM class_subject_teachers t
		JOIN school_classes c ON c.id = t.class_id
		JOIN schools sc ON sc.id = c.school_id AND sc.status = 'active'
		JOIN school_subjects sub ON sub.id = t.subject_id AND sub.is_active
		WHERE t.teacher_user_id = $1
		ORDER BY sc.name, c.name, sub.name`, actorID)
	if err != nil {
		return nil, fmt.Errorf("list teacher assignments: %w", err)
	}
	defer rows.Close()
	items := make([]domain.ClassAssignmentOption, 0)
	for rows.Next() {
		var item domain.ClassAssignmentOption
		if err := rows.Scan(&item.ClassID, &item.ClassName, &item.SchoolID, &item.SchoolName, &item.SubjectID, &item.SubjectName); err != nil {
			return nil, fmt.Errorf("scan assignment option: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *TeachingJournalRepository) schoolOfClassTeacher(ctx context.Context, tx pgx.Tx, actorID, classID, subjectID string) (string, error) {
	var schoolID string
	err := tx.QueryRow(ctx, `
		SELECT c.school_id::text
		FROM class_subject_teachers t
		JOIN school_classes c ON c.id = t.class_id
		WHERE t.class_id = $1 AND t.subject_id = $2 AND t.teacher_user_id = $3`, classID, subjectID, actorID).Scan(&schoolID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrJournalAssignment
	}
	if err != nil {
		return "", fmt.Errorf("resolve teacher assignment: %w", err)
	}
	return schoolID, nil
}

func (r *TeachingJournalRepository) Create(ctx context.Context, actorID, schoolID string, input domain.TeachingJournalInput) (*domain.TeachingJournal, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	resolved, err := r.schoolOfClassTeacher(ctx, tx, actorID, input.ClassID, input.SubjectID)
	if err != nil {
		return nil, err
	}
	if schoolID != "" && resolved != schoolID {
		return nil, domain.ErrJournalAssignment
	}
	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO teaching_journals (school_id, class_id, subject_id, teacher_user_id, lesson_date,
			period_start, period_count, material, activity, note)
		VALUES ($1, $2, $3, $4, $5::date, $6, $7, $8, $9, $10)
		ON CONFLICT (class_id, subject_id, teacher_user_id, lesson_date, period_start)
		DO UPDATE SET period_count=EXCLUDED.period_count, material=EXCLUDED.material,
			activity=EXCLUDED.activity, note=EXCLUDED.note, updated_at=NOW()
		RETURNING id::text`,
		resolved, input.ClassID, input.SubjectID, actorID, input.LessonDate,
		input.PeriodStart, input.PeriodCount, input.Material, input.Activity, input.Note).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("create teaching journal: %w", err)
	}
	if err := insertTenantAuditLog(ctx, tx, resolved, actorID, "teaching_journal_upserted", "teaching_journal", id, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	item, err := scanJournal(r.db.QueryRow(ctx, `SELECT `+journalColumns+journalFrom+` WHERE j.id=$1`, id))
	if err != nil {
		return nil, fmt.Errorf("read created journal: %w", err)
	}
	return &item, nil
}

func (r *TeachingJournalRepository) findOwner(ctx context.Context, id string) (string, string, error) {
	var teacherID, schoolID string
	err := r.db.QueryRow(ctx, `SELECT teacher_user_id::text, school_id::text FROM teaching_journals WHERE id=$1`, id).Scan(&teacherID, &schoolID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", domain.ErrJournalNotFound
	}
	return teacherID, schoolID, err
}

func (r *TeachingJournalRepository) Update(ctx context.Context, actorID, schoolID, id string, input domain.TeachingJournalInput) (*domain.TeachingJournal, error) {
	teacherID, resolvedSchool, err := r.findOwner(ctx, id)
	if err != nil {
		return nil, err
	}
	if teacherID != actorID || (schoolID != "" && resolvedSchool != schoolID) {
		return nil, domain.ErrSchoolAccessDenied
	}
	if _, err := r.db.Exec(ctx, `
		UPDATE teaching_journals SET lesson_date=$2::date, period_start=$3, period_count=$4,
			material=$5, activity=$6, note=$7, updated_at=NOW()
		WHERE id=$1`, id, input.LessonDate, input.PeriodStart, input.PeriodCount, input.Material, input.Activity, input.Note); err != nil {
		return nil, fmt.Errorf("update teaching journal: %w", err)
	}
	if err := r.audit(ctx, resolvedSchool, actorID, "teaching_journal_updated", id); err != nil {
		return nil, err
	}
	item, err := scanJournal(r.db.QueryRow(ctx, `SELECT `+journalColumns+journalFrom+` WHERE j.id=$1`, id))
	if err != nil {
		return nil, fmt.Errorf("read updated journal: %w", err)
	}
	return &item, nil
}

func (r *TeachingJournalRepository) Delete(ctx context.Context, actorID, schoolID, id string) error {
	teacherID, resolvedSchool, err := r.findOwner(ctx, id)
	if err != nil {
		return err
	}
	if teacherID != actorID || (schoolID != "" && resolvedSchool != schoolID) {
		return domain.ErrSchoolAccessDenied
	}
	if _, err := r.db.Exec(ctx, `DELETE FROM teaching_journals WHERE id=$1`, id); err != nil {
		return fmt.Errorf("delete teaching journal: %w", err)
	}
	return r.audit(ctx, resolvedSchool, actorID, "teaching_journal_deleted", id)
}

// audit menulis log aksi pada transaksi mandiri untuk operasi non-kritis.
func (r *TeachingJournalRepository) audit(ctx context.Context, schoolID, actorID, action, entityID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, action, "teaching_journal", entityID, nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

var (
	_ domain.TeachingJournalRepository = (*TeachingJournalRepository)(nil)
)
