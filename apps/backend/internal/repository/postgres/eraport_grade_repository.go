package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

type EReportGradeRepository struct {
	db *pgxpool.Pool
}

func NewEReportGradeRepository(db *pgxpool.Pool) *EReportGradeRepository {
	return &EReportGradeRepository{db: db}
}

func (r *EReportGradeRepository) Upsert(ctx context.Context, actorID, schoolID, reportCardID string, input domain.UpsertReportCardGradeRequest) (*domain.ReportCardGrade, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var grade domain.ReportCardGrade
	err = tx.QueryRow(ctx, `
		INSERT INTO report_card_grades (report_card_id, subject_id, teacher_user_id, score, predicate, description)
		SELECT $1, $2, $3, $4, $5, $6
		WHERE EXISTS (
			SELECT 1 FROM school_memberships
			WHERE school_id = $7 AND user_id = $3 AND role = 'teacher' AND status = 'active'
		) AND EXISTS (
			SELECT 1
			FROM report_cards rc
			JOIN report_periods rp ON rp.id = rc.report_period_id
			JOIN class_students cs ON cs.id = rc.class_student_id AND cs.school_id = rp.school_id
			JOIN school_classes sc ON sc.id = cs.class_id AND sc.school_id = rp.school_id AND sc.academic_year_id = rp.academic_year_id
			JOIN class_subject_teachers cst ON cst.school_id = rp.school_id AND cst.class_id = cs.class_id
			  AND cst.subject_id = $2 AND cst.teacher_user_id = $3
			WHERE rc.id = $1 AND rp.school_id = $7
		)
		ON CONFLICT (report_card_id, subject_id) DO UPDATE
		SET teacher_user_id = EXCLUDED.teacher_user_id,
		    score = EXCLUDED.score,
		    predicate = EXCLUDED.predicate,
		    description = EXCLUDED.description,
		    updated_at = NOW()
		RETURNING id, report_card_id, subject_id, teacher_user_id, score, predicate, description, updated_at,
		  (SELECT name FROM school_subjects WHERE id = report_card_grades.subject_id)
	`, reportCardID, input.SubjectID, actorID, *input.Score, input.Predicate, input.Description, schoolID).Scan(
		&grade.ID, &grade.ReportCardID, &grade.SubjectID, &grade.TeacherID,
		&grade.Score, &grade.Predicate, &grade.Description, &grade.UpdatedAt, &grade.SubjectName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrGradeAccessDenied
	}
	if err != nil {
		return nil, err
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "report_card_grade_upserted", "report_card_grade", grade.ID, map[string]string{
		"report_card_id": reportCardID,
		"subject_id":     grade.SubjectID,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &grade, nil
}

func (r *EReportGradeRepository) List(ctx context.Context, actorID, schoolID, reportCardID string) ([]domain.ReportCardGrade, error) {
	if err := requireReportRead(ctx, r.db, actorID, schoolID, reportCardID, domain.ErrGradeAccessDenied); err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT rcg.id, rcg.report_card_id, rcg.subject_id, rcg.teacher_user_id,
		       rcg.score, rcg.predicate, rcg.description, rcg.updated_at, ss.name
		`+reportCardJoins+`
		JOIN report_card_grades rcg ON rcg.report_card_id = rc.id
		JOIN school_subjects ss ON ss.id = rcg.subject_id AND ss.school_id = rp.school_id
		WHERE rp.school_id = $1 AND rc.id = $2 AND `+reportAccess("$3", true)+`
		ORDER BY rcg.subject_id
	`, schoolID, reportCardID, actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.ReportCardGrade, 0)
	for rows.Next() {
		var grade domain.ReportCardGrade
		if err := rows.Scan(&grade.ID, &grade.ReportCardID, &grade.SubjectID, &grade.TeacherID, &grade.Score, &grade.Predicate, &grade.Description, &grade.UpdatedAt, &grade.SubjectName); err != nil {
			return nil, err
		}
		result = append(result, grade)
	}
	return result, rows.Err()
}
