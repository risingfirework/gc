package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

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
		SELECT s.id, s.name, sub.school_id IS NOT NULL, COALESCE(sub.plan_name, ''),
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
		if err := rows.Scan(&item.SchoolID, &item.SchoolName, &item.Configured, &item.PlanName,
			&item.StudentLimit, &item.TeacherLimit, &item.ExpiresAt, &item.Students, &item.Teachers); err != nil {
			return nil, fmt.Errorf("scan school subscription: %w", err)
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
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_subscription_updated", "school_subscription", schoolID, map[string]any{
		"plan_name": input.PlanName, "student_limit": *input.StudentLimit,
		"teacher_limit": *input.TeacherLimit, "expires_at": input.ExpiresAt,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
