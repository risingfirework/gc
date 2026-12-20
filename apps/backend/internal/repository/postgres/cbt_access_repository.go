package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

type CBTAccessRepository struct{ db *pgxpool.Pool }

func NewCBTAccessRepository(db *pgxpool.Pool) *CBTAccessRepository {
	return &CBTAccessRepository{db: db}
}

const cbtAccessSettingsColumns = `access_mode,price_amount,currency,validity_days,free_quota,free_quota_reset,payment_mode,payment_instructions,contact_info,lock_scope,allow_manage_existing,grace_days,require_verified_teacher,updated_at`

const cbtEntitlementColumns = `user_id::text,status,free_quota_used,daily_student_limit,total_student_limit,active_cbt_limit,daily_creation_limit,active_from,active_until,COALESCE(source,''),created_at,updated_at`

func scanCBTAccessSettings(row pgx.Row) (*domain.CBTAccessSettings, error) {
	var item domain.CBTAccessSettings
	if err := row.Scan(&item.AccessMode, &item.PriceAmount, &item.Currency, &item.ValidityDays, &item.FreeQuota, &item.FreeQuotaReset, &item.PaymentMode, &item.PaymentInstructions, &item.ContactInfo, &item.LockScope, &item.AllowManageExisting, &item.GraceDays, &item.RequireVerifiedTeacher, &item.UpdatedAt); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CBTAccessRepository) GetSettings(ctx context.Context) (*domain.CBTAccessSettings, error) {
	item, err := scanCBTAccessSettings(r.db.QueryRow(ctx, `SELECT `+cbtAccessSettingsColumns+` FROM cbt_access_settings WHERE id=1`))
	if err != nil {
		return nil, fmt.Errorf("cbt access settings: %w", err)
	}
	return item, nil
}

func (r *CBTAccessRepository) UpdateSettings(ctx context.Context, input domain.CBTAccessSettings, updatedBy string) (*domain.CBTAccessSettings, error) {
	var actor any
	if updatedBy != "" {
		actor = updatedBy
	}
	item, err := scanCBTAccessSettings(r.db.QueryRow(ctx, `UPDATE cbt_access_settings SET
		access_mode=$1,price_amount=$2,currency=$3,validity_days=$4,free_quota=$5,free_quota_reset=$6,
		payment_mode=$7,payment_instructions=$8,contact_info=$9,lock_scope=$10,allow_manage_existing=$11,
		grace_days=$12,require_verified_teacher=$13,updated_by=$14,updated_at=now()
		WHERE id=1
		RETURNING `+cbtAccessSettingsColumns,
		input.AccessMode, input.PriceAmount, input.Currency, input.ValidityDays, input.FreeQuota, input.FreeQuotaReset,
		input.PaymentMode, input.PaymentInstructions, input.ContactInfo, input.LockScope, input.AllowManageExisting,
		input.GraceDays, input.RequireVerifiedTeacher, actor))
	if err != nil {
		return nil, fmt.Errorf("update cbt access settings: %w", err)
	}
	return item, nil
}

func (r *CBTAccessRepository) GetEntitlement(ctx context.Context, userID string) (*domain.TeacherCBTEntitlement, error) {
	var item domain.TeacherCBTEntitlement
	err := r.db.QueryRow(ctx, `SELECT `+cbtEntitlementColumns+` FROM teacher_cbt_entitlements WHERE user_id=$1`, userID).
		Scan(&item.UserID, &item.Status, &item.FreeQuotaUsed, &item.DailyStudentLimit, &item.TotalStudentLimit, &item.ActiveCBTLimit, &item.DailyCreationLimit, &item.ActiveFrom, &item.ActiveUntil, &item.Source, &item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cbt entitlement: %w", err)
	}
	return &item, nil
}

func (r *CBTAccessRepository) EnsureEntitlement(ctx context.Context, userID string) (*domain.TeacherCBTEntitlement, error) {
	if _, err := r.db.Exec(ctx, `INSERT INTO teacher_cbt_entitlements (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`, userID); err != nil {
		return nil, fmt.Errorf("ensure cbt entitlement: %w", err)
	}
	return r.GetEntitlement(ctx, userID)
}

func (r *CBTAccessRepository) GetTeacherVerification(ctx context.Context, userID string) (string, error) {
	var status string
	err := r.db.QueryRow(ctx, `SELECT COALESCE(teacher_verification_status,'') FROM users WHERE id=$1 AND role='teacher'`, userID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrCBTTeacherNotFound
	}
	if err != nil {
		return "", fmt.Errorf("teacher verification: %w", err)
	}
	return status, nil
}

func (r *CBTAccessRepository) ConsumeTrial(ctx context.Context, userID string, freeQuota int, now time.Time) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("consume cbt trial begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `INSERT INTO teacher_cbt_entitlements (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`, userID); err != nil {
		return false, fmt.Errorf("consume cbt trial ensure: %w", err)
	}
	var used int
	var status string
	if err := tx.QueryRow(ctx, `SELECT free_quota_used,status FROM teacher_cbt_entitlements WHERE user_id=$1 FOR UPDATE`, userID).Scan(&used, &status); err != nil {
		return false, fmt.Errorf("consume cbt trial lock: %w", err)
	}
	if used >= freeQuota {
		return false, nil
	}
	if _, err := tx.Exec(ctx, `UPDATE teacher_cbt_entitlements
		SET free_quota_used=free_quota_used+1,status='trial_used',source='trial',updated_at=$2
		WHERE user_id=$1`, userID, now); err != nil {
		return false, fmt.Errorf("consume cbt trial update: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("consume cbt trial commit: %w", err)
	}
	return true, nil
}

func (r *CBTAccessRepository) RefundTrial(ctx context.Context, userID string, freeQuota int) error {
	if _, err := r.db.Exec(ctx, `UPDATE teacher_cbt_entitlements
		SET free_quota_used=GREATEST(free_quota_used-1,0),
		    status=CASE WHEN GREATEST(free_quota_used-1,0) < $2 THEN 'trial_available' ELSE status END,
		    updated_at=now()
		WHERE user_id=$1 AND source='trial' AND status='trial_used'`, userID, freeQuota); err != nil {
		return fmt.Errorf("refund cbt trial: %w", err)
	}
	return nil
}

func (r *CBTAccessRepository) ActivateEntitlement(ctx context.Context, userID, source string, from time.Time, until *time.Time) error {
	if _, err := r.db.Exec(ctx, `INSERT INTO teacher_cbt_entitlements (user_id,status,active_from,active_until,source,updated_at)
		VALUES ($1,'active',$2,$3,$4,now())
		ON CONFLICT (user_id) DO UPDATE SET
			status='active',active_from=EXCLUDED.active_from,active_until=EXCLUDED.active_until,
			source=EXCLUDED.source,updated_at=now()`, userID, from, until, source); err != nil {
		return fmt.Errorf("activate cbt entitlement: %w", err)
	}
	return nil
}

func (r *CBTAccessRepository) RevokeEntitlement(ctx context.Context, userID string, now time.Time) error {
	if _, err := r.db.Exec(ctx, `UPDATE teacher_cbt_entitlements
		SET status='blocked',active_until=$2,updated_at=$2
		WHERE user_id=$1`, userID, now); err != nil {
		return fmt.Errorf("revoke cbt entitlement: %w", err)
	}
	return nil
}

const cbtPaymentColumns = `p.id::text,p.user_id::text,COALESCE(u.email,''),COALESCE(u.name,''),p.amount,p.currency,COALESCE(p.proof_image,''),p.note,p.status,p.period_start,p.period_end,COALESCE(p.reviewed_by::text,''),p.reviewed_at,p.rejection_reason,p.created_at,p.updated_at,COALESCE(p.package_id::text,''),COALESCE(cp.name,''),COALESCE(p.invoice_number,''),COALESCE(p.payment_url,''),p.expires_at`

func scanCBTPayment(row pgx.Row) (*domain.TeacherCBTPayment, error) {
	var item domain.TeacherCBTPayment
	if err := row.Scan(&item.ID, &item.UserID, &item.UserEmail, &item.UserName, &item.Amount, &item.Currency, &item.ProofImage, &item.Note, &item.Status, &item.PeriodStart, &item.PeriodEnd, &item.ReviewedBy, &item.ReviewedAt, &item.RejectionReason, &item.CreatedAt, &item.UpdatedAt, &item.PackageID, &item.PackageName, &item.InvoiceNumber, &item.PaymentURL, &item.ExpiresAt); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CBTAccessRepository) GetPayment(ctx context.Context, id string) (*domain.TeacherCBTPayment, error) {
	item, err := scanCBTPayment(r.db.QueryRow(ctx, `SELECT `+cbtPaymentColumns+` FROM teacher_cbt_payments p JOIN users u ON u.id=p.user_id LEFT JOIN cbt_access_packages cp ON cp.id=p.package_id WHERE p.id=$1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCBTPaymentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("cbt payment: %w", err)
	}
	return item, nil
}

func (r *CBTAccessRepository) ListPayments(ctx context.Context, status string, page, perPage int) (domain.Page[domain.TeacherCBTPayment], error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 25
	}
	where := ""
	args := []any{}
	if status != "" && status != "all" {
		where = " WHERE p.status=$1"
		args = append(args, status)
	}
	var total int
	countQuery := `SELECT COUNT(*) FROM teacher_cbt_payments p` + where
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return domain.Page[domain.TeacherCBTPayment]{}, fmt.Errorf("count cbt payments: %w", err)
	}
	query := `SELECT ` + cbtPaymentColumns + ` FROM teacher_cbt_payments p JOIN users u ON u.id=p.user_id LEFT JOIN cbt_access_packages cp ON cp.id=p.package_id` + where +
		fmt.Sprintf(` ORDER BY p.created_at DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
	args = append(args, perPage, (page-1)*perPage)
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return domain.Page[domain.TeacherCBTPayment]{}, fmt.Errorf("list cbt payments: %w", err)
	}
	defer rows.Close()
	items := []domain.TeacherCBTPayment{}
	for rows.Next() {
		var item domain.TeacherCBTPayment
		if err := rows.Scan(&item.ID, &item.UserID, &item.UserEmail, &item.UserName, &item.Amount, &item.Currency, &item.ProofImage, &item.Note, &item.Status, &item.PeriodStart, &item.PeriodEnd, &item.ReviewedBy, &item.ReviewedAt, &item.RejectionReason, &item.CreatedAt, &item.UpdatedAt, &item.PackageID, &item.PackageName, &item.InvoiceNumber, &item.PaymentURL, &item.ExpiresAt); err != nil {
			return domain.Page[domain.TeacherCBTPayment]{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return domain.Page[domain.TeacherCBTPayment]{}, err
	}
	return domain.NewPage(items, page, perPage, total), nil
}

func (r *CBTAccessRepository) ListUserPayments(ctx context.Context, userID string, limit int) ([]domain.TeacherCBTPayment, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	rows, err := r.db.Query(ctx, `SELECT `+cbtPaymentColumns+` FROM teacher_cbt_payments p JOIN users u ON u.id=p.user_id LEFT JOIN cbt_access_packages cp ON cp.id=p.package_id WHERE p.user_id=$1 ORDER BY p.created_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("list user cbt payments: %w", err)
	}
	defer rows.Close()
	items := []domain.TeacherCBTPayment{}
	for rows.Next() {
		var item domain.TeacherCBTPayment
		if err := rows.Scan(&item.ID, &item.UserID, &item.UserEmail, &item.UserName, &item.Amount, &item.Currency, &item.ProofImage, &item.Note, &item.Status, &item.PeriodStart, &item.PeriodEnd, &item.ReviewedBy, &item.ReviewedAt, &item.RejectionReason, &item.CreatedAt, &item.UpdatedAt, &item.PackageID, &item.PackageName, &item.InvoiceNumber, &item.PaymentURL, &item.ExpiresAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *CBTAccessRepository) GetPendingPayment(ctx context.Context, userID string) (*domain.TeacherCBTPayment, error) {
	item, err := scanCBTPayment(r.db.QueryRow(ctx, `SELECT `+cbtPaymentColumns+` FROM teacher_cbt_payments p JOIN users u ON u.id=p.user_id LEFT JOIN cbt_access_packages cp ON cp.id=p.package_id WHERE p.user_id=$1 AND p.status='pending' AND (p.expires_at IS NULL OR p.expires_at > now()) ORDER BY p.created_at DESC LIMIT 1`, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("pending cbt payment: %w", err)
	}
	return item, nil
}

func (r *CBTAccessRepository) CreatePayment(ctx context.Context, payment domain.TeacherCBTPayment) (*domain.TeacherCBTPayment, error) {
	var id string
	var createdAt, updatedAt time.Time
	if err := r.db.QueryRow(ctx, `INSERT INTO teacher_cbt_payments (user_id,amount,currency,proof_image,note,status)
		VALUES ($1,$2,$3,$4,$5,'pending') RETURNING id::text,created_at,updated_at`,
		payment.UserID, payment.Amount, payment.Currency, payment.ProofImage, payment.Note).Scan(&id, &createdAt, &updatedAt); err != nil {
		return nil, fmt.Errorf("create cbt payment: %w", err)
	}
	return r.GetPayment(ctx, id)
}

func (r *CBTAccessRepository) ApprovePayment(ctx context.Context, id, reviewerID string, now time.Time, periodStart, periodEnd *time.Time) (*domain.TeacherCBTPayment, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("approve cbt payment begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var userID, status string
	if err := tx.QueryRow(ctx, `SELECT user_id::text,status FROM teacher_cbt_payments WHERE id=$1 FOR UPDATE`, id).Scan(&userID, &status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCBTPaymentNotFound
		}
		return nil, fmt.Errorf("approve cbt payment lock: %w", err)
	}
	if status != domain.CBTPaymentPending {
		return nil, domain.ErrCBTPaymentTransition
	}
	var reviewer any
	if reviewerID != "" {
		reviewer = reviewerID
	}
	if _, err := tx.Exec(ctx, `UPDATE teacher_cbt_payments
		SET status='approved',reviewed_by=$2,reviewed_at=$3,period_start=$4,period_end=$5,updated_at=$3
		WHERE id=$1`, id, reviewer, now, periodStart, periodEnd); err != nil {
		return nil, fmt.Errorf("approve cbt payment update: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO teacher_cbt_entitlements (user_id,status,active_from,active_until,source,updated_at)
		VALUES ($1,'active',$2,$3,'payment',now())
		ON CONFLICT (user_id) DO UPDATE SET
			status='active',active_from=EXCLUDED.active_from,active_until=EXCLUDED.active_until,
			source='payment',updated_at=now()`, userID, now, periodEnd); err != nil {
		return nil, fmt.Errorf("approve cbt payment entitlement: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("approve cbt payment commit: %w", err)
	}
	return r.GetPayment(ctx, id)
}

func (r *CBTAccessRepository) RejectPayment(ctx context.Context, id, reviewerID, reason string, now time.Time) (*domain.TeacherCBTPayment, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("reject cbt payment begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM teacher_cbt_payments WHERE id=$1 FOR UPDATE`, id).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCBTPaymentNotFound
		}
		return nil, fmt.Errorf("reject cbt payment lock: %w", err)
	}
	if status != domain.CBTPaymentPending {
		return nil, domain.ErrCBTPaymentTransition
	}
	var reviewer any
	if reviewerID != "" {
		reviewer = reviewerID
	}
	if _, err := tx.Exec(ctx, `UPDATE teacher_cbt_payments
		SET status='rejected',reviewed_by=$2,reviewed_at=$3,rejection_reason=$4,updated_at=$3
		WHERE id=$1`, id, reviewer, now, reason); err != nil {
		return nil, fmt.Errorf("reject cbt payment update: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("reject cbt payment commit: %w", err)
	}
	return r.GetPayment(ctx, id)
}

func (r *CBTAccessRepository) ListTeacherAccess(ctx context.Context, status, q string, page, perPage int) (domain.Page[domain.TeacherCBTAccessRow], error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 25
	}
	where := " WHERE u.role='teacher'"
	args := []any{}
	if status != "" && status != "all" {
		args = append(args, status)
		where += fmt.Sprintf(" AND COALESCE(e.status,'trial_available')=$%d", len(args))
	}
	if q != "" {
		args = append(args, "%"+q+"%")
		where += fmt.Sprintf(" AND (u.email ILIKE $%d OR u.name ILIKE $%d)", len(args), len(args))
	}
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users u LEFT JOIN teacher_cbt_entitlements e ON e.user_id=u.id`+where, args...).Scan(&total); err != nil {
		return domain.Page[domain.TeacherCBTAccessRow]{}, fmt.Errorf("count teacher cbt access: %w", err)
	}
	query := `SELECT u.id::text,COALESCE(u.email,''),COALESCE(u.name,''),COALESCE(u.teacher_verification_status,''),
		COALESCE(e.status,'trial_available'),COALESCE(e.free_quota_used,0),COALESCE(e.daily_student_limit,0),COALESCE(e.total_student_limit,0),COALESCE(e.active_cbt_limit,0),COALESCE(e.daily_creation_limit,0),e.active_from,e.active_until,COALESCE(e.source,''),
		COALESCE(e.created_at,u.created_at),COALESCE(e.updated_at,u.updated_at),
		EXISTS(SELECT 1 FROM teacher_cbt_payments p WHERE p.user_id=u.id AND p.status='pending' AND (p.expires_at IS NULL OR p.expires_at > now()))
		FROM users u LEFT JOIN teacher_cbt_entitlements e ON e.user_id=u.id` + where +
		fmt.Sprintf(` ORDER BY u.name,u.email LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)
	args = append(args, perPage, (page-1)*perPage)
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return domain.Page[domain.TeacherCBTAccessRow]{}, fmt.Errorf("list teacher cbt access: %w", err)
	}
	defer rows.Close()
	items := []domain.TeacherCBTAccessRow{}
	for rows.Next() {
		var item domain.TeacherCBTAccessRow
		if err := rows.Scan(&item.UserID, &item.Email, &item.Name, &item.VerificationStatus, &item.Entitlement.Status, &item.Entitlement.FreeQuotaUsed, &item.Entitlement.DailyStudentLimit, &item.Entitlement.TotalStudentLimit, &item.Entitlement.ActiveCBTLimit, &item.Entitlement.DailyCreationLimit, &item.Entitlement.ActiveFrom, &item.Entitlement.ActiveUntil, &item.Entitlement.Source, &item.Entitlement.CreatedAt, &item.Entitlement.UpdatedAt, &item.HasPendingPayment); err != nil {
			return domain.Page[domain.TeacherCBTAccessRow]{}, err
		}
		item.Entitlement.UserID = item.UserID
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return domain.Page[domain.TeacherCBTAccessRow]{}, err
	}
	return domain.NewPage(items, page, perPage, total), nil
}

func (r *CBTAccessRepository) InsertAuditLog(ctx context.Context, entry domain.AuditLogEntry) error {
	var actorID any
	if entry.ActorID != "" {
		actorID = entry.ActorID
	}
	_, err := r.db.Exec(ctx, `
		INSERT INTO audit_logs (school_id, actor_id, actor_email, action, entity_type, entity_id, detail)
		VALUES (NULLIF($1, '')::uuid, $2, $3, $4, $5, $6, $7)
	`, entry.SchoolID, actorID, entry.ActorEmail, entry.Action, entry.EntityType, entry.EntityID, string(entry.Detail))
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}

func (r *CBTAccessRepository) ListAccessPackages(ctx context.Context, activeOnly bool) ([]domain.CBTAccessPackage, error) {
	query := `SELECT id::text,name,description,package_kind,price_amount,currency,validity_days,daily_student_limit,total_student_limit,active_cbt_limit,daily_creation_limit,sort_order,active FROM cbt_access_packages`
	if activeOnly {
		query += ` WHERE active=TRUE`
	}
	query += ` ORDER BY sort_order,name`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list cbt access packages: %w", err)
	}
	defer rows.Close()
	items := []domain.CBTAccessPackage{}
	for rows.Next() {
		var item domain.CBTAccessPackage
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.PackageKind, &item.PriceAmount, &item.Currency, &item.ValidityDays, &item.DailyStudentLimit, &item.TotalStudentLimit, &item.ActiveCBTLimit, &item.DailyCreationLimit, &item.SortOrder, &item.Active); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *CBTAccessRepository) GetAccessPackage(ctx context.Context, id string) (*domain.CBTAccessPackage, error) {
	var item domain.CBTAccessPackage
	err := r.db.QueryRow(ctx, `SELECT id::text,name,description,package_kind,price_amount,currency,validity_days,daily_student_limit,total_student_limit,active_cbt_limit,daily_creation_limit,sort_order,active FROM cbt_access_packages WHERE id=$1`, id).Scan(&item.ID, &item.Name, &item.Description, &item.PackageKind, &item.PriceAmount, &item.Currency, &item.ValidityDays, &item.DailyStudentLimit, &item.TotalStudentLimit, &item.ActiveCBTLimit, &item.DailyCreationLimit, &item.SortOrder, &item.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCBTPaymentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get cbt access package: %w", err)
	}
	return &item, nil
}

func (r *CBTAccessRepository) CreateAccessPackage(ctx context.Context, input domain.CBTAccessPackageInput) (*domain.CBTAccessPackage, error) {
	var item domain.CBTAccessPackage
	err := r.db.QueryRow(ctx, `INSERT INTO cbt_access_packages(name,description,package_kind,price_amount,currency,validity_days,daily_student_limit,total_student_limit,active_cbt_limit,daily_creation_limit,sort_order,active) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id::text,name,description,package_kind,price_amount,currency,validity_days,daily_student_limit,total_student_limit,active_cbt_limit,daily_creation_limit,sort_order,active`, input.Name, input.Description, input.PackageKind, input.PriceAmount, input.Currency, input.ValidityDays, input.DailyStudentLimit, input.TotalStudentLimit, input.ActiveCBTLimit, input.DailyCreationLimit, input.SortOrder, input.Active).Scan(&item.ID, &item.Name, &item.Description, &item.PackageKind, &item.PriceAmount, &item.Currency, &item.ValidityDays, &item.DailyStudentLimit, &item.TotalStudentLimit, &item.ActiveCBTLimit, &item.DailyCreationLimit, &item.SortOrder, &item.Active)
	if err != nil {
		return nil, fmt.Errorf("create cbt access package: %w", err)
	}
	return &item, nil
}
func (r *CBTAccessRepository) UpdateAccessPackage(ctx context.Context, id string, input domain.CBTAccessPackageInput) (*domain.CBTAccessPackage, error) {
	var item domain.CBTAccessPackage
	err := r.db.QueryRow(ctx, `UPDATE cbt_access_packages SET name=$2,description=$3,package_kind=$4,price_amount=$5,currency=$6,validity_days=$7,daily_student_limit=$8,total_student_limit=$9,active_cbt_limit=$10,daily_creation_limit=$11,sort_order=$12,active=$13,updated_at=now() WHERE id=$1 RETURNING id::text,name,description,package_kind,price_amount,currency,validity_days,daily_student_limit,total_student_limit,active_cbt_limit,daily_creation_limit,sort_order,active`, id, input.Name, input.Description, input.PackageKind, input.PriceAmount, input.Currency, input.ValidityDays, input.DailyStudentLimit, input.TotalStudentLimit, input.ActiveCBTLimit, input.DailyCreationLimit, input.SortOrder, input.Active).Scan(&item.ID, &item.Name, &item.Description, &item.PackageKind, &item.PriceAmount, &item.Currency, &item.ValidityDays, &item.DailyStudentLimit, &item.TotalStudentLimit, &item.ActiveCBTLimit, &item.DailyCreationLimit, &item.SortOrder, &item.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrCBTPaymentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update cbt access package: %w", err)
	}
	return &item, nil
}

func (r *CBTAccessRepository) ReserveCBTStudentUsage(ctx context.Context, teacherID, studentID string, now time.Time) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("reserve cbt student usage begin: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	var dailyLimit, totalLimit int
	var activeUntil *time.Time
	err = tx.QueryRow(ctx, `SELECT daily_student_limit,total_student_limit,active_until
			FROM teacher_cbt_entitlements
			WHERE user_id=$1 AND status='active'
			  AND (active_until IS NULL OR active_until > $2)
			FOR UPDATE`, teacherID, now).Scan(&dailyLimit, &totalLimit, &activeUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("reserve cbt student usage entitlement: %w", err)
	}
	if dailyLimit <= 0 || totalLimit <= 0 {
		return false, domain.ErrCBTCapacityExceeded
	}

	var inserted bool
	if err := tx.QueryRow(ctx, `INSERT INTO teacher_cbt_student_usage(teacher_id,student_id,usage_date,first_started_at)
			VALUES($1,$2,$3,$4)
			ON CONFLICT (teacher_id,student_id,usage_date) DO NOTHING
			RETURNING TRUE`, teacherID, studentID, now.UTC().Truncate(24*time.Hour), now).Scan(&inserted); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			if err := tx.Commit(ctx); err != nil {
				return false, fmt.Errorf("reserve cbt student usage commit: %w", err)
			}
			return false, nil
		}
		return false, fmt.Errorf("reserve cbt student usage insert: %w", err)
	}

	var dailyCount, totalCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM teacher_cbt_student_usage
			WHERE teacher_id=$1 AND usage_date=$2`, teacherID, now.UTC().Truncate(24*time.Hour)).Scan(&dailyCount); err != nil {
		return false, fmt.Errorf("count cbt daily students: %w", err)
	}
	if err := tx.QueryRow(ctx, `SELECT COUNT(DISTINCT student_id) FROM teacher_cbt_student_usage
			WHERE teacher_id=$1`, teacherID).Scan(&totalCount); err != nil {
		return false, fmt.Errorf("count cbt total students: %w", err)
	}
	if dailyCount > dailyLimit || totalCount > totalLimit {
		if _, err := tx.Exec(ctx, `DELETE FROM teacher_cbt_student_usage
				WHERE teacher_id=$1 AND student_id=$2 AND usage_date=$3`, teacherID, studentID, now.UTC().Truncate(24*time.Hour)); err != nil {
			return false, fmt.Errorf("rollback cbt student usage: %w", err)
		}
		return false, domain.ErrCBTCapacityExceeded
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("reserve cbt student usage commit: %w", err)
	}
	return true, nil
}

func (r *CBTAccessRepository) ReleaseCBTStudentUsage(ctx context.Context, teacherID, studentID string, now time.Time) error {
	_, err := r.db.Exec(ctx, `DELETE FROM teacher_cbt_student_usage
		WHERE teacher_id=$1 AND student_id=$2 AND usage_date=$3`,
		teacherID, studentID, now.UTC().Truncate(24*time.Hour))
	if err != nil {
		return fmt.Errorf("release cbt student usage: %w", err)
	}
	return nil
}

func (r *CBTAccessRepository) CheckCBTCreationCapacity(ctx context.Context, userID string, now time.Time) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("check cbt creation capacity begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, userID); err != nil {
		return fmt.Errorf("lock cbt creation capacity: %w", err)
	}
	var activeLimit, dailyLimit int
	err = tx.QueryRow(ctx, `SELECT active_cbt_limit,daily_creation_limit
		FROM teacher_cbt_entitlements
		WHERE user_id=$1 AND status='active'
		  AND (active_until IS NULL OR active_until > $2)
		FOR UPDATE`, userID, now).Scan(&activeLimit, &dailyLimit)
	if errors.Is(err, pgx.ErrNoRows) {
		return tx.Commit(ctx)
	}
	if err != nil {
		return fmt.Errorf("check cbt creation entitlement: %w", err)
	}
	var activeCount, dailyCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM packages WHERE publisher_id=$1 AND exam_type='cbt' AND status='active'`, userID).Scan(&activeCount); err != nil {
		return fmt.Errorf("count active cbt packages: %w", err)
	}
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM packages WHERE publisher_id=$1 AND exam_type='cbt' AND created_at >= $2::date AND created_at < ($2::date + INTERVAL '1 day')`, userID, now).Scan(&dailyCount); err != nil {
		return fmt.Errorf("count daily cbt packages: %w", err)
	}
	if activeLimit > 0 && activeCount >= activeLimit || dailyLimit > 0 && dailyCount >= dailyLimit {
		return domain.ErrCBTCapacityExceeded
	}
	return tx.Commit(ctx)
}

func (r *CBTAccessRepository) CreateGatewayPayment(ctx context.Context, payment domain.TeacherCBTPayment) (*domain.TeacherCBTPayment, error) {
	var id string
	err := r.db.QueryRow(ctx, `INSERT INTO teacher_cbt_payments(user_id,package_id,amount,currency,note,status,invoice_number) VALUES($1,$2,$3,$4,'','pending',$5) RETURNING id::text`, payment.UserID, payment.PackageID, payment.Amount, payment.Currency, payment.InvoiceNumber).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("create cbt gateway payment: %w", err)
	}
	return r.GetPayment(ctx, id)
}

func (r *CBTAccessRepository) AttachGatewayPaymentSession(ctx context.Context, id, url, sessionID string, expiresAt time.Time) (*domain.TeacherCBTPayment, error) {
	_, err := r.db.Exec(ctx, `UPDATE teacher_cbt_payments SET payment_url=$2,provider_session_id=$3,expires_at=$4,updated_at=now() WHERE id=$1`, id, url, sessionID, expiresAt)
	if err != nil {
		return nil, fmt.Errorf("attach cbt payment session: %w", err)
	}
	return r.GetPayment(ctx, id)
}

func (r *CBTAccessRepository) SetGatewayPaymentStatus(ctx context.Context, invoice string, amount int64, status string, paidAt time.Time) (*domain.TeacherCBTPayment, bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id, userID, current, packageKind string
	var expected int64
	var days, dailyStudents, totalStudents, activeCBTs, dailyCreations int
	err = tx.QueryRow(ctx, `SELECT p.id::text,p.user_id::text,p.status,p.amount,cp.package_kind,cp.validity_days,cp.daily_student_limit,cp.total_student_limit,cp.active_cbt_limit,cp.daily_creation_limit
		FROM teacher_cbt_payments p JOIN cbt_access_packages cp ON cp.id=p.package_id
		WHERE p.invoice_number=$1 FOR UPDATE`, invoice).Scan(&id, &userID, &current, &expected, &packageKind, &days, &dailyStudents, &totalStudents, &activeCBTs, &dailyCreations)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, domain.ErrCBTPaymentNotFound
	}
	if err != nil {
		return nil, false, err
	}
	if expected != amount {
		return nil, false, domain.ErrInvalidPayment
	}
	if current != "pending" {
		item, e := r.GetPayment(ctx, id)
		return item, false, e
	}
	if status == "paid" {
		until := paidAt.AddDate(0, 0, days)
		_, err = tx.Exec(ctx, `UPDATE teacher_cbt_payments SET status='approved',paid_at=$2,reviewed_at=$2,period_start=$2,period_end=$3,updated_at=$2 WHERE id=$1`, id, paidAt, until)
		if err == nil {
			_, err = tx.Exec(ctx, `INSERT INTO teacher_cbt_entitlements(user_id,status,active_from,active_until,source,daily_student_limit,total_student_limit,active_cbt_limit,daily_creation_limit,updated_at)
				VALUES($1,'active',$2,$3,'payment',$4,$5,$6,$7,$2)
				ON CONFLICT(user_id) DO UPDATE SET
					status='active',
					active_from=CASE WHEN teacher_cbt_entitlements.active_until IS NOT NULL AND teacher_cbt_entitlements.active_until > $2 THEN teacher_cbt_entitlements.active_from ELSE EXCLUDED.active_from END,
					active_until=CASE WHEN teacher_cbt_entitlements.active_until IS NULL THEN EXCLUDED.active_until ELSE GREATEST(teacher_cbt_entitlements.active_until, EXCLUDED.active_until) END,
					source='payment',
					daily_student_limit=CASE WHEN $8='addon' THEN teacher_cbt_entitlements.daily_student_limit + EXCLUDED.daily_student_limit ELSE EXCLUDED.daily_student_limit END,
					total_student_limit=CASE WHEN $8='addon' THEN teacher_cbt_entitlements.total_student_limit + EXCLUDED.total_student_limit ELSE EXCLUDED.total_student_limit END,
					active_cbt_limit=CASE WHEN $8='addon' THEN teacher_cbt_entitlements.active_cbt_limit + EXCLUDED.active_cbt_limit ELSE EXCLUDED.active_cbt_limit END,
					daily_creation_limit=CASE WHEN $8='addon' THEN teacher_cbt_entitlements.daily_creation_limit + EXCLUDED.daily_creation_limit ELSE EXCLUDED.daily_creation_limit END,
					updated_at=EXCLUDED.updated_at`,
				userID, paidAt, until, dailyStudents, totalStudents, activeCBTs, dailyCreations, packageKind)
		}
	} else {
		_, err = tx.Exec(ctx, `UPDATE teacher_cbt_payments SET status='cancelled',updated_at=$2 WHERE id=$1`, id, paidAt)
	}
	if err != nil {
		return nil, false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, false, err
	}
	item, err := r.GetPayment(ctx, id)
	return item, true, err
}
