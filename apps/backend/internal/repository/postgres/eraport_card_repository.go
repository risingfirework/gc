package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

type EReportCardRepository struct{ db *pgxpool.Pool }

func NewEReportCardRepository(db *pgxpool.Pool) *EReportCardRepository {
	return &EReportCardRepository{db: db}
}

const reportCardSummaryQuery = `
	SELECT rc.id, rc.report_period_id, rp.name, rp.semester,
	       u.id, u.name, COALESCE(u.nisn, ''), sc.id, sc.name,
	       rc.status, rc.created_at, rc.updated_at
	FROM report_cards rc
	JOIN report_periods rp ON rp.id = rc.report_period_id
	JOIN class_students cs ON cs.id = rc.class_student_id
	JOIN users u ON u.id = cs.student_user_id
	JOIN school_classes sc ON sc.id = cs.class_id
	JOIN school_memberships sm ON sm.school_id = rp.school_id
	WHERE rp.school_id = $1 AND sm.user_id = $2 AND sm.status = 'active'
	  AND (sm.role IN ('operator', 'teacher', 'principal') OR cs.student_user_id = $2)
`

func scanReportCard(row pgx.Row) (*domain.ReportCardSummary, error) {
	var item domain.ReportCardSummary
	err := row.Scan(
		&item.ID, &item.ReportPeriodID, &item.PeriodName, &item.Semester,
		&item.StudentID, &item.StudentName, &item.NISN, &item.ClassID, &item.ClassName,
		&item.Status, &item.CreatedAt, &item.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrReportCardAccessDenied
	}
	return &item, err
}

func (r *EReportCardRepository) ListCards(ctx context.Context, actorID, schoolID, periodID string) ([]domain.ReportCardSummary, error) {
	query := reportCardSummaryQuery
	args := []any{schoolID, actorID}
	if periodID != "" {
		query += " AND rc.report_period_id = $3"
		args = append(args, periodID)
	}
	query += " ORDER BY rp.created_at DESC, u.name, rc.id"
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.ReportCardSummary, 0)
	for rows.Next() {
		item, err := scanReportCard(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *item)
	}
	return result, rows.Err()
}

func (r *EReportCardRepository) GetCard(ctx context.Context, actorID, schoolID, cardID string) (*domain.ReportCardSummary, error) {
	return scanReportCard(r.db.QueryRow(ctx, reportCardSummaryQuery+" AND rc.id = $3", schoolID, actorID, cardID))
}

var _ domain.ReportCardRepository = (*EReportCardRepository)(nil)
