package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"tka/apps/backend/internal/domain"
)

const brandingColumns = `
	SELECT s.id, s.name, COALESCE(s.slug, ''), s.logo_url, s.primary_color`

func scanBranding(row pgx.Row, matchedBy string) (domain.SchoolBranding, error) {
	var item domain.SchoolBranding
	err := row.Scan(&item.ID, &item.Name, &item.Slug, &item.LogoURL, &item.PrimaryColor)
	item.MatchedBy = matchedBy
	return item, err
}

// ResolveBranding mencari identitas publik sekolah melalui domain kustom,
// slug subdomain, atau ID sekolah, berurutan sesuai prioritas. Jika domain
// tidak cocok, pencarian berlanjut ke slug/ID.
func (r *SchoolRepository) ResolveBranding(ctx context.Context, hostname, slug, schoolID string) (*domain.SchoolBranding, error) {
	hostname = strings.ToLower(strings.TrimSpace(hostname))
	slug = strings.ToLower(strings.TrimSpace(slug))
	if hostname != "" {
		item, err := scanBranding(r.db.QueryRow(ctx, brandingColumns+`
			FROM schools s JOIN school_domains d ON d.school_id = s.id WHERE d.domain = $1 AND s.status = 'active'`, hostname), "domain")
		if err == nil {
			return &item, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("resolve school branding by domain: %w", err)
		}
	}
	if slug != "" {
		return r.resolveSlug(ctx, slug)
	}
	if schoolID != "" {
		item, err := scanBranding(r.db.QueryRow(ctx, brandingColumns+` FROM schools s WHERE s.id = $1 AND s.status = 'active'`, schoolID), "id")
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, fmt.Errorf("resolve school branding by id: %w", err)
		}
		return &item, nil
	}
	return nil, nil
}

func (r *SchoolRepository) resolveSlug(ctx context.Context, slug string) (*domain.SchoolBranding, error) {
	item, err := scanBranding(r.db.QueryRow(ctx, brandingColumns+` FROM schools s WHERE LOWER(s.slug) = $1 AND s.status = 'active'`, strings.ToLower(strings.TrimSpace(slug))), "slug")
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("resolve school branding by slug: %w", err)
	}
	return &item, nil
}

// UserSchoolBranding mengembalikan identitas sekolah aktif pertama milik
// pengguna (urut sekolah terbaru bergabung) untuk konteks email transaksional.
func (r *SchoolRepository) UserSchoolBranding(ctx context.Context, userID string) (*domain.SchoolBranding, error) {
	item, err := scanBranding(r.db.QueryRow(ctx, brandingColumns+`
		FROM schools s
		JOIN school_memberships sm ON sm.school_id = s.id AND sm.user_id = $1 AND sm.status = 'active'
		WHERE s.status = 'active'
		ORDER BY sm.created_at DESC, s.id
		LIMIT 1`, userID), "membership")
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("resolve user school branding: %w", err)
	}
	return &item, nil
}

func (r *SchoolRepository) ListDomains(ctx context.Context, actorID, schoolID string) ([]domain.SchoolDomain, error) {
	canManage, err := r.isOperatorOrPrincipal(ctx, actorID, schoolID)
	if err != nil {
		return nil, err
	}
	if !canManage {
		return nil, domain.ErrSchoolAccessDenied
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, school_id, domain, created_at FROM school_domains
		WHERE school_id = $1 ORDER BY domain`, schoolID)
	if err != nil {
		return nil, fmt.Errorf("list school domains: %w", err)
	}
	defer rows.Close()
	items := make([]domain.SchoolDomain, 0)
	for rows.Next() {
		var item domain.SchoolDomain
		if err := rows.Scan(&item.ID, &item.SchoolID, &item.Domain, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan school domain: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SchoolRepository) AddDomain(ctx context.Context, actorID, schoolID, hostname string) (*domain.SchoolDomain, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := requireSchoolOperator(ctx, tx, actorID, schoolID); err != nil {
		return nil, err
	}
	var item domain.SchoolDomain
	err = tx.QueryRow(ctx, `
		INSERT INTO school_domains (school_id, domain) VALUES ($1, $2)
		RETURNING id, school_id, domain, created_at`, schoolID, hostname).Scan(
		&item.ID, &item.SchoolID, &item.Domain, &item.CreatedAt)
	if err != nil {
		return nil, mapSchoolError(err)
	}
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_domain_added", "school_domain", item.ID, map[string]string{
		"domain": item.Domain,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *SchoolRepository) RemoveDomain(ctx context.Context, actorID, domainID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var schoolID, hostname string
	err = tx.QueryRow(ctx, `
		SELECT d.school_id, d.domain FROM school_domains d
		WHERE d.id = $1
		  AND EXISTS (SELECT 1 FROM school_memberships sm
		              WHERE sm.school_id = d.school_id AND sm.user_id = $2
		                AND sm.role = 'operator' AND sm.status = 'active')
		FOR UPDATE`, domainID, actorID).Scan(&schoolID, &hostname)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrSchoolDomainNotFound
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM school_domains WHERE id = $1`, domainID); err != nil {
		return err
	}
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_domain_removed", "school_domain", domainID, map[string]string{
		"domain": hostname,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
