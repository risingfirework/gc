package postgres

import (
	"context"
	"fmt"
	"strings"

	"tka/apps/backend/internal/domain"
)

func (r *SchoolRepository) ImportTeachers(ctx context.Context, schoolID, schoolLevel string, records []domain.TeacherImportRecord) (domain.ImportCommitResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.ImportCommitResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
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
			ON CONFLICT (LOWER(email)) DO UPDATE SET role=EXCLUDED.role, school_level=EXCLUDED.school_level, name=EXCLUDED.name, phone=EXCLUDED.phone
			RETURNING id
		`, email, record.Name, record.Phone, schoolLevel).Scan(&userID)
		if err != nil {
			return domain.ImportCommitResult{}, err
		}
		if _, err = tx.Exec(ctx, `
			INSERT INTO school_memberships (school_id, user_id, role)
			VALUES ($1, $2, 'teacher') ON CONFLICT (school_id, user_id, role) DO UPDATE SET status='active'
		`, schoolID, userID); err != nil {
			return domain.ImportCommitResult{}, err
		}
		result.Imported++
	}
	if err = tx.Commit(ctx); err != nil {
		return domain.ImportCommitResult{}, err
	}
	return result, nil
}

func (r *SchoolRepository) ImportStudents(ctx context.Context, schoolID, schoolLevel string, records []domain.StudentImportRecord) (domain.ImportCommitResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.ImportCommitResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result := domain.ImportCommitResult{}
	for _, record := range records {
		var userID string
		email := record.NISN + "@student.siap.local"
		err = tx.QueryRow(ctx, `
			INSERT INTO users (email, password_hash, role, school_level, name, nisn)
			VALUES ($1, '!pending-import', 'student', $4, $2, $3)
			ON CONFLICT (LOWER(email)) DO UPDATE SET role=EXCLUDED.role, school_level=EXCLUDED.school_level, name=EXCLUDED.name, nisn=EXCLUDED.nisn
			RETURNING id
		`, email, record.Name, record.NISN, schoolLevel).Scan(&userID)
		if err != nil {
			return domain.ImportCommitResult{}, err
		}
		if _, err = tx.Exec(ctx, `
			INSERT INTO school_memberships (school_id, user_id, role)
			VALUES ($1, $2, 'student') ON CONFLICT (school_id, user_id, role) DO UPDATE SET status='active'
		`, schoolID, userID); err != nil {
			return domain.ImportCommitResult{}, err
		}
		result.Imported++
	}
	if err = tx.Commit(ctx); err != nil {
		return domain.ImportCommitResult{}, err
	}
	return result, nil
}

var _ domain.SchoolImportRepository = (*SchoolRepository)(nil)
