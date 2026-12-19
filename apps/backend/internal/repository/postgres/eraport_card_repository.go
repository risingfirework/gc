package postgres

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

type EReportCardRepository struct{ db *pgxpool.Pool }

func NewEReportCardRepository(db *pgxpool.Pool) *EReportCardRepository {
	return &EReportCardRepository{db: db}
}

var reportCardSummaryQuery = `
	SELECT rc.id, rc.report_period_id, rp.name, rp.semester,
	       u.id, u.name, COALESCE(u.nisn, ''), sc.id, sc.name,
	       rc.status, rc.created_at, rc.updated_at,
	       COALESCE((SELECT jsonb_agg(jsonb_build_object('id', ss.id, 'name', ss.name) ORDER BY ss.name, ss.id)
	         FROM class_subject_teachers cst
	         JOIN school_subjects ss ON ss.id = cst.subject_id AND ss.school_id = rp.school_id
	         WHERE cst.school_id = rp.school_id AND cst.class_id = cs.class_id AND cst.teacher_user_id = $2
	           AND EXISTS (SELECT 1 FROM school_memberships m WHERE m.school_id = rp.school_id AND m.user_id = $2 AND m.role = 'teacher' AND m.status = 'active')
	       ), '[]'::jsonb),
	       ` + reportAccess("$2", false) + `,
	       EXISTS (SELECT 1 FROM school_memberships m WHERE m.school_id = rp.school_id AND m.user_id = $2 AND m.role = 'teacher' AND m.status = 'active')
	         AND ` + strings.ReplaceAll(reportTeacherAssignment, ":actor", "$2") + `,
	       EXISTS (SELECT 1 FROM school_memberships m WHERE m.school_id = rp.school_id AND m.user_id = $2 AND m.role = 'principal' AND m.status = 'active'),
	       EXISTS (SELECT 1 FROM school_memberships m WHERE m.school_id = rp.school_id AND m.user_id = $2 AND m.role IN ('operator', 'principal') AND m.status = 'active')
	` + reportCardJoins + `
	JOIN users u ON u.id = cs.student_user_id
	WHERE rp.school_id = $1 AND ` + reportAccess("$2", true)

func scanReportCard(row pgx.Row) (*domain.ReportCardSummary, error) {
	var item domain.ReportCardSummary
	err := row.Scan(
		&item.ID, &item.ReportPeriodID, &item.PeriodName, &item.Semester,
		&item.StudentID, &item.StudentName, &item.NISN, &item.ClassID, &item.ClassName,
		&item.Status, &item.CreatedAt, &item.UpdatedAt,
		&item.EditableSubjects, &item.CanEditComponents, &item.CanApproveTeacher,
		&item.CanApprovePrincipal, &item.CanIssueDocument,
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
