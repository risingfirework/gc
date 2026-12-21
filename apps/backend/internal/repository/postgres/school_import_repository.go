package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"tka/apps/backend/internal/domain"
)

func (r *SchoolRepository) ImportTeachers(ctx context.Context, actorID, schoolID, schoolLevel string, records []domain.TeacherImportRecord) (domain.ImportCommitResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.ImportCommitResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := requireSchoolOperator(ctx, tx, actorID, schoolID); err != nil {
		return domain.ImportCommitResult{}, err
	}
	if err := lockSchoolCapacity(ctx, tx, schoolID); err != nil {
		return domain.ImportCommitResult{}, err
	}
	if err := requireSchoolOperator(ctx, tx, actorID, schoolID); err != nil {
		return domain.ImportCommitResult{}, err
	}

	result := domain.ImportCommitResult{}
	for _, record := range records {
		var userID string
		email := strings.TrimSpace(record.Email)
		if email == "" {
			email = fmt.Sprintf("teacher-%s-%d@pending.siap.local", schoolID, record.Row)
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO users (email, password_hash, role, school_level, name, phone)
			VALUES (NULLIF($1,''), '!pending-import', 'teacher', $4, $2, $3)
			ON CONFLICT DO NOTHING
			RETURNING id
		`, email, record.Name, record.Phone, schoolLevel).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx, `SELECT id FROM users WHERE LOWER(email) = LOWER($1)`, email).Scan(&userID)
		}
		if err != nil {
			return domain.ImportCommitResult{}, err
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO school_memberships (school_id, user_id, role)
			VALUES ($1, $2, 'teacher') ON CONFLICT (school_id, user_id, role) DO NOTHING
		`, schoolID, userID)
		if err != nil {
			return domain.ImportCommitResult{}, err
		}
		if tag.RowsAffected() == 0 {
			result.Skipped++
		} else {
			result.Imported++
		}
	}
	if result.Imported > 0 {
		if err := checkSchoolCapacity(ctx, tx, schoolID, domain.SchoolRoleTeacher); err != nil {
			return domain.ImportCommitResult{}, err
		}
		if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_teachers_imported", "school_import", schoolID, map[string]int{
			"imported": result.Imported,
			"skipped":  result.Skipped,
		}); err != nil {
			return domain.ImportCommitResult{}, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return domain.ImportCommitResult{}, err
	}
	return result, nil
}

func (r *SchoolRepository) ImportStudents(ctx context.Context, actorID, schoolID, schoolLevel string, records []domain.StudentImportRecord) (domain.ImportCommitResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.ImportCommitResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := requireSchoolOperator(ctx, tx, actorID, schoolID); err != nil {
		return domain.ImportCommitResult{}, err
	}
	if err := lockSchoolCapacity(ctx, tx, schoolID); err != nil {
		return domain.ImportCommitResult{}, err
	}
	if err := requireSchoolOperator(ctx, tx, actorID, schoolID); err != nil {
		return domain.ImportCommitResult{}, err
	}

	result := domain.ImportCommitResult{}
	for _, record := range records {
		var userID string
		email := record.NISN + "@student.siap.local"
		err = tx.QueryRow(ctx, `
			INSERT INTO users (email, password_hash, role, school_level, name, nisn)
			VALUES ($1, '!pending-import', 'student', $4, $2, $3)
			ON CONFLICT DO NOTHING
			RETURNING id
		`, email, record.Name, record.NISN, schoolLevel).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			var matchingUsers int
			var nisnMatches bool
			err = tx.QueryRow(ctx, `
				SELECT COUNT(DISTINCT id), COALESCE(MIN(id::text), ''),
				       COALESCE(BOOL_AND(nisn IS NULL OR nisn = $2), TRUE)
				FROM users
				WHERE LOWER(email) = LOWER($1) OR nisn = $2
			`, email, record.NISN).Scan(&matchingUsers, &userID, &nisnMatches)
			if err == nil && (matchingUsers != 1 || !nisnMatches) {
				err = domain.ErrImportIdentityConflict
			}
		}
		if err != nil {
			return domain.ImportCommitResult{}, err
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO school_memberships (school_id, user_id, role)
			VALUES ($1, $2, 'student') ON CONFLICT (school_id, user_id, role) DO NOTHING
		`, schoolID, userID)
		if err != nil {
			return domain.ImportCommitResult{}, err
		}
		if tag.RowsAffected() == 0 {
			result.Skipped++
		} else {
			result.Imported++
		}
	}
	if result.Imported > 0 {
		if err := checkSchoolCapacity(ctx, tx, schoolID, domain.SchoolRoleStudent); err != nil {
			return domain.ImportCommitResult{}, err
		}
		if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_students_imported", "school_import", schoolID, map[string]int{
			"imported": result.Imported,
			"skipped":  result.Skipped,
		}); err != nil {
			return domain.ImportCommitResult{}, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return domain.ImportCommitResult{}, err
	}
	return result, nil
}

func requireSchoolOperator(ctx context.Context, tx pgx.Tx, actorID, schoolID string) error {
	var authorized bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2 AND role = 'operator' AND status = 'active'
		)
	`, actorID, schoolID).Scan(&authorized); err != nil {
		return fmt.Errorf("check school import authorization: %w", err)
	}
	if !authorized {
		return domain.ErrSchoolAccessDenied
	}
	return nil
}

var _ domain.SchoolImportRepository = (*SchoolRepository)(nil)
