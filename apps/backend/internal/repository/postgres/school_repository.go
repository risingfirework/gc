package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	if err = insertSchoolAuditLog(ctx, tx, school.ID, operatorID, "school_created", "school", school.ID, map[string]string{
		"name": school.Name,
	}); err != nil {
		return nil, err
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
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var membership domain.SchoolMembership
	err = tx.QueryRow(ctx, `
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
		var isOperator bool
		authErr := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM school_memberships
				WHERE user_id = $1 AND school_id = $2 AND role = 'operator' AND status = 'active'
			)
		`, actorID, schoolID).Scan(&isOperator)
		if authErr != nil {
			return nil, authErr
		}
		if !isOperator {
			return nil, domain.ErrSchoolAccessDenied
		}
		return nil, domain.ErrInvalidSchoolRequest
	}
	if err != nil {
		return nil, mapSchoolError(err)
	}
	if err = insertSchoolAuditLog(ctx, tx, schoolID, actorID, "school_member_added", "school_membership", membership.ID, map[string]string{
		"role":    membership.Role,
		"user_id": membership.UserID,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &membership, nil
}

func (r *SchoolRepository) ListMembers(ctx context.Context, actorID, schoolID string) ([]domain.SchoolMembership, error) {
	canList, err := r.isOperatorOrPrincipal(ctx, actorID, schoolID)
	if err != nil {
		return nil, err
	}
	if !canList {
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

func (r *SchoolRepository) ListAuditLogs(ctx context.Context, actorID, schoolID string, limit int) ([]domain.AuditLogEntry, error) {
	canList, err := r.isOperatorOrPrincipal(ctx, actorID, schoolID)
	if err != nil {
		return nil, err
	}
	if !canList {
		return nil, domain.ErrSchoolAccessDenied
	}
	if limit <= 0 || limit > 200 {
		limit = 100
	}

	rows, err := r.db.Query(ctx, `
		SELECT id::text, COALESCE(school_id::text, ''), COALESCE(actor_id::text, ''),
		       COALESCE(actor_email, ''), action, entity_type, entity_id, detail, created_at
		FROM audit_logs
		WHERE school_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2
	`, schoolID, limit)
	if err != nil {
		return nil, fmt.Errorf("list school audit logs: %w", err)
	}
	defer rows.Close()

	items := make([]domain.AuditLogEntry, 0)
	for rows.Next() {
		var item domain.AuditLogEntry
		if err := rows.Scan(
			&item.ID, &item.SchoolID, &item.ActorID, &item.ActorEmail,
			&item.Action, &item.EntityType, &item.EntityID, &item.Detail, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SchoolRepository) CanManage(ctx context.Context, actorID, schoolID string) (bool, error) {
	return r.isOperator(ctx, actorID, schoolID)
}

func insertSchoolAuditLog(ctx context.Context, tx pgx.Tx, schoolID, actorID, action, entityType, entityID string, detail any) error {
	detailJSON, err := json.Marshal(detail)
	if err != nil {
		return fmt.Errorf("marshal school audit detail: %w", err)
	}
	var actorEmail string
	if err := tx.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, actorID).Scan(&actorEmail); err != nil {
		return fmt.Errorf("load school audit actor: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (school_id, actor_id, actor_email, action, entity_type, entity_id, detail)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, schoolID, actorID, actorEmail, action, entityType, entityID, string(detailJSON)); err != nil {
		return fmt.Errorf("insert school audit log: %w", err)
	}
	return nil
}

func (r *SchoolRepository) isOperator(ctx context.Context, userID, schoolID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2 AND role = 'operator' AND status = 'active'
		)
	`, userID, schoolID).Scan(&exists)
	return exists, err
}

func (r *SchoolRepository) isOperatorOrPrincipal(ctx context.Context, userID, schoolID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2
			  AND role IN ('operator', 'principal') AND status = 'active'
		)
	`, userID, schoolID).Scan(&exists)
	return exists, err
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
