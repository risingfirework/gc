package postgres

import (
	"context"
	"errors"
	"strconv"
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

func (r *EReportCardRepository) GenerateCards(ctx context.Context, actorID, schoolID string, input domain.GenerateReportCardsRequest) (*domain.GenerateReportCardsResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Serialize generation with class transfers, which lock the same school row.
	var lockedID string
	err = tx.QueryRow(ctx, `
		SELECT s.id FROM schools s
		JOIN report_periods rp ON rp.school_id = s.id AND rp.id = $3
		JOIN school_classes sc ON sc.school_id = s.id AND sc.id = $4
			AND sc.academic_year_id = rp.academic_year_id
		WHERE s.id = $1 AND EXISTS (
			SELECT 1 FROM school_memberships
			WHERE school_id = s.id AND user_id = $2 AND role = 'operator' AND status = 'active'
		)
		FOR UPDATE OF s
	`, schoolID, actorID, input.PeriodID, input.ClassID).Scan(&lockedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrReportCardAccessDenied
	}
	if err != nil {
		return nil, err
	}

	var result domain.GenerateReportCardsResult
	err = tx.QueryRow(ctx, `
		WITH students AS (
			SELECT cs.id, cs.student_user_id
			FROM class_students cs
			WHERE cs.school_id = $1 AND cs.class_id = $3 AND cs.status = 'active'
			  AND EXISTS (SELECT 1 FROM school_memberships sm
			    WHERE sm.school_id = cs.school_id AND sm.user_id = cs.student_user_id
			      AND sm.role = 'student' AND sm.status = 'active')
		), inserted AS (
			INSERT INTO report_cards (report_period_id, class_student_id)
			SELECT $2, s.id FROM students s
			WHERE NOT EXISTS (
				SELECT 1 FROM report_cards rc
				JOIN class_students old_cs ON old_cs.id = rc.class_student_id
				WHERE rc.report_period_id = $2 AND old_cs.student_user_id = s.student_user_id
			)
			ON CONFLICT (report_period_id, class_student_id) DO NOTHING
			RETURNING id
		)
		SELECT (SELECT count(*) FROM inserted),
		       (SELECT count(*) FROM students) - (SELECT count(*) FROM inserted)
	`, schoolID, input.PeriodID, input.ClassID).Scan(&result.Created, &result.Skipped)
	if err != nil {
		return nil, err
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "report_cards_generated", "report_period", input.PeriodID, map[string]string{
		"class_id": input.ClassID, "created": strconv.FormatInt(result.Created, 10), "skipped": strconv.FormatInt(result.Skipped, 10),
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *EReportCardRepository) GradeSummary(ctx context.Context, actorID, schoolID, periodID string) ([]domain.ReportGradeSummary, error) {
	var authorized bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM school_memberships WHERE school_id=$1 AND user_id=$2
		  AND status='active' AND role IN ('operator', 'principal')
	)`, schoolID, actorID).Scan(&authorized); err != nil {
		return nil, err
	}
	if !authorized {
		return nil, domain.ErrReportCardAccessDenied
	}
	rows, err := r.db.Query(ctx, `
		SELECT rp.id, rp.name, sc.id, sc.name, ss.id, ss.name, u.id, u.name,
		       count(*), avg(g.score)::float8
		`+reportCardJoins+`
		JOIN report_card_grades g ON g.report_card_id=rc.id AND g.score IS NOT NULL
		JOIN school_subjects ss ON ss.id=g.subject_id AND ss.school_id=rp.school_id
		JOIN users u ON u.id=g.teacher_user_id
		WHERE rp.school_id=$1 AND ($2 = '' OR rp.id::text=$2)
		  AND EXISTS (SELECT 1 FROM school_memberships WHERE school_id=$1 AND user_id=$3
		    AND status='active' AND role IN ('operator', 'principal'))
		GROUP BY rp.id, rp.name, sc.id, sc.name, ss.id, ss.name, u.id, u.name
		ORDER BY rp.name, sc.name, ss.name, u.name, u.id
	`, schoolID, periodID, actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.ReportGradeSummary, 0)
	for rows.Next() {
		var item domain.ReportGradeSummary
		if err := rows.Scan(&item.PeriodID, &item.PeriodName, &item.ClassID, &item.ClassName,
			&item.SubjectID, &item.SubjectName, &item.TeacherID, &item.TeacherName,
			&item.Count, &item.AverageScore); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *EReportCardRepository) CBTSummary(ctx context.Context, actorID, schoolID string) ([]domain.SchoolCBTSummary, error) {
	var authorized bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM school_memberships WHERE school_id=$1 AND user_id=$2
		  AND status='active' AND role IN ('operator', 'principal')
	)`, schoolID, actorID).Scan(&authorized); err != nil {
		return nil, err
	}
	if !authorized {
		return nil, domain.ErrReportCardAccessDenied
	}
	rows, err := r.db.Query(ctx, `
		SELECT to_char(ue.started_at AT TIME ZONE 'UTC', 'YYYY-MM'), e.id, e.title,
		       COALESCE(sc.id::text, ''), COALESCE(sc.name, 'Belum ditempatkan'),
		       COALESCE(m.id::text, ''), COALESCE(m.nama, 'Tidak ditentukan'),
		       COALESCE(p.publisher_id::text, ''), COALESCE(NULLIF(u.name, ''), u.email, 'Platform'),
		       count(*), avg(ue.total_score)::float8
		FROM user_exams ue
		JOIN exams e ON e.id=ue.exam_id
		JOIN packages p ON p.id=e.package_id AND p.exam_type='cbt'
		LEFT JOIN class_students cs ON cs.id=ue.class_student_id AND cs.school_id=ue.school_id AND cs.student_user_id=ue.user_id
		LEFT JOIN school_classes sc ON sc.id=cs.class_id AND sc.school_id=ue.school_id
		LEFT JOIN mapel m ON m.id=e.mapel_id
		LEFT JOIN users u ON u.id=p.publisher_id
		WHERE ue.school_id=$1 AND ue.status='submitted' AND ue.total_score IS NOT NULL
		  AND EXISTS (SELECT 1 FROM school_memberships WHERE school_id=$1 AND user_id=$2
		    AND status='active' AND role IN ('operator', 'principal'))
		GROUP BY 1, e.id, e.title, sc.id, sc.name, m.id, m.nama, p.publisher_id, u.name, u.email
		ORDER BY 1 DESC, e.title, sc.name, e.id
	`, schoolID, actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.SchoolCBTSummary, 0)
	for rows.Next() {
		var item domain.SchoolCBTSummary
		if err := rows.Scan(&item.Period, &item.ExamID, &item.ExamName, &item.ClassID, &item.ClassName,
			&item.SubjectID, &item.SubjectName, &item.TeacherID, &item.TeacherName,
			&item.Count, &item.AverageScore); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

var _ domain.ReportCardRepository = (*EReportCardRepository)(nil)
