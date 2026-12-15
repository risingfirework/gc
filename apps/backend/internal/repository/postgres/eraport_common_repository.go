package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

type EReportCommonRepository struct{ db *pgxpool.Pool }

func NewEReportCommonRepository(db *pgxpool.Pool) *EReportCommonRepository {
	return &EReportCommonRepository{db: db}
}

func (r *EReportCommonRepository) UpsertAttendance(ctx context.Context, actorID, schoolID, cardID string, input domain.UpsertAttendanceRequest) (*domain.ReportAttendance, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var item domain.ReportAttendance
	err = tx.QueryRow(ctx, `
		INSERT INTO report_card_attendance (report_card_id, sick_days, permission_days, absent_days, note)
		SELECT $1, $4, $5, $6, $7
		WHERE EXISTS (
			SELECT 1 FROM school_memberships
			WHERE school_id = $2 AND user_id = $3 AND role IN ('operator','teacher','principal') AND status = 'active'
		) AND EXISTS (
			SELECT 1 FROM report_cards rc JOIN report_periods rp ON rp.id = rc.report_period_id
			WHERE rc.id = $1 AND rp.school_id = $2
		)
		ON CONFLICT (report_card_id) DO UPDATE SET sick_days=EXCLUDED.sick_days,
		  permission_days=EXCLUDED.permission_days, absent_days=EXCLUDED.absent_days,
		  note=EXCLUDED.note, updated_at=NOW()
		RETURNING report_card_id, sick_days, permission_days, absent_days, note, updated_at
	`, cardID, schoolID, actorID, input.SickDays, input.PermissionDays, input.AbsentDays, input.Note).Scan(
		&item.ReportCardID, &item.SickDays, &item.PermissionDays, &item.AbsentDays, &item.Note, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "report_card_attendance_updated", "report_card_attendance", cardID, nil); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *EReportCommonRepository) UpsertExtracurricular(ctx context.Context, actorID, schoolID, cardID string, input domain.UpsertExtracurricularRequest) (*domain.ReportExtracurricular, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var item domain.ReportExtracurricular
	err = tx.QueryRow(ctx, `
		INSERT INTO report_card_extracurriculars (report_card_id, name, predicate, description)
		SELECT $1, $4, $5, $6
		WHERE EXISTS (SELECT 1 FROM school_memberships WHERE school_id=$2 AND user_id=$3 AND role IN ('operator','teacher','principal') AND status='active')
		  AND EXISTS (SELECT 1 FROM report_cards rc JOIN report_periods rp ON rp.id=rc.report_period_id WHERE rc.id=$1 AND rp.school_id=$2)
		ON CONFLICT (report_card_id, name) DO UPDATE SET predicate=EXCLUDED.predicate,
		  description=EXCLUDED.description, updated_at=NOW()
		RETURNING id, report_card_id, name, predicate, description, updated_at
	`, cardID, schoolID, actorID, input.Name, input.Predicate, input.Description).Scan(
		&item.ID, &item.ReportCardID, &item.Name, &item.Predicate, &item.Description, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCommonReportAccessDenied
	}
	if err != nil {
		return nil, err
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "report_card_extracurricular_upserted", "report_card_extracurricular", item.ID, map[string]string{
		"report_card_id": cardID,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *EReportCommonRepository) UpsertNote(ctx context.Context, actorID, schoolID, cardID string, input domain.UpsertReportNoteRequest) (*domain.ReportNote, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var item domain.ReportNote
	err = tx.QueryRow(ctx, `
		INSERT INTO report_card_notes (report_card_id, note_type, content, author_user_id)
		SELECT $1, $4, $5, $3
		WHERE EXISTS (SELECT 1 FROM school_memberships WHERE school_id=$2 AND user_id=$3 AND role IN ('operator','teacher','principal') AND status='active')
		  AND EXISTS (SELECT 1 FROM report_cards rc JOIN report_periods rp ON rp.id=rc.report_period_id WHERE rc.id=$1 AND rp.school_id=$2)
		ON CONFLICT (report_card_id, note_type) DO UPDATE SET content=EXCLUDED.content,
		  author_user_id=EXCLUDED.author_user_id, updated_at=NOW()
		RETURNING id, report_card_id, note_type, content, author_user_id, updated_at
	`, cardID, schoolID, actorID, input.NoteType, input.Content).Scan(
		&item.ID, &item.ReportCardID, &item.NoteType, &item.Content, &item.AuthorID, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCommonReportAccessDenied
	}
	if err != nil {
		return nil, err
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "report_card_note_upserted", "report_card_note", item.ID, map[string]string{
		"report_card_id": cardID,
		"note_type":      item.NoteType,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *EReportCommonRepository) GetAttendance(ctx context.Context, actorID, schoolID, cardID string) (*domain.ReportAttendance, error) {
	var item domain.ReportAttendance
	err := r.db.QueryRow(ctx, `
		SELECT rca.report_card_id, rca.sick_days, rca.permission_days, rca.absent_days, rca.note, rca.updated_at
		FROM report_card_attendance rca
		JOIN report_cards rc ON rc.id = rca.report_card_id
		JOIN report_periods rp ON rp.id = rc.report_period_id
		JOIN school_memberships sm ON sm.school_id = rp.school_id
		LEFT JOIN class_students cs ON cs.id = rc.class_student_id
		WHERE rca.report_card_id = $1 AND rp.school_id = $2
		  AND sm.user_id = $3 AND sm.status = 'active'
		  AND (sm.role IN ('operator', 'teacher', 'principal') OR cs.student_user_id = $3)
	`, cardID, schoolID, actorID).Scan(
		&item.ReportCardID, &item.SickDays, &item.PermissionDays, &item.AbsentDays, &item.Note, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCommonReportAccessDenied
	}
	return &item, err
}

func (r *EReportCommonRepository) ListExtracurriculars(ctx context.Context, actorID, schoolID, cardID string) ([]domain.ReportExtracurricular, error) {
	rows, err := r.db.Query(ctx, `
		SELECT rce.id, rce.report_card_id, rce.name, rce.predicate, rce.description, rce.updated_at
		FROM report_card_extracurriculars rce
		JOIN report_cards rc ON rc.id = rce.report_card_id
		JOIN report_periods rp ON rp.id = rc.report_period_id
		JOIN school_memberships sm ON sm.school_id = rp.school_id
		LEFT JOIN class_students cs ON cs.id = rc.class_student_id
		WHERE rce.report_card_id = $1 AND rp.school_id = $2
		  AND sm.user_id = $3 AND sm.status = 'active'
		  AND (sm.role IN ('operator', 'teacher', 'principal') OR cs.student_user_id = $3)
		ORDER BY rce.name, rce.id
	`, cardID, schoolID, actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.ReportExtracurricular, 0)
	for rows.Next() {
		var item domain.ReportExtracurricular
		if err := rows.Scan(&item.ID, &item.ReportCardID, &item.Name, &item.Predicate, &item.Description, &item.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *EReportCommonRepository) ListNotes(ctx context.Context, actorID, schoolID, cardID string) ([]domain.ReportNote, error) {
	rows, err := r.db.Query(ctx, `
		SELECT rcn.id, rcn.report_card_id, rcn.note_type, rcn.content, rcn.author_user_id, rcn.updated_at
		FROM report_card_notes rcn
		JOIN report_cards rc ON rc.id = rcn.report_card_id
		JOIN report_periods rp ON rp.id = rc.report_period_id
		JOIN school_memberships sm ON sm.school_id = rp.school_id
		LEFT JOIN class_students cs ON cs.id = rc.class_student_id
		WHERE rcn.report_card_id = $1 AND rp.school_id = $2
		  AND sm.user_id = $3 AND sm.status = 'active'
		  AND (sm.role IN ('operator', 'teacher', 'principal') OR cs.student_user_id = $3)
		ORDER BY rcn.note_type, rcn.id
	`, cardID, schoolID, actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.ReportNote, 0)
	for rows.Next() {
		var item domain.ReportNote
		if err := rows.Scan(&item.ID, &item.ReportCardID, &item.NoteType, &item.Content, &item.AuthorID, &item.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
