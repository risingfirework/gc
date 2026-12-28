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

// SchoolBillingRepository menyimpan data katalog paket langganan sekolah dan
// order pembelian mandiri (prefix invoice SCH-).
type SchoolBillingRepository struct {
	db *pgxpool.Pool
}

func NewSchoolBillingRepository(db *pgxpool.Pool) *SchoolBillingRepository {
	return &SchoolBillingRepository{db: db}
}

const schoolPackageColumns = `id, name, description, price_amount, currency, validity_days,
	student_limit, teacher_limit, package_kind, active, sort_order, created_at, updated_at`

func scanSchoolPackage(row pgx.Row) (*domain.SchoolPackage, error) {
	var item domain.SchoolPackage
	err := row.Scan(&item.ID, &item.Name, &item.Description, &item.PriceAmount, &item.Currency,
		&item.ValidityDays, &item.StudentLimit, &item.TeacherLimit, &item.PackageKind, &item.Active, &item.SortOrder,
		&item.CreatedAt, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSchoolPackageNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan school package: %w", err)
	}
	return &item, nil
}

func (r *SchoolBillingRepository) ListPackages(ctx context.Context, activeOnly bool) ([]domain.SchoolPackage, error) {
	query := `SELECT ` + schoolPackageColumns + ` FROM school_packages`
	if activeOnly {
		query += ` WHERE active`
	}
	query += ` ORDER BY sort_order, name, id`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list school packages: %w", err)
	}
	defer rows.Close()
	items := make([]domain.SchoolPackage, 0)
	for rows.Next() {
		var item domain.SchoolPackage
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.PriceAmount, &item.Currency,
			&item.ValidityDays, &item.StudentLimit, &item.TeacherLimit, &item.PackageKind, &item.Active, &item.SortOrder,
			&item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan school package row: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SchoolBillingRepository) GetPackage(ctx context.Context, id string) (*domain.SchoolPackage, error) {
	return scanSchoolPackage(r.db.QueryRow(ctx,
		`SELECT `+schoolPackageColumns+` FROM school_packages WHERE id=$1`, id))
}

func (r *SchoolBillingRepository) CreatePackage(ctx context.Context, input domain.SchoolPackageInput) (*domain.SchoolPackage, error) {
	active := input.Active == nil || *input.Active
	kind := input.PackageKind
	if kind != "addon" {
		kind = "base"
	}
	return scanSchoolPackage(r.db.QueryRow(ctx, `
		INSERT INTO school_packages (name, description, price_amount, currency, validity_days,
			student_limit, teacher_limit, package_kind, active, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING `+schoolPackageColumns,
		input.Name, input.Description, input.PriceAmount, input.Currency, input.ValidityDays,
		input.StudentLimit, input.TeacherLimit, kind, active, input.SortOrder))
}

func (r *SchoolBillingRepository) UpdatePackage(ctx context.Context, id string, input domain.SchoolPackageInput) (*domain.SchoolPackage, error) {
	active := input.Active == nil
	if input.Active != nil {
		active = *input.Active
	}
	kind := input.PackageKind
	if kind != "addon" {
		kind = "base"
	}
	return scanSchoolPackage(r.db.QueryRow(ctx, `
		UPDATE school_packages SET name=$2, description=$3, price_amount=$4, currency=$5,
			validity_days=$6, student_limit=$7, teacher_limit=$8, package_kind=$9, active=CASE WHEN $10 THEN $11 ELSE active END,
			sort_order=$12, updated_at=NOW()
		WHERE id=$1
		RETURNING `+schoolPackageColumns,
		id, input.Name, input.Description, input.PriceAmount, input.Currency, input.ValidityDays,
		input.StudentLimit, input.TeacherLimit, kind, active, input.Active, input.SortOrder))
}

const schoolOrderColumns = `id, school_id, COALESCE(package_id::text, ''), actor_user_id, package_name,
	COALESCE(package_kind, 'base'), invoice_number, amount, currency, validity_days, status, payment_url, provider_session_id,
	payment_method, expires_at, paid_at, period_start, period_end, created_at`

func scanSchoolOrder(row pgx.Row) (*domain.SchoolOrder, error) {
	var item domain.SchoolOrder
	err := row.Scan(&item.ID, &item.SchoolID, &item.PackageID, &item.ActorUserID, &item.PackageName,
		&item.PackageKind, &item.InvoiceNumber, &item.Amount, &item.Currency, &item.ValidityDays, &item.Status,
		&item.PaymentURL, &item.ProviderSessionID, &item.PaymentMethod,
		&item.ExpiresAt, &item.PaidAt, &item.PeriodStart, &item.PeriodEnd, &item.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSchoolOrderNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("scan school order: %w", err)
	}
	return &item, nil
}

func (r *SchoolBillingRepository) CreateOrder(ctx context.Context, order domain.SchoolOrder) (*domain.SchoolOrder, error) {
	kind := order.PackageKind
	if kind != "addon" {
		kind = "base"
	}
	return scanSchoolOrder(r.db.QueryRow(ctx, `
		INSERT INTO school_orders (school_id, package_id, actor_user_id, package_name, package_kind, invoice_number,
			amount, currency, validity_days, status, expires_at)
		VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7, $8, $9, 'pending', $10)
		RETURNING `+schoolOrderColumns,
		order.SchoolID, order.PackageID, order.ActorUserID, order.PackageName, kind, order.InvoiceNumber,
		order.Amount, order.Currency, order.ValidityDays, order.ExpiresAt))
}

func (r *SchoolBillingRepository) GetOrder(ctx context.Context, id string) (*domain.SchoolOrder, error) {
	return scanSchoolOrder(r.db.QueryRow(ctx,
		`SELECT `+schoolOrderColumns+` FROM school_orders WHERE id=$1`, id))
}

func (r *SchoolBillingRepository) GetOrderByInvoice(ctx context.Context, invoice string) (*domain.SchoolOrder, error) {
	return scanSchoolOrder(r.db.QueryRow(ctx,
		`SELECT `+schoolOrderColumns+` FROM school_orders WHERE invoice_number=$1`, invoice))
}

func (r *SchoolBillingRepository) ListOrders(ctx context.Context, schoolID string) ([]domain.SchoolOrder, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+schoolOrderColumns+` FROM school_orders WHERE school_id=$1
		ORDER BY created_at DESC, id LIMIT 100`, schoolID)
	if err != nil {
		return nil, fmt.Errorf("list school orders: %w", err)
	}
	defer rows.Close()
	items := make([]domain.SchoolOrder, 0)
	for rows.Next() {
		var item domain.SchoolOrder
		if err := rows.Scan(&item.ID, &item.SchoolID, &item.PackageID, &item.ActorUserID, &item.PackageName,
			&item.PackageKind, &item.InvoiceNumber, &item.Amount, &item.Currency, &item.ValidityDays, &item.Status,
			&item.PaymentURL, &item.ProviderSessionID, &item.PaymentMethod,
			&item.ExpiresAt, &item.PaidAt, &item.PeriodStart, &item.PeriodEnd, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan school order row: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SchoolBillingRepository) AttachOrderSession(ctx context.Context, id, url, sessionID string, expiresAt time.Time) (*domain.SchoolOrder, error) {
	return scanSchoolOrder(r.db.QueryRow(ctx, `
		UPDATE school_orders SET payment_url=$2, provider_session_id=$3, expires_at=$4, updated_at=NOW()
		WHERE id=$1
		RETURNING `+schoolOrderColumns, id, url, sessionID, expiresAt))
}

// RecordOrderEvent menyimpan jejak webhook; false berarti event sudah diproses.
func (r *SchoolBillingRepository) RecordOrderEvent(ctx context.Context, eventID, orderID, invoice, payloadSHA, status string) (bool, error) {
	if eventID == "" {
		eventID = invoice + ":" + status + ":" + payloadSHA[:16]
	}
	tag, err := r.db.Exec(ctx, `
		INSERT INTO school_order_events (event_id, order_id, invoice_number, payload_sha256, status)
		VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5) ON CONFLICT (event_id) DO NOTHING`,
		eventID, orderID, invoice, payloadSHA, status)
	if err != nil {
		return false, fmt.Errorf("record school order event: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// SetOrderStatus memproses hasil callback gateway untuk order SCH-.
// Saat berbayar: order -> paid dan langganan sekolah diaktifkan/diperpanjang
// (perpanjangan mulai dari masa aktif yang tersisa, bukan dari tanggal bayar).
func (r *SchoolBillingRepository) SetOrderStatus(ctx context.Context, invoice string, amount int64, status string, paidAt time.Time) (*domain.SchoolOrder, bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id, schoolID, actorID, packageName, kind, current, pkgID string
	var validity, studentLimit, teacherLimit int
	var expected int64
	err = tx.QueryRow(ctx, `
		SELECT o.id::text, o.school_id::text, o.actor_user_id::text, o.package_name, o.package_kind, o.status, o.validity_days,
		       o.amount, COALESCE(o.package_id::text, ''),
		       COALESCE(p.student_limit, 0), COALESCE(p.teacher_limit, 0)
		FROM school_orders o
		LEFT JOIN school_packages p ON p.id = o.package_id
		WHERE o.invoice_number=$1 FOR UPDATE OF o`, invoice).Scan(
		&id, &schoolID, &actorID, &packageName, &kind, &current, &validity, &expected, &pkgID, &studentLimit, &teacherLimit)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, domain.ErrSchoolOrderNotFound
	}
	if err != nil {
		return nil, false, fmt.Errorf("lock school order: %w", err)
	}
	if current != "pending" {
		order, e := scanSchoolOrder(tx.QueryRow(ctx, `SELECT `+schoolOrderColumns+` FROM school_orders WHERE id=$1`, id))
		return order, false, e
	}
	if status == "paid" {
		if pkgID == "" || expected != amount {
			return nil, false, domain.ErrInvalidPayment
		}
		if err := lockSchoolCapacity(ctx, tx, schoolID); err != nil {
			return nil, false, err
		}
		var currentExpiry *time.Time
		var currentPlan, currentStudents, currentTeachers any
		err = tx.QueryRow(ctx, `SELECT plan_name, student_limit, teacher_limit, expires_at FROM school_subscriptions WHERE school_id=$1`, schoolID).Scan(&currentPlan, &currentStudents, &currentTeachers, &currentExpiry)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, false, fmt.Errorf("read school subscription: %w", err)
		}
		start := paidAt
		if currentExpiry != nil && currentExpiry.After(paidAt) {
			start = *currentExpiry
		}
		end := start.AddDate(0, 0, validity)
		// Add-on menambah kuota guru (dan siswa, bila paket dasarnya terbatas)
		// di atas langganan aktif; paket dasar menimpa seperti biasa.
		if kind == "addon" {
			studentLimit = intFrom(currentStudents) + studentLimit
			teacherLimit = intFrom(currentTeachers) + teacherLimit
			if name, ok := currentPlan.(string); ok && name != "" {
				packageName = name + " + add-on"
			}
		}
		if _, err := tx.Exec(ctx, `
			UPDATE school_orders SET status='paid', paid_at=$2, period_start=$3, period_end=$4, updated_at=NOW()
			WHERE id=$1`, id, paidAt, start, end); err != nil {
			return nil, false, fmt.Errorf("mark school order paid: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO school_subscriptions (school_id, plan_name, student_limit, teacher_limit, expires_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (school_id) DO UPDATE SET plan_name=EXCLUDED.plan_name,
				student_limit=EXCLUDED.student_limit, teacher_limit=EXCLUDED.teacher_limit,
				expires_at=EXCLUDED.expires_at, updated_at=NOW()`,
			schoolID, packageName, studentLimit, teacherLimit, end); err != nil {
			return nil, false, fmt.Errorf("activate school subscription: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO school_subscription_events (school_id, action, plan_name, student_limit, teacher_limit, expires_at, changed_by)
			VALUES ($1, 'configured', $2, $3, $4, $5, $6)`,
			schoolID, packageName, studentLimit, teacherLimit, end, actorID); err != nil {
			return nil, false, fmt.Errorf("record subscription event: %w", err)
		}
		if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_subscription_purchased", "school_order", id, map[string]any{
			"invoice": invoice, "amount": amount, "expires_at": end,
		}); err != nil {
			return nil, false, err
		}
	} else {
		next := "cancelled"
		if err := tx.QueryRow(ctx, `
			UPDATE school_orders SET status=$2, updated_at=NOW()
			WHERE id=$1 AND status='pending' RETURNING id::text`, id, next).Scan(&id); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, false, domain.ErrSchoolOrderNotPending
			}
			return nil, false, fmt.Errorf("cancel school order: %w", err)
		}
	}
	order, err := scanSchoolOrder(tx.QueryRow(ctx, `SELECT `+schoolOrderColumns+` FROM school_orders WHERE id=$1`, id))
	if err != nil {
		return nil, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, false, err
	}
	return order, true, nil
}

// GetBillingStatus membaca kondisi langganan untuk operator sekolah aktif.
func (r *SchoolBillingRepository) GetBillingStatus(ctx context.Context, actorID, schoolID string) (*domain.SchoolBillingStatus, error) {
	var status domain.SchoolBillingStatus
	err := r.db.QueryRow(ctx, `
		SELECT s.id::text, COALESCE(sub.plan_name, ''), COALESCE(sub.student_limit, 0),
		       COALESCE(sub.teacher_limit, 0), sub.expires_at,
		       (SELECT COUNT(*) FROM school_memberships m WHERE m.school_id=s.id AND m.role='student' AND m.status='active'),
		       (SELECT COUNT(*) FROM school_memberships m WHERE m.school_id=s.id AND m.role='teacher' AND m.status='active'),
		       (SELECT status FROM schools WHERE id=s.id)
		FROM schools s
		LEFT JOIN school_subscriptions sub ON sub.school_id=s.id
		WHERE s.id=$1 AND EXISTS (
			SELECT 1 FROM school_memberships sm
			WHERE sm.school_id=s.id AND sm.user_id=$2 AND sm.role='operator' AND sm.status='active'
		)`, schoolID, actorID).Scan(
		&status.SchoolID, &status.PlanName, &status.StudentLimit, &status.TeacherLimit,
		&status.ExpiresAt, &status.Students, &status.Teachers, &status.SchoolStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSchoolAccessDenied
	}
	if err != nil {
		return nil, fmt.Errorf("get school billing status: %w", err)
	}
	status.Active = status.ExpiresAt != nil && status.ExpiresAt.After(time.Now())
	return &status, nil
}

var _ domain.SchoolBillingRepository = (*SchoolBillingRepository)(nil)

// intFrom mengonversi nilai BIGINT hasil scan (int64/nil) menjadi int.
func intFrom(value any) int {
	switch typed := value.(type) {
	case int64:
		return int(typed)
	case int32:
		return int(typed)
	default:
		return 0
	}
}
