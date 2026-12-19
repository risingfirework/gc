package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"tka/apps/backend/internal/domain"
)

func (r *SchoolRepository) ListClassAssignments(ctx context.Context, actorID, schoolID, classID string) (*domain.ClassAssignments, error) {
	allowed, err := r.isOperatorOrPrincipal(ctx, actorID, schoolID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, domain.ErrSchoolAccessDenied
	}
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM school_classes WHERE school_id = $1 AND id = $2)`, schoolID, classID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.ErrInvalidAssignment
	}
	result := &domain.ClassAssignments{Students: []domain.ClassStudent{}, Teachers: []domain.ClassTeacher{}}
	rows, err := r.db.Query(ctx, `
		SELECT cs.id, u.id, u.name, u.email, cs.status
		FROM class_students cs JOIN users u ON u.id = cs.student_user_id
		WHERE cs.school_id = $1 AND cs.class_id = $2
		ORDER BY cs.status, u.name, u.email, cs.id
	`, schoolID, classID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var student domain.ClassStudent
		if err := rows.Scan(&student.ID, &student.UserID, &student.Name, &student.Email, &student.Status); err != nil {
			rows.Close()
			return nil, err
		}
		result.Students = append(result.Students, student)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	rows, err = r.db.Query(ctx, `
		SELECT cst.id, u.id, u.name, u.email, ss.id, ss.name
		FROM class_subject_teachers cst
		JOIN users u ON u.id = cst.teacher_user_id
		JOIN school_subjects ss ON ss.school_id = cst.school_id AND ss.id = cst.subject_id
		WHERE cst.school_id = $1 AND cst.class_id = $2
		ORDER BY ss.name, u.name, u.email, cst.id
	`, schoolID, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var teacher domain.ClassTeacher
		if err := rows.Scan(&teacher.ID, &teacher.UserID, &teacher.Name, &teacher.Email, &teacher.SubjectID, &teacher.SubjectName); err != nil {
			return nil, err
		}
		result.Teachers = append(result.Teachers, teacher)
	}
	return result, rows.Err()
}

func (r *SchoolRepository) AssignClassStudent(ctx context.Context, actorID, schoolID, classID, userID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var yearID string
	err = tx.QueryRow(ctx, `
		SELECT sc.academic_year_id FROM schools s
		JOIN school_classes sc ON sc.school_id = s.id
		WHERE s.id = $1 AND sc.id = $2
		FOR UPDATE OF s
	`, schoolID, classID).Scan(&yearID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrInvalidAssignment
	}
	if err != nil {
		return err
	}
	var authorized, eligible bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM school_memberships WHERE school_id=$1 AND user_id=$2 AND role='operator' AND status='active'),
		       EXISTS (SELECT 1 FROM school_memberships WHERE school_id=$1 AND user_id=$3 AND role='student' AND status='active')
	`, schoolID, actorID, userID).Scan(&authorized, &eligible); err != nil {
		return err
	}
	if !authorized {
		return domain.ErrSchoolAccessDenied
	}
	if !eligible {
		return domain.ErrInvalidAssignment
	}
	var existingStatus string
	err = tx.QueryRow(ctx, `SELECT status FROM class_students WHERE class_id=$1 AND student_user_id=$2`, classID, userID).Scan(&existingStatus)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if existingStatus == "active" {
		return domain.ErrAssignmentExists
	}
	if existingStatus == "graduated" {
		return domain.ErrInvalidAssignment
	}
	if _, err := tx.Exec(ctx, `
		UPDATE class_students SET status='transferred'
		WHERE academic_year_id=$1 AND student_user_id=$2 AND status='active'
	`, yearID, userID); err != nil {
		return err
	}
	var assignmentID string
	err = tx.QueryRow(ctx, `
		INSERT INTO class_students (school_id, class_id, student_user_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (class_id, student_user_id) DO UPDATE SET status='active', enrolled_at=NOW()
		RETURNING id
	`, schoolID, classID, userID).Scan(&assignmentID)
	if err != nil {
		return mapAssignmentError(err)
	}
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "class_student_assigned", "class_student", assignmentID, map[string]string{
		"class_id": classID, "student_id": userID, "academic_year_id": yearID,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *SchoolRepository) AssignClassTeacher(ctx context.Context, actorID, schoolID, classID, userID, subjectID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var authorized, eligible bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM school_memberships WHERE school_id=$1 AND user_id=$2 AND role='operator' AND status='active'),
		       EXISTS (SELECT 1 FROM school_classes sc
		               JOIN school_subjects ss ON ss.school_id=sc.school_id AND ss.id=$5 AND ss.is_active
		               JOIN school_memberships sm ON sm.school_id=sc.school_id AND sm.user_id=$4 AND sm.role='teacher' AND sm.status='active'
		               WHERE sc.school_id=$1 AND sc.id=$3)
	`, schoolID, actorID, classID, userID, subjectID).Scan(&authorized, &eligible); err != nil {
		return err
	}
	if !authorized {
		return domain.ErrSchoolAccessDenied
	}
	if !eligible {
		return domain.ErrInvalidAssignment
	}
	var assignmentID string
	err = tx.QueryRow(ctx, `
		INSERT INTO class_subject_teachers (school_id, class_id, teacher_user_id, subject_id)
		VALUES ($1, $2, $3, $4) RETURNING id
	`, schoolID, classID, userID, subjectID).Scan(&assignmentID)
	if err != nil {
		return mapAssignmentError(err)
	}
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "class_teacher_assigned", "class_subject_teacher", assignmentID, map[string]string{
		"class_id": classID, "teacher_id": userID, "subject_id": subjectID,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func mapAssignmentError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" &&
		(pgErr.ConstraintName == "class_subject_teacher_unique" || pgErr.ConstraintName == "class_students_one_active_per_year_uidx") {
		return domain.ErrAssignmentExists
	}
	return err
}
