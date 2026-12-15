package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

type EReportDocumentRepository struct{ db *pgxpool.Pool }

func NewEReportDocumentRepository(db *pgxpool.Pool) *EReportDocumentRepository {
	return &EReportDocumentRepository{db: db}
}

func (r *EReportDocumentRepository) BuildReportPayload(ctx context.Context, schoolID, cardID string) (domain.ReportDocumentPayload, error) {
	var payload domain.ReportDocumentPayload
	var gradesJSON []byte
	err := r.db.QueryRow(ctx, `
		SELECT u.name,
		       COALESCE(u.nisn, ''),
		       c.name,
		       COALESCE((
		         SELECT jsonb_agg(jsonb_build_object(
		           'subject', ss.name, 'score', rcg.score, 'predicate', rcg.predicate
		         ) ORDER BY ss.name)
		         FROM report_card_grades rcg
		         JOIN school_subjects ss ON ss.id = rcg.subject_id
		         WHERE rcg.report_card_id = rc.id
		       ), '[]'::jsonb),
		       COALESCE((
		         SELECT 'Sakit: ' || sick_days || ', Izin: ' || permission_days || ', Alpa: ' || absent_days
		         FROM report_card_attendance WHERE report_card_id = rc.id
		       ), 'Sakit: 0, Izin: 0, Alpa: 0'),
		       COALESCE((
		         SELECT string_agg(note_type || ': ' || content, '; ' ORDER BY note_type)
		         FROM report_card_notes WHERE report_card_id = rc.id
		       ), '')
		FROM report_cards rc
		JOIN class_students cs ON cs.id = rc.class_student_id
		JOIN users u ON u.id = cs.student_user_id
		JOIN school_classes c ON c.id = cs.class_id
		JOIN report_periods rp ON rp.id = rc.report_period_id
		WHERE rc.id = $1 AND rp.school_id = $2 AND rc.status = 'approved'
	`, cardID, schoolID).Scan(&payload.StudentName, &payload.NISN, &payload.ClassName, &gradesJSON, &payload.Attendance, &payload.Notes)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ReportDocumentPayload{}, domain.ErrDocumentAccessDenied
	}

	if err != nil {
		return domain.ReportDocumentPayload{}, err
	}
	if err := json.Unmarshal(gradesJSON, &payload.Grades); err != nil {
		return domain.ReportDocumentPayload{}, err
	}
	return payload, nil
}

func (r *EReportDocumentRepository) FindActiveByCard(ctx context.Context, actorID, schoolID, cardID string) (*domain.IssuedDocument, error) {
	var item domain.IssuedDocument
	err := r.db.QueryRow(ctx, `
		SELECT d.id, d.school_id, COALESCE(d.report_card_id::text,''), d.document_type,
		       d.document_number, d.title, d.school_level, d.barcode_token,
		       d.content_hash, d.issued_at, d.revoked_at, d.payload_json
		FROM issued_documents d
		JOIN school_memberships sm ON sm.school_id = d.school_id
		WHERE d.school_id = $1 AND d.report_card_id = $2 AND d.revoked_at IS NULL
		  AND sm.user_id = $3 AND sm.role IN ('operator', 'principal') AND sm.status = 'active'
		ORDER BY d.issued_at DESC
		LIMIT 1
	`, schoolID, cardID, actorID).Scan(
		&item.ID, &item.SchoolID, &item.ReportCardID, &item.DocumentType,
		&item.DocumentNumber, &item.Title, &item.SchoolLevel, &item.BarcodeToken,
		&item.ContentHash, &item.IssuedAt, &item.RevokedAt, &item.Payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *EReportDocumentRepository) IssueReportCard(ctx context.Context, actorID, schoolID, cardID string, input domain.IssueReportDocumentRequest) (*domain.IssuedDocument, error) {
	if input.DocumentNumber == "" || input.BarcodeToken == "" || input.ContentHash == "" {
		return nil, domain.ErrDocumentAccessDenied
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var item domain.IssuedDocument
	err = tx.QueryRow(ctx, `
		INSERT INTO issued_documents (school_id, report_card_id, document_type, document_number, title, school_level, barcode_token, content_hash, payload_json)
			SELECT $1, $2, 'report_card', $3, $4, $5, $6, $7, $8
		WHERE EXISTS (
			SELECT 1 FROM school_memberships WHERE school_id=$1 AND user_id=$9 AND role IN ('operator','principal') AND status='active'
		) AND EXISTS (
			SELECT 1 FROM report_cards rc JOIN report_periods rp ON rp.id=rc.report_period_id
			WHERE rc.id=$2 AND rp.school_id=$1 AND rc.status='approved'
		) AND (SELECT COUNT(*) FROM report_card_approvals WHERE report_card_id=$2 AND role IN ('teacher','principal') AND status='approved') = 2
		RETURNING id, school_id, report_card_id, document_type, document_number, title, school_level, barcode_token, content_hash, issued_at, revoked_at, payload_json
	`, schoolID, cardID, input.DocumentNumber, input.Title, input.SchoolLevel, input.BarcodeToken, input.ContentHash, mustJSON(input.Payload), actorID).Scan(
		&item.ID, &item.SchoolID, &item.ReportCardID, &item.DocumentType, &item.DocumentNumber,
		&item.Title, &item.SchoolLevel, &item.BarcodeToken, &item.ContentHash, &item.IssuedAt, &item.RevokedAt, &item.Payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrDocumentAccessDenied
	}
	if err != nil {
		return nil, err
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "report_card_document_issued", "issued_document", item.ID, map[string]string{
		"report_card_id": cardID,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *EReportDocumentRepository) FindByToken(ctx context.Context, token string) (*domain.IssuedDocument, error) {
	var item domain.IssuedDocument
	err := r.db.QueryRow(ctx, `
		SELECT id, school_id, COALESCE(report_card_id::text,''), document_type, document_number,
		       title, school_level, barcode_token, content_hash, issued_at, revoked_at, payload_json
		FROM issued_documents WHERE barcode_token=$1 AND revoked_at IS NULL
	`, token).Scan(&item.ID, &item.SchoolID, &item.ReportCardID, &item.DocumentType, &item.DocumentNumber,
		&item.Title, &item.SchoolLevel, &item.BarcodeToken, &item.ContentHash, &item.IssuedAt, &item.RevokedAt, &item.Payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrDocumentNotFound
	}
	return &item, err
}

func mustJSON(value domain.ReportDocumentPayload) []byte {
	data, _ := json.Marshal(value)
	return data
}
