package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

type SchoolRepository struct {
	db *pgxpool.Pool
}

func NewSchoolRepository(db *pgxpool.Pool) *SchoolRepository {
	return &SchoolRepository{db: db}
}

func (r *SchoolRepository) Create(ctx context.Context, input domain.CreateSchoolRequest, operatorID string) (*domain.School, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var school domain.School
	err = tx.QueryRow(ctx, `
		INSERT INTO schools (name, npsn, address, phone, email)
		VALUES ($1, NULLIF($2, ''), $3, $4, $5)
		RETURNING id, name, COALESCE(npsn, ''), address, phone, email, created_at, updated_at
	`, input.Name, input.NPSN, input.Address, input.Phone, input.Email).Scan(
		&school.ID, &school.Name, &school.NPSN, &school.Address,
		&school.Phone, &school.Email, &school.CreatedAt, &school.UpdatedAt,
	)
	if err != nil {
		return nil, mapSchoolError(err)
	}
	if _, err = tx.Exec(ctx, `
		INSERT INTO school_memberships (school_id, user_id, role)
		VALUES ($1, $2, 'operator')
	`, school.ID, operatorID); err != nil {
		return nil, mapSchoolError(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &school, nil
}

func (r *SchoolRepository) ListForUser(ctx context.Context, userID string) ([]domain.School, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.name, COALESCE(s.npsn, ''), s.address, s.phone, s.email, s.created_at, s.updated_at
		FROM schools s
		JOIN school_memberships sm ON sm.school_id = s.id
		WHERE sm.user_id = $1 AND sm.status = 'active'
		ORDER BY s.name, s.id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	schools := make([]domain.School, 0)
	for rows.Next() {
		var item domain.School
		if err := rows.Scan(&item.ID, &item.Name, &item.NPSN, &item.Address, &item.Phone, &item.Email, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		schools = append(schools, item)
	}
	return schools, rows.Err()
}

func (r *SchoolRepository) AddMember(ctx context.Context, actorID, schoolID string, input domain.AddSchoolMemberRequest) (*domain.SchoolMembership, error) {
	var membership domain.SchoolMembership
	err := r.db.QueryRow(ctx, `
		WITH authorized AS (
			SELECT 1 FROM school_memberships
			WHERE school_id = $1 AND user_id = $2 AND role = 'operator' AND status = 'active'
		)
		INSERT INTO school_memberships (school_id, user_id, role)
		SELECT $1, $3, $4
		WHERE EXISTS (SELECT 1 FROM authorized)
		RETURNING id, school_id, user_id, role, status, created_at
	`, schoolID, actorID, input.UserID, input.Role).Scan(
		&membership.ID, &membership.SchoolID, &membership.UserID,
		&membership.Role, &membership.Status, &membership.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		if !r.isOperator(ctx, actorID, schoolID) {
			return nil, domain.ErrSchoolAccessDenied
		}
		return nil, domain.ErrInvalidSchoolRequest
	}
	if err != nil {
		return nil, mapSchoolError(err)
	}
	return &membership, nil
}

func (r *SchoolRepository) ListMembers(ctx context.Context, actorID, schoolID string) ([]domain.SchoolMembership, error) {
	if !r.isOperatorOrPrincipal(ctx, actorID, schoolID) {
		return nil, domain.ErrSchoolAccessDenied
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, school_id, user_id, role, status, created_at
		FROM school_memberships
		WHERE school_id = $1 AND status = 'active'
		ORDER BY role, created_at, id
	`, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.SchoolMembership, 0)
	for rows.Next() {
		var item domain.SchoolMembership
		if err := rows.Scan(&item.ID, &item.SchoolID, &item.UserID, &item.Role, &item.Status, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *SchoolRepository) CanManage(ctx context.Context, actorID, schoolID string) bool {
	return r.isOperator(ctx, actorID, schoolID)
}

func (r *SchoolRepository) isOperator(ctx context.Context, userID, schoolID string) bool {
	var exists bool
	_ = r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2 AND role = 'operator' AND status = 'active'
		)
	`, userID, schoolID).Scan(&exists)
	return exists
}

func (r *SchoolRepository) isOperatorOrPrincipal(ctx context.Context, userID, schoolID string) bool {
	var exists bool
	_ = r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2
			  AND role IN ('operator', 'principal') AND status = 'active'
		)
	`, userID, schoolID).Scan(&exists)
	return exists
}

func mapSchoolError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if pgErr.ConstraintName == "schools_npsn_uidx" {
			return domain.ErrSchoolExists
		}
		return domain.ErrSchoolMemberExists
	}
	return err
}

func normalizeSchoolInput(input domain.CreateSchoolRequest) domain.CreateSchoolRequest {
	input.Name = strings.TrimSpace(input.Name)
	input.NPSN = strings.TrimSpace(input.NPSN)
	input.Address = strings.TrimSpace(input.Address)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Email = strings.TrimSpace(strings.ToLower(input.Email))
	return input
}
