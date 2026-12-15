package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

type EReportRepository struct {
	db *pgxpool.Pool
}

func NewEReportRepository(db *pgxpool.Pool) *EReportRepository {
	return &EReportRepository{db: db}
}

func (r *EReportRepository) CreatePeriod(ctx context.Context, actorID, schoolID string, input domain.CreateReportPeriodRequest) (*domain.ReportPeriod, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var period domain.ReportPeriod
	err = tx.QueryRow(ctx, `
		WITH authorized AS (
			SELECT 1 FROM school_memberships
			WHERE school_id = $1 AND user_id = $2 AND role = 'operator' AND status = 'active'
		)
		INSERT INTO report_periods (school_id, academic_year_id, name, semester, starts_on, ends_on)
		SELECT $1, $3, $4, $5, NULLIF($6, '')::date, NULLIF($7, '')::date
		WHERE EXISTS (SELECT 1 FROM authorized)
		RETURNING id, school_id, academic_year_id, name, semester, status,
		          COALESCE(starts_on::text, ''), COALESCE(ends_on::text, ''),
		          created_at, updated_at
	`, schoolID, actorID, input.AcademicYearID, input.Name, input.Semester, input.StartsOn, input.EndsOn).Scan(
		&period.ID, &period.SchoolID, &period.AcademicYearID, &period.Name,
		&period.Semester, &period.Status, &period.StartsOn, &period.EndsOn,
		&period.CreatedAt, &period.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrReportPeriodAccessDenied
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, domain.ErrReportPeriodExists
		}
		return nil, err
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "report_period_created", "report_period", period.ID, map[string]string{
		"academic_year_id": period.AcademicYearID,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &period, nil
}

func (r *EReportRepository) ListPeriods(ctx context.Context, actorID, schoolID string) ([]domain.ReportPeriod, error) {
	rows, err := r.db.Query(ctx, `
		SELECT rp.id, rp.school_id, rp.academic_year_id, rp.name, rp.semester, rp.status,
		       COALESCE(rp.starts_on::text, ''), COALESCE(rp.ends_on::text, ''),
		       rp.created_at, rp.updated_at
		FROM report_periods rp
		JOIN school_memberships sm ON sm.school_id = rp.school_id
		WHERE rp.school_id = $1 AND sm.user_id = $2 AND sm.status = 'active'
		ORDER BY rp.created_at DESC, rp.id
	`, schoolID, actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.ReportPeriod, 0)
	for rows.Next() {
		var period domain.ReportPeriod
		if err := rows.Scan(&period.ID, &period.SchoolID, &period.AcademicYearID, &period.Name, &period.Semester, &period.Status, &period.StartsOn, &period.EndsOn, &period.CreatedAt, &period.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, period)
	}
	return result, rows.Err()
}
