package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"tka/apps/backend/internal/domain"
)

func lockSchoolCapacity(ctx context.Context, tx pgx.Tx, schoolID string) error {
	var id string
	err := tx.QueryRow(ctx, `SELECT id FROM schools WHERE id=$1 FOR UPDATE`, schoolID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrSchoolNotFound
	}
	if err != nil {
		return fmt.Errorf("lock school capacity: %w", err)
	}
	return nil
}

func checkSchoolCapacity(ctx context.Context, tx pgx.Tx, schoolID, role string) error {
	var allowed bool
	err := tx.QueryRow(ctx, `
		SELECT COALESCE((
			SELECT expires_at > clock_timestamp() AND
			       (SELECT COUNT(*) FROM school_memberships
			        WHERE school_id=$1 AND role=$2 AND status='active') <=
			       CASE WHEN $2='student' THEN student_limit ELSE teacher_limit END
			FROM school_subscriptions WHERE school_id=$1
		), TRUE)`, schoolID, role).Scan(&allowed)
	if err != nil {
		return fmt.Errorf("check school capacity: %w", err)
	}
	if !allowed {
		return domain.ErrSchoolCapacityExceeded
	}
	return nil
}

func (r *SchoolRepository) ListSubscriptions(ctx context.Context) ([]domain.SchoolSubscription, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.name, s.status, s.branding_locked, sub.school_id IS NOT NULL, COALESCE(sub.plan_name, ''),
		       COALESCE(sub.student_limit, 0), COALESCE(sub.teacher_limit, 0), sub.expires_at,
		       COUNT(*) FILTER (WHERE m.role='student' AND m.status='active'),
		       COUNT(*) FILTER (WHERE m.role='teacher' AND m.status='active')
		FROM schools s
		LEFT JOIN school_subscriptions sub ON sub.school_id=s.id
		LEFT JOIN school_memberships m ON m.school_id=s.id
		GROUP BY s.id, sub.school_id
		ORDER BY s.name, s.id`)
	if err != nil {
		return nil, fmt.Errorf("list school subscriptions: %w", err)
	}
	defer rows.Close()
	items := make([]domain.SchoolSubscription, 0)
	for rows.Next() {
		var item domain.SchoolSubscription
		if err := rows.Scan(&item.SchoolID, &item.SchoolName, &item.Status, &item.BrandingLocked, &item.Configured, &item.PlanName,
			&item.StudentLimit, &item.TeacherLimit, &item.ExpiresAt, &item.Students, &item.Teachers); err != nil {
			return nil, fmt.Errorf("scan school subscription: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SchoolRepository) ListRegistrations(ctx context.Context) ([]domain.SchoolRegistrationEntry, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.name, COALESCE(s.npsn, ''), COALESCE(s.slug, ''), s.address, s.phone, s.email,
		       COALESCE(op.school_level, ''), s.status, s.created_at,
		       COALESCE(op.id::text, ''), COALESCE(op.name, ''), COALESCE(op.email, ''), COALESCE(op.phone, ''),
		       COUNT(DISTINCT m.id) FILTER (WHERE m.role='student' AND m.status='active'),
		       COUNT(DISTINCT m.id) FILTER (WHERE m.role='teacher' AND m.status='active'),
		       sub.school_id IS NOT NULL
		FROM schools s
		LEFT JOIN LATERAL (
			SELECT u.id, u.name, u.email, u.phone, u.school_level
			FROM school_memberships sm
			JOIN users u ON u.id = sm.user_id
			WHERE sm.school_id = s.id AND sm.role = 'operator' AND sm.status = 'active'
			ORDER BY sm.created_at
			LIMIT 1
		) op ON TRUE
		LEFT JOIN school_memberships m ON m.school_id = s.id
		LEFT JOIN school_subscriptions sub ON sub.school_id = s.id
		GROUP BY s.id, op.id, op.name, op.email, op.phone, op.school_level, sub.school_id
		ORDER BY s.created_at DESC, s.name, s.id`)
	if err != nil {
		return nil, fmt.Errorf("list school registrations: %w", err)
	}
	defer rows.Close()
	items := make([]domain.SchoolRegistrationEntry, 0)
	for rows.Next() {
		var item domain.SchoolRegistrationEntry
		if err := rows.Scan(&item.SchoolID, &item.SchoolName, &item.NPSN, &item.Slug, &item.Address,
			&item.Phone, &item.SchoolEmail, &item.SchoolLevel, &item.Status, &item.CreatedAt,
			&item.OperatorID, &item.OperatorName, &item.OperatorEmail, &item.OperatorPhone,
			&item.Students, &item.Teachers, &item.SubscriptionOn); err != nil {
			return nil, fmt.Errorf("scan school registration: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SchoolRepository) SetSubscription(ctx context.Context, actorID, schoolID string, input domain.SchoolSubscriptionInput) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockSchoolCapacity(ctx, tx, schoolID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO school_subscriptions (school_id, plan_name, student_limit, teacher_limit, expires_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (school_id) DO UPDATE SET plan_name=EXCLUDED.plan_name,
			student_limit=EXCLUDED.student_limit, teacher_limit=EXCLUDED.teacher_limit,
			expires_at=EXCLUDED.expires_at, updated_at=NOW()`,
		schoolID, input.PlanName, input.StudentLimit, input.TeacherLimit, input.ExpiresAt)
	if err != nil {
		return fmt.Errorf("set school subscription: %w", err)
	}
	// Simpan jejak perubahan paket (Aturan Bisnis #10): nilai baru setelah upsert.
	if _, err := tx.Exec(ctx, `
		INSERT INTO school_subscription_events (school_id, action, plan_name, student_limit, teacher_limit, expires_at, changed_by)
		VALUES ($1, 'configured', $2, $3, $4, $5, $6)`,
		schoolID, input.PlanName, input.StudentLimit, input.TeacherLimit, input.ExpiresAt, actorID); err != nil {
		return fmt.Errorf("record subscription event: %w", err)
	}
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_subscription_updated", "school_subscription", schoolID, map[string]any{
		"plan_name": input.PlanName, "student_limit": *input.StudentLimit,
		"teacher_limit": *input.TeacherLimit, "expires_at": input.ExpiresAt,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// HasActivePlan melaporkan sekolah yang punya langganan belum kedaluwarsa.
func (r *SchoolRepository) HasActivePlan(ctx context.Context, schoolID string) (bool, error) {
	var active bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM school_subscriptions WHERE school_id=$1 AND expires_at > clock_timestamp())`,
		schoolID).Scan(&active)
	if err != nil {
		return false, fmt.Errorf("check active school plan: %w", err)
	}
	return active, nil
}

// SetSchoolStatus mengubah status tenant oleh admin platform dengan urutan
// legal: active <-> suspended, active|suspended -> archived, archived -> active
// (reactivasi eksplisit). Transisi lain ditolak.
func (r *SchoolRepository) SetSchoolStatus(ctx context.Context, actorID, schoolID, status string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var current string
	err = tx.QueryRow(ctx, `SELECT status FROM schools WHERE id=$1 FOR UPDATE`, schoolID).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrSchoolNotFound
	}
	if err != nil {
		return err
	}
	allowed := (current == "active" && (status == "suspended" || status == "archived")) ||
		(current == "suspended" && (status == "active" || status == "archived")) ||
		(current == "archived" && status == "active") ||
		(current == "pending" && (status == "active" || status == "archived")) ||
		(current == status)
	if !allowed {
		return domain.ErrInvalidSchoolStatus
	}
	if current == status {
		return tx.Commit(ctx)
	}
	if _, err := tx.Exec(ctx, `UPDATE schools SET status=$1, updated_at=NOW() WHERE id=$2`, status, schoolID); err != nil {
		return err
	}
	if status == "archived" {
		if _, err := tx.Exec(ctx, `INSERT INTO school_subscription_events (school_id, action, changed_by) VALUES ($1,'removed',$2)`, schoolID, actorID); err != nil {
			return fmt.Errorf("record subscription removal: %w", err)
		}
	}
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_status_changed", "school", schoolID, map[string]string{
		"previous_status": current, "status": status,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *SchoolRepository) ListSubscriptionEvents(ctx context.Context, schoolID string) ([]domain.SchoolSubscriptionEvent, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id::text, school_id::text, action, plan_name, student_limit, teacher_limit, expires_at, changed_at
		FROM school_subscription_events WHERE school_id=$1
		ORDER BY changed_at DESC, id DESC LIMIT 100`, schoolID)
	if err != nil {
		return nil, fmt.Errorf("list subscription events: %w", err)
	}
	defer rows.Close()
	items := make([]domain.SchoolSubscriptionEvent, 0)
	for rows.Next() {
		var item domain.SchoolSubscriptionEvent
		if err := rows.Scan(&item.ID, &item.SchoolID, &item.Action, &item.PlanName, &item.StudentLimit, &item.TeacherLimit, &item.ExpiresAt, &item.ChangedAt); err != nil {
			return nil, fmt.Errorf("scan subscription event: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SchoolRepository) ListInvoices(ctx context.Context, schoolID string) ([]domain.SchoolInvoice, error) {
	query := `
		SELECT i.id::text, i.school_id::text, s.name, i.invoice_number, i.plan_name,
		       i.student_limit, i.teacher_limit, i.amount_idr, i.period_end, i.status,
		       i.payment_reference, i.note, i.issued_at, i.reconciled_at
		FROM school_invoices i
		JOIN schools s ON s.id = i.school_id`
	args := []any{}
	if schoolID != "" {
		query += ` WHERE i.school_id = $1`
		args = append(args, schoolID)
	}
	query += ` ORDER BY i.issued_at DESC, i.id DESC`
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list school invoices: %w", err)
	}
	defer rows.Close()
	items := make([]domain.SchoolInvoice, 0)
	for rows.Next() {
		var item domain.SchoolInvoice
		if err := rows.Scan(&item.ID, &item.SchoolID, &item.SchoolName, &item.InvoiceNumber, &item.PlanName,
			&item.StudentLimit, &item.TeacherLimit, &item.AmountIDR, &item.PeriodEnd, &item.Status,
			&item.PaymentReference, &item.Note, &item.IssuedAt, &item.ReconciledAt); err != nil {
			return nil, fmt.Errorf("scan school invoice: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

const invoiceColumns = `
		SELECT i.id::text, i.school_id::text, s.name, i.invoice_number, i.plan_name,
		       i.student_limit, i.teacher_limit, i.amount_idr, i.period_end, i.status,
		       i.payment_reference, i.note, i.issued_at, i.reconciled_at
		FROM school_invoices i
		JOIN schools s ON s.id = i.school_id`

func scanSchoolInvoice(row pgx.Row) (domain.SchoolInvoice, error) {
	var item domain.SchoolInvoice
	err := row.Scan(&item.ID, &item.SchoolID, &item.SchoolName, &item.InvoiceNumber, &item.PlanName,
		&item.StudentLimit, &item.TeacherLimit, &item.AmountIDR, &item.PeriodEnd, &item.Status,
		&item.PaymentReference, &item.Note, &item.IssuedAt, &item.ReconciledAt)
	return item, err
}

func (r *SchoolRepository) GetInvoice(ctx context.Context, invoiceID string) (*domain.SchoolInvoice, error) {
	item, err := scanSchoolInvoice(r.db.QueryRow(ctx, invoiceColumns+` WHERE i.id=$1`, invoiceID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSchoolInvoiceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get school invoice: %w", err)
	}
	return &item, nil
}

func (r *SchoolRepository) IssueInvoice(ctx context.Context, actorID, schoolID string, input domain.IssueSchoolInvoiceInput) (*domain.SchoolInvoice, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockSchoolCapacity(ctx, tx, schoolID); err != nil {
		return nil, err
	}
	var planName string
	var studentLimit, teacherLimit int
	var periodEnd time.Time
	err = tx.QueryRow(ctx, `
		SELECT plan_name, student_limit, teacher_limit, expires_at
		FROM school_subscriptions WHERE school_id=$1`, schoolID).Scan(&planName, &studentLimit, &teacherLimit, &periodEnd)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrInvalidSchoolSubscription
	}
	if err != nil {
		return nil, fmt.Errorf("load school subscription for invoice: %w", err)
	}
	var invoice domain.SchoolInvoice
	err = tx.QueryRow(ctx, `
		INSERT INTO school_invoices (
			school_id, invoice_number, plan_name, student_limit, teacher_limit, amount_idr,
			period_end, status, note, issued_by
		) VALUES (
			$1, 'INV-' || to_char(clock_timestamp() AT TIME ZONE 'UTC', 'YYYYMMDD') || '-' ||
			lpad(nextval('school_invoice_number_seq')::text, 6, '0'),
			$2, $3, $4, $5, $6, 'issued', $7, $8
		)
		RETURNING id::text, school_id::text, invoice_number, plan_name, student_limit, teacher_limit,
		          amount_idr, period_end, status, payment_reference, note, issued_at, reconciled_at`,
		schoolID, planName, studentLimit, teacherLimit, *input.AmountIDR, periodEnd, input.Note, actorID).Scan(
		&invoice.ID, &invoice.SchoolID, &invoice.InvoiceNumber, &invoice.PlanName, &invoice.StudentLimit,
		&invoice.TeacherLimit, &invoice.AmountIDR, &invoice.PeriodEnd, &invoice.Status, &invoice.PaymentReference,
		&invoice.Note, &invoice.IssuedAt, &invoice.ReconciledAt)
	if err != nil {
		if schoolInvoiceOpenConflict(err) {
			return nil, domain.ErrSchoolInvoiceConflict
		}
		return nil, fmt.Errorf("issue school invoice: %w", err)
	}
	if err := tx.QueryRow(ctx, `SELECT name FROM schools WHERE id=$1`, schoolID).Scan(&invoice.SchoolName); err != nil {
		return nil, err
	}
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_invoice_issued", "school_invoice", invoice.ID, map[string]any{
		"invoice_number": invoice.InvoiceNumber, "amount_idr": invoice.AmountIDR, "plan_name": invoice.PlanName,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &invoice, nil
}

func (r *SchoolRepository) ReconcileInvoice(ctx context.Context, actorID, invoiceID string, input domain.ReconcileSchoolInvoiceInput) (*domain.SchoolInvoice, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var invoice domain.SchoolInvoice
	var current string
	err = tx.QueryRow(ctx, `
		SELECT i.id::text, i.school_id::text, s.name, i.invoice_number, i.plan_name, i.student_limit,
		       i.teacher_limit, i.amount_idr, i.period_end, i.status, i.payment_reference, i.note,
		       i.issued_at, i.reconciled_at
		FROM school_invoices i
		JOIN schools s ON s.id = i.school_id
		WHERE i.id=$1 FOR UPDATE OF i`, invoiceID).Scan(
		&invoice.ID, &invoice.SchoolID, &invoice.SchoolName, &invoice.InvoiceNumber, &invoice.PlanName,
		&invoice.StudentLimit, &invoice.TeacherLimit, &invoice.AmountIDR, &invoice.PeriodEnd, &current,
		&invoice.PaymentReference, &invoice.Note, &invoice.IssuedAt, &invoice.ReconciledAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSchoolInvoiceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock school invoice: %w", err)
	}
	if current != domain.SchoolInvoiceIssued {
		return nil, domain.ErrSchoolInvoiceConflict
	}
	err = tx.QueryRow(ctx, `
		UPDATE school_invoices
		SET status=$2, payment_reference=$3, note=$4, reconciled_by=$5, reconciled_at=clock_timestamp()
		WHERE id=$1
		RETURNING status, payment_reference, note, reconciled_at`,
		invoiceID, input.Status, input.PaymentReference, input.Note, actorID).Scan(
		&invoice.Status, &invoice.PaymentReference, &invoice.Note, &invoice.ReconciledAt)
	if err != nil {
		return nil, fmt.Errorf("reconcile school invoice: %w", err)
	}
	action := "school_invoice_paid"
	if input.Status == domain.SchoolInvoiceVoid {
		action = "school_invoice_voided"
	}
	if err := insertTenantAuditLog(ctx, tx, invoice.SchoolID, actorID, action, "school_invoice", invoice.ID, map[string]any{
		"invoice_number": invoice.InvoiceNumber, "status": invoice.Status, "payment_reference": invoice.PaymentReference,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &invoice, nil
}

func schoolInvoiceOpenConflict(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "school_invoices_one_issued"
}
