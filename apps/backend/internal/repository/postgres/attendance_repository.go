package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

// AttendanceRepository menyimpan absensi siswa harian dalam transaksi kelas
// milik sekolah (multi-tenant). Otorisasi mengikuti pola modul sekolah lain:
// operator/principal bebas; guru yang ditugaskan di kelas dapat mencatat.
type AttendanceRepository struct {
	db *pgxpool.Pool
}

func NewAttendanceRepository(db *pgxpool.Pool) *AttendanceRepository {
	return &AttendanceRepository{db: db}
}

// querier abstraksi agar helper bisa dipanggil dengan pool maupun transaksi.
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// canRecordAttendance memetakan userID -> boleh mencatat absensi untuk kelas tsb:
// operator/principal sekolah, atau guru yang ditugaskan mengajar di kelas itu.
func (r *AttendanceRepository) canRecordAttendance(ctx context.Context, q querier, actorID, schoolID, classID string) (bool, error) {
	var allowed bool
	err := q.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id=$1 AND school_id=$2 AND status='active' AND role IN ('operator','principal')
		) OR EXISTS (
			SELECT 1 FROM school_memberships m
			JOIN class_subject_teachers t ON t.teacher_user_id = m.user_id AND t.class_id = $3
			WHERE m.user_id=$1 AND m.school_id=$2 AND m.role='teacher' AND m.status='active'
		)`, actorID, schoolID, classID).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("check attendance permission: %w", err)
	}
	return allowed, nil
}

func (r *AttendanceRepository) Sheet(ctx context.Context, actorID, schoolID, classID, date string) (*domain.AttendanceSheet, bool, error) {
	// Kelas harus milik sekolah dan masih ada.
	var exists bool
	if err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM school_classes WHERE id=$1 AND school_id=$2)`, classID, schoolID).Scan(&exists); err != nil {
		return nil, false, fmt.Errorf("class exists check: %w", err)
	}
	if !exists {
		return nil, false, domain.ErrAttendanceClassUnknown
	}
	rows, err := r.db.Query(ctx, `
		SELECT cs.student_user_id::text, u.name, u.email,
		       COALESCE(a.status, ''), COALESCE(a.note, '')
		FROM class_students cs
		JOIN users u ON u.id = cs.student_user_id
		LEFT JOIN student_attendance a
		       ON a.student_user_id = cs.student_user_id AND a.class_id = cs.class_id AND a.attendance_date = $2::date
		WHERE cs.class_id = $1 AND cs.status = 'active'
		ORDER BY u.name, cs.student_user_id`, classID, date)
	if err != nil {
		return nil, false, fmt.Errorf("attendance sheet: %w", err)
	}
	defer rows.Close()
	sheet := &domain.AttendanceSheet{ClassID: classID, Date: date, Entries: make([]domain.AttendanceEntry, 0)}
	for rows.Next() {
		var entry domain.AttendanceEntry
		if err := rows.Scan(&entry.StudentUserID, &entry.Name, &entry.Email, &entry.Status, &entry.Note); err != nil {
			return nil, false, fmt.Errorf("scan attendance entry: %w", err)
		}
		sheet.Entries = append(sheet.Entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	can, err := r.canRecordAttendance(ctx, r.db, actorID, schoolID, classID)
	if err != nil {
		return nil, false, err
	}
	return sheet, can, nil
}

func (r *AttendanceRepository) Upsert(ctx context.Context, actorID, schoolID string, input domain.AttendanceUpsertRequest) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var exists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM school_classes WHERE id=$1 AND school_id=$2)`, input.ClassID, schoolID).Scan(&exists); err != nil {
		return 0, fmt.Errorf("class exists check: %w", err)
	}
	if !exists {
		return 0, domain.ErrAttendanceClassUnknown
	}
	allowed, err := r.canRecordAttendance(ctx, tx, actorID, schoolID, input.ClassID)
	if err != nil {
		return 0, err
	}
	if !allowed {
		return 0, domain.ErrSchoolAccessDenied
	}
	count := 0
	for _, entry := range input.Entries {
		tag, err := tx.Exec(ctx, `
			INSERT INTO student_attendance (school_id, class_id, student_user_id, attendance_date, status, note, recorded_by)
			SELECT $1, $2, cs.student_user_id, $3::date, $4, $5, $6
			FROM class_students cs
			WHERE cs.class_id = $2 AND cs.student_user_id = $7::uuid AND cs.status = 'active' AND
			      EXISTS (SELECT 1 FROM school_memberships sm WHERE sm.school_id=$1 AND sm.user_id=cs.student_user_id AND sm.role='student' AND sm.status='active')
			ON CONFLICT (class_id, student_user_id, attendance_date)
			DO UPDATE SET status=EXCLUDED.status, note=EXCLUDED.note, recorded_by=EXCLUDED.recorded_by, updated_at=NOW()`,
			schoolID, input.ClassID, input.Date, entry.Status, entry.Note, actorID, entry.StudentUserID)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				return count, domain.ErrAttendanceInvalid
			}
			return count, fmt.Errorf("upsert attendance: %w", err)
		}
		count += int(tag.RowsAffected())
	}
	if count > 0 {
		if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "attendance_recorded", "school_class", input.ClassID, map[string]any{
			"date": input.Date, "entries": count,
		}); err != nil {
			return count, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return count, err
	}
	return count, nil
}

func (r *AttendanceRepository) Summary(ctx context.Context, actorID, schoolID, classID, start, end string) ([]domain.AttendanceSummaryRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT cs.student_user_id::text, u.name,
		       COUNT(*) FILTER (WHERE a.status='present'),
		       COUNT(*) FILTER (WHERE a.status='sick'),
		       COUNT(*) FILTER (WHERE a.status='permission'),
		       COUNT(*) FILTER (WHERE a.status='absent'),
		       COUNT(a.id)
		FROM class_students cs
		JOIN users u ON u.id = cs.student_user_id
		LEFT JOIN student_attendance a
		       ON a.student_user_id = cs.student_user_id AND a.class_id = cs.class_id
		      AND a.attendance_date BETWEEN $3::date AND $4::date
		WHERE cs.class_id = $1 AND cs.status = 'active' AND cs.school_id = $2
		GROUP BY cs.student_user_id, u.name
		ORDER BY u.name`, classID, schoolID, start, end)
	if err != nil {
		return nil, fmt.Errorf("attendance summary: %w", err)
	}
	defer rows.Close()
	items := make([]domain.AttendanceSummaryRow, 0)
	for rows.Next() {
		var item domain.AttendanceSummaryRow
		if err := rows.Scan(&item.StudentUserID, &item.Name, &item.Present, &item.Sick, &item.Permission, &item.Absent, &item.Recorded); err != nil {
			return nil, fmt.Errorf("scan attendance summary: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// TeacherSheet daftar guru aktif + status absensi hari itu. Boleh dicatat
// oleh operator/principal; guru melihat miliknya sendiri.
func (r *AttendanceRepository) TeacherSheet(ctx context.Context, actorID, schoolID, date string) (*domain.TeacherAttendanceSheet, bool, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.user_id::text, u.name, m.role, COALESCE(a.status, ''), COALESCE(a.note, '')
		FROM school_memberships m
		JOIN users u ON u.id = m.user_id
		LEFT JOIN teacher_attendance a ON a.teacher_user_id = m.user_id AND a.school_id = m.school_id AND a.attendance_date = $2::date
		WHERE m.school_id = $1 AND m.role = 'teacher' AND m.status = 'active'
		ORDER BY u.name`, schoolID, date)
	if err != nil {
		return nil, false, fmt.Errorf("teacher attendance sheet: %w", err)
	}
	defer rows.Close()
	sheet := &domain.TeacherAttendanceSheet{Date: date, Entries: make([]domain.TeacherAttendanceEntry, 0)}
	for rows.Next() {
		var entry domain.TeacherAttendanceEntry
		if err := rows.Scan(&entry.TeacherUserID, &entry.Name, &entry.Role, &entry.Status, &entry.Note); err != nil {
			return nil, false, fmt.Errorf("scan teacher attendance: %w", err)
		}
		sheet.Entries = append(sheet.Entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	var can bool
	if err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM school_memberships
			WHERE user_id=$1 AND school_id=$2 AND status='active' AND role IN ('operator','principal'))`,
		actorID, schoolID).Scan(&can); err != nil {
		return nil, false, fmt.Errorf("check teacher attendance writer: %w", err)
	}
	return sheet, can, nil
}

func (r *AttendanceRepository) TeacherUpsert(ctx context.Context, actorID, schoolID string, input domain.TeacherAttendanceUpsertRequest) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var allowed bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM school_memberships
			WHERE user_id=$1 AND school_id=$2 AND status='active' AND role IN ('operator','principal'))`,
		actorID, schoolID).Scan(&allowed); err != nil {
		return 0, fmt.Errorf("check teacher attendance permission: %w", err)
	}
	if !allowed {
		return 0, domain.ErrSchoolAccessDenied
	}
	count := 0
	for _, entry := range input.Entries {
		tag, err := tx.Exec(ctx, `
			INSERT INTO teacher_attendance (school_id, teacher_user_id, attendance_date, status, note, recorded_by)
			SELECT $1, m.user_id, $2::date, $4, $5, $6
			FROM school_memberships m
			WHERE m.school_id=$1 AND m.user_id=$3::uuid AND m.role='teacher' AND m.status='active'
			ON CONFLICT (school_id, teacher_user_id, attendance_date)
			DO UPDATE SET status=EXCLUDED.status, note=EXCLUDED.note, recorded_by=EXCLUDED.recorded_by, updated_at=NOW()`,
			schoolID, input.Date, entry.TeacherUserID, entry.Status, entry.Note, actorID)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				return count, domain.ErrAttendanceInvalid
			}
			return count, fmt.Errorf("upsert teacher attendance: %w", err)
		}
		count += int(tag.RowsAffected())
	}
	if count > 0 {
		if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "teacher_attendance_recorded", "school", schoolID, map[string]any{
			"date": input.Date, "entries": count,
		}); err != nil {
			return count, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return count, err
	}
	return count, nil
}

func (r *AttendanceRepository) TeacherSummary(ctx context.Context, actorID, schoolID, start, end string) ([]domain.TeacherAttendanceSummaryRow, error) {
	var allowed bool
	if err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM school_memberships
			WHERE user_id=$1 AND school_id=$2 AND status='active' AND role IN ('operator','principal'))`,
		actorID, schoolID).Scan(&allowed); err != nil {
		return nil, fmt.Errorf("check teacher summary permission: %w", err)
	}
	if !allowed {
		return nil, domain.ErrSchoolAccessDenied
	}
	rows, err := r.db.Query(ctx, `
		SELECT m.user_id::text, u.name,
		       COUNT(*) FILTER (WHERE a.status='present'),
		       COUNT(*) FILTER (WHERE a.status='sick'),
		       COUNT(*) FILTER (WHERE a.status='permission'),
		       COUNT(*) FILTER (WHERE a.status='absent'),
		       COUNT(a.id)
		FROM school_memberships m
		JOIN users u ON u.id = m.user_id
		LEFT JOIN teacher_attendance a ON a.teacher_user_id = m.user_id AND a.school_id = m.school_id
		       AND a.attendance_date BETWEEN $2::date AND $3::date
		WHERE m.school_id = $1 AND m.role = 'teacher' AND m.status = 'active'
		GROUP BY m.user_id, u.name
		ORDER BY u.name`, schoolID, start, end)
	if err != nil {
		return nil, fmt.Errorf("teacher attendance summary: %w", err)
	}
	defer rows.Close()
	items := make([]domain.TeacherAttendanceSummaryRow, 0)
	for rows.Next() {
		var item domain.TeacherAttendanceSummaryRow
		if err := rows.Scan(&item.TeacherUserID, &item.Name, &item.Present, &item.Sick, &item.Permission, &item.Absent, &item.Recorded); err != nil {
			return nil, fmt.Errorf("scan teacher summary: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

var _ domain.AttendanceService = (*AttendanceRepository)(nil)
