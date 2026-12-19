package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

type EReportApprovalRepository struct{ db *pgxpool.Pool }

func NewEReportApprovalRepository(db *pgxpool.Pool) *EReportApprovalRepository {
	return &EReportApprovalRepository{db: db}
}

func (r *EReportApprovalRepository) Approve(ctx context.Context, actorID, schoolID, reportCardID string, input domain.ApproveReportCardRequest) (*domain.ReportCardApproval, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var approval domain.ReportCardApproval
	var approvedAt *time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO report_card_approvals (report_card_id, approver_user_id, role, status, comment, approved_at)
		SELECT $1, $2, $3::text, $4::text, $5, CASE WHEN $4::text = 'approved' THEN NOW() ELSE NULL END
		WHERE EXISTS (
			SELECT 1 FROM school_memberships
			WHERE school_id = $6 AND user_id = $2 AND role = $3::text AND status = 'active'
		) AND EXISTS (
			SELECT 1 FROM report_cards rc
			JOIN report_periods rp ON rp.id = rc.report_period_id
			JOIN class_students cs ON cs.id = rc.class_student_id AND cs.school_id = rp.school_id
			JOIN school_classes sc ON sc.id = cs.class_id AND sc.school_id = rp.school_id AND sc.academic_year_id = rp.academic_year_id
			WHERE rc.id = $1 AND rp.school_id = $6
			  AND ($3::text <> 'teacher' OR EXISTS (
			    SELECT 1 FROM class_subject_teachers cst
			    WHERE cst.school_id = rp.school_id AND cst.class_id = cs.class_id AND cst.teacher_user_id = $2
			  ))
		) AND (
			$3::text <> 'principal' OR EXISTS (
				SELECT 1 FROM report_card_approvals previous
				WHERE previous.report_card_id = $1
				  AND previous.role = 'teacher'
				  AND previous.status = 'approved'
			)
		)
		ON CONFLICT (report_card_id, role) DO UPDATE
		SET approver_user_id = EXCLUDED.approver_user_id, status = EXCLUDED.status,
		    comment = EXCLUDED.comment, approved_at = EXCLUDED.approved_at
		RETURNING id, report_card_id, approver_user_id, role, status, comment, approved_at
	`, reportCardID, actorID, input.Role, input.Status, input.Comment, schoolID).Scan(
		&approval.ID, &approval.ReportCardID, &approval.ApproverID, &approval.Role,
		&approval.Status, &approval.Comment, &approvedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrApprovalAccessDenied
	}
	if err != nil {
		return nil, err
	}
	approval.ApprovedAt = approvedAt
	status := "teacher_review"
	if input.Status == "approved" && input.Role == "teacher" {
		status = "principal_review"
	}
	if input.Status == "approved" && input.Role == "principal" {
		status = "approved"
	}
	if input.Status == "rejected" && input.Role == "teacher" {
		status = "draft"
	}
	if input.Status == "rejected" && input.Role == "principal" {
		status = "teacher_review"
	}
	if _, err = tx.Exec(ctx, `UPDATE report_cards SET status = $2, updated_at = NOW() WHERE id = $1`, reportCardID, status); err != nil {
		return nil, err
	}
	if input.Role == "teacher" {
		title := "Raport menunggu approval kepala sekolah"
		body := "Raport sudah ditinjau guru dan menunggu persetujuan kepala sekolah."
		if input.Status == "rejected" {
			title = "Raport perlu diperbaiki"
			body = "Raport ditolak pada tahap review guru: " + input.Comment
		}
		if _, err = tx.Exec(ctx, `
			INSERT INTO notifications (user_id, title, body, link)
			SELECT sm.user_id, $1, $2, '/sekolah/rapor/' || $3::text || '?school_id=' || $4::text
			FROM school_memberships sm
			WHERE sm.school_id = $4::uuid AND sm.role = 'principal' AND sm.status = 'active' AND sm.user_id <> $5::uuid
		`, title, body, reportCardID, schoolID, actorID); err != nil {
			return nil, err
		}
	} else {
		title := "Raport disetujui kepala sekolah"
		body := "Raport sudah disetujui kepala sekolah dan siap diterbitkan."
		if input.Status == "rejected" {
			title = "Raport perlu diperbaiki"
			body = "Raport ditolak kepala sekolah: " + input.Comment
		}
		if _, err = tx.Exec(ctx, `
			INSERT INTO notifications (user_id, title, body, link)
			SELECT previous.approver_user_id, $1, $2, '/sekolah/rapor/' || $3::text || '?school_id=' || $4::text
			FROM report_card_approvals previous
			WHERE previous.report_card_id = $3::uuid AND previous.role = 'teacher' AND previous.approver_user_id <> $5::uuid
		`, title, body, reportCardID, schoolID, actorID); err != nil {
			return nil, err
		}
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "report_card_approval_updated", "report_card_approval", approval.ID, map[string]string{
		"report_card_id": reportCardID,
		"role":           approval.Role,
		"status":         approval.Status,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &approval, nil
}

func (r *EReportApprovalRepository) List(ctx context.Context, actorID, schoolID, reportCardID string) ([]domain.ReportCardApproval, error) {
	if err := requireReportRead(ctx, r.db, actorID, schoolID, reportCardID, domain.ErrApprovalAccessDenied); err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT a.id, a.report_card_id, a.approver_user_id, a.role, a.status, a.comment, a.approved_at
		`+reportCardJoins+`
		JOIN report_card_approvals a ON a.report_card_id = rc.id
		WHERE rp.school_id = $1 AND rc.id = $2 AND `+reportAccess("$3", true)+`
		ORDER BY a.role
	`, schoolID, reportCardID, actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.ReportCardApproval, 0)
	for rows.Next() {
		var item domain.ReportCardApproval
		if err := rows.Scan(&item.ID, &item.ReportCardID, &item.ApproverID, &item.Role, &item.Status, &item.Comment, &item.ApprovedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
