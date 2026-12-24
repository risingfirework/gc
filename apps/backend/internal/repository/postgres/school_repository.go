package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

type SchoolRepository struct {
	db *pgxpool.Pool
}

func NewSchoolRepository(db *pgxpool.Pool) *SchoolRepository {
	return &SchoolRepository{db: db}
}

func (r *SchoolRepository) Create(ctx context.Context, input domain.CreateSchoolRequest, operatorID string) (*domain.School, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var school domain.School
	err = tx.QueryRow(ctx, `
		INSERT INTO schools (name, npsn, address, phone, email)
		VALUES ($1, NULLIF($2, ''), $3, $4, $5)
		RETURNING id, name, COALESCE(slug, ''), COALESCE(npsn, ''), address, phone, email, logo_url, primary_color, created_at, updated_at
	`, input.Name, input.NPSN, input.Address, input.Phone, input.Email).Scan(
		&school.ID, &school.Name, &school.Slug, &school.NPSN, &school.Address,
		&school.Phone, &school.Email, &school.LogoURL, &school.PrimaryColor, &school.CreatedAt, &school.UpdatedAt,
	)
	if err != nil {
		return nil, mapSchoolError(err)
	}
	if _, err = tx.Exec(ctx, `
		INSERT INTO school_memberships (school_id, user_id, role)
		VALUES ($1, $2, 'operator')
	`, school.ID, operatorID); err != nil {
		return nil, mapSchoolError(err)
	}
	if err = insertTenantAuditLog(ctx, tx, school.ID, operatorID, "school_created", "school", school.ID, map[string]string{
		"name": school.Name,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &school, nil
}

func (r *SchoolRepository) RegisterSchool(ctx context.Context, record domain.SchoolRegistrationRecord) (*domain.School, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, role, school_level, name)
		VALUES ($1, $2, 'teacher', $3, $4)
		RETURNING id
	`, record.Email, record.PasswordHash, record.SchoolLevel, record.ContactName).Scan(&userID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" &&
			(pgErr.ConstraintName == "users_email_lower_uidx" ||
				strings.Contains(pgErr.Message, "users_email_lower_uidx")) {
			return nil, domain.ErrEmailAlreadyExists
		}
		return nil, fmt.Errorf("register school operator: %w", err)
	}

	var school domain.School
	err = tx.QueryRow(ctx, `
		INSERT INTO schools (name, npsn, address, phone, email, status)
		VALUES ($1, NULLIF($2, ''), $3, $4, $5, 'pending')
		RETURNING id, name, COALESCE(slug, ''), COALESCE(npsn, ''), address, phone, email, logo_url, primary_color, status, created_at, updated_at
	`, record.SchoolName, record.NPSN, record.Address, record.Phone, record.SchoolEmail).Scan(
		&school.ID, &school.Name, &school.Slug, &school.NPSN, &school.Address,
		&school.Phone, &school.Email, &school.LogoURL, &school.PrimaryColor, &school.Status, &school.CreatedAt, &school.UpdatedAt,
	)
	if err != nil {
		return nil, mapSchoolError(err)
	}
	if _, err = tx.Exec(ctx, `
		INSERT INTO school_memberships (school_id, user_id, role)
		VALUES ($1, $2, 'operator')
	`, school.ID, userID); err != nil {
		return nil, mapSchoolError(err)
	}
	if err = insertTenantAuditLog(ctx, tx, school.ID, userID, "school_registered", "school", school.ID, map[string]string{
		"name": school.Name,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &school, nil
}

func (r *SchoolRepository) ListForUser(ctx context.Context, userID string) ([]domain.School, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.name, COALESCE(s.slug, ''), COALESCE(s.npsn, ''), s.address, s.phone, s.email, s.logo_url, s.primary_color, s.created_at, s.updated_at,
		       s.question_bank_tenant_only, s.branding_locked,
		       EXISTS (SELECT 1 FROM school_memberships sm WHERE sm.school_id=s.id AND sm.user_id=$1 AND sm.role='student' AND sm.status='active'),
		       ARRAY(SELECT sm.role FROM school_memberships sm WHERE sm.school_id=s.id AND sm.user_id=$1 AND sm.status='active' ORDER BY sm.role)
		FROM schools s
		WHERE EXISTS (
			SELECT 1 FROM school_memberships sm
			WHERE sm.school_id = s.id AND sm.user_id = $1 AND sm.status = 'active'
		) AND s.status = 'active'
		ORDER BY s.name, s.id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	schools := make([]domain.School, 0)
	for rows.Next() {
		var item domain.School
		if err := rows.Scan(&item.ID, &item.Name, &item.Slug, &item.NPSN, &item.Address, &item.Phone, &item.Email, &item.LogoURL, &item.PrimaryColor, &item.CreatedAt, &item.UpdatedAt, &item.QuestionBankTenantOnly, &item.BrandingLocked, &item.IsStudent, &item.MembershipRoles); err != nil {
			return nil, err
		}
		schools = append(schools, item)
	}
	return schools, rows.Err()
}

func (r *SchoolRepository) GetMembership(ctx context.Context, userID, schoolID string) (*domain.SchoolMembership, error) {
	var membership domain.SchoolMembership
	err := r.db.QueryRow(ctx, `
		SELECT m.id, m.school_id, m.user_id, m.role, m.status, m.created_at
		FROM school_memberships m
		JOIN schools s ON s.id = m.school_id
		WHERE m.user_id = $1 AND m.school_id = $2 AND m.status = 'active' AND s.status = 'active'
	`, userID, schoolID).Scan(
		&membership.ID, &membership.SchoolID, &membership.UserID,
		&membership.Role, &membership.Status, &membership.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSchoolAccessDenied
	}
	if err != nil {
		return nil, fmt.Errorf("get school membership: %w", err)
	}
	return &membership, nil
}

func (r *SchoolRepository) ListAcademicYears(ctx context.Context, actorID, schoolID string) ([]domain.AcademicYear, error) {
	var hasMembership bool
	if err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2 AND status = 'active'
		)
	`, actorID, schoolID).Scan(&hasMembership); err != nil {
		return nil, err
	}
	if !hasMembership {
		return nil, domain.ErrSchoolAccessDenied
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, school_id, name, starts_on::text, ends_on::text, is_current, created_at
		FROM academic_years
		WHERE school_id = $1
		ORDER BY starts_on DESC, name DESC, id
	`, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	years := make([]domain.AcademicYear, 0)
	for rows.Next() {
		var year domain.AcademicYear
		if err := rows.Scan(&year.ID, &year.SchoolID, &year.Name, &year.StartsOn, &year.EndsOn, &year.IsCurrent, &year.CreatedAt); err != nil {
			return nil, err
		}
		years = append(years, year)
	}
	return years, rows.Err()
}

func (r *SchoolRepository) CreateAcademicYear(ctx context.Context, actorID, schoolID string, input domain.CreateAcademicYearRequest) (*domain.AcademicYear, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var lockedSchoolID string
	if err := tx.QueryRow(ctx, `SELECT id FROM schools WHERE id = $1 FOR UPDATE`, schoolID).Scan(&lockedSchoolID); err != nil {
		return nil, err
	}
	var isOperator bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2 AND role = 'operator' AND status = 'active'
		)
	`, actorID, schoolID).Scan(&isOperator); err != nil {
		return nil, err
	}
	if !isOperator {
		return nil, domain.ErrSchoolAccessDenied
	}
	if input.IsCurrent {
		if _, err := tx.Exec(ctx, `UPDATE academic_years SET is_current = FALSE WHERE school_id = $1`, schoolID); err != nil {
			return nil, err
		}
	}

	var year domain.AcademicYear
	err = tx.QueryRow(ctx, `
		INSERT INTO academic_years (school_id, name, starts_on, ends_on, is_current)
		VALUES ($1, $2, $3::date, $4::date, $5)
		RETURNING id, school_id, name, starts_on::text, ends_on::text, is_current, created_at
	`, schoolID, input.Name, input.StartsOn, input.EndsOn, input.IsCurrent).Scan(
		&year.ID, &year.SchoolID, &year.Name, &year.StartsOn, &year.EndsOn, &year.IsCurrent, &year.CreatedAt,
	)
	if err != nil {
		return nil, mapSchoolError(err)
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_academic_year_created", "academic_year", year.ID, map[string]string{
		"name":       year.Name,
		"starts_on":  year.StartsOn,
		"ends_on":    year.EndsOn,
		"is_current": fmt.Sprint(year.IsCurrent),
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &year, nil
}

func (r *SchoolRepository) SetCurrentAcademicYear(ctx context.Context, actorID, schoolID, yearID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var lockedSchoolID string
	if err := tx.QueryRow(ctx, `SELECT id FROM schools WHERE id = $1 FOR UPDATE`, schoolID).Scan(&lockedSchoolID); err != nil {
		return err
	}
	var isOperator bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2 AND role = 'operator' AND status = 'active'
		)
	`, actorID, schoolID).Scan(&isOperator); err != nil {
		return err
	}
	if !isOperator {
		return domain.ErrSchoolAccessDenied
	}

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM academic_years WHERE id = $1 AND school_id = $2)`, yearID, schoolID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return domain.ErrAcademicYearNotFound
	}
	if _, err := tx.Exec(ctx, `UPDATE academic_years SET is_current = FALSE WHERE school_id = $1 AND is_current`, schoolID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE academic_years SET is_current = TRUE WHERE id = $1 AND school_id = $2`, yearID, schoolID); err != nil {
		return err
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_academic_year_set_current", "academic_year", yearID, map[string]string{
		"is_current": "true",
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *SchoolRepository) ListSchoolClasses(ctx context.Context, actorID, schoolID, academicYearID string) ([]domain.SchoolClass, error) {
	var hasMembership bool
	if err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2 AND status = 'active'
		)
	`, actorID, schoolID).Scan(&hasMembership); err != nil {
		return nil, err
	}
	if !hasMembership {
		return nil, domain.ErrSchoolAccessDenied
	}

	rows, err := r.db.Query(ctx, `
		SELECT sc.id, sc.school_id, sc.academic_year_id, sc.name, sc.grade_level, sc.created_at
		FROM school_classes sc
		JOIN academic_years ay ON ay.school_id = sc.school_id AND ay.id = sc.academic_year_id
		WHERE sc.school_id = $1 AND ($2 = '' OR sc.academic_year_id::text = $2)
		ORDER BY ay.is_current DESC, ay.starts_on DESC, sc.grade_level, sc.name, sc.id
	`, schoolID, academicYearID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	classes := make([]domain.SchoolClass, 0)
	for rows.Next() {
		var item domain.SchoolClass
		if err := rows.Scan(&item.ID, &item.SchoolID, &item.AcademicYearID, &item.Name, &item.GradeLevel, &item.CreatedAt); err != nil {
			return nil, err
		}
		classes = append(classes, item)
	}
	return classes, rows.Err()
}

func (r *SchoolRepository) CreateSchoolClass(ctx context.Context, actorID, schoolID string, input domain.CreateSchoolClassRequest) (*domain.SchoolClass, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var lockedSchoolID string
	if err := tx.QueryRow(ctx, `SELECT id FROM schools WHERE id = $1 FOR UPDATE`, schoolID).Scan(&lockedSchoolID); err != nil {
		return nil, err
	}
	var isOperator bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2 AND role = 'operator' AND status = 'active'
		)
	`, actorID, schoolID).Scan(&isOperator); err != nil {
		return nil, err
	}
	if !isOperator {
		return nil, domain.ErrSchoolAccessDenied
	}
	var yearExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM academic_years WHERE school_id = $1 AND id = $2)`, schoolID, input.AcademicYearID).Scan(&yearExists); err != nil {
		return nil, err
	}
	if !yearExists {
		return nil, domain.ErrAcademicYearNotFound
	}

	var item domain.SchoolClass
	err = tx.QueryRow(ctx, `
		INSERT INTO school_classes (school_id, academic_year_id, name, grade_level)
		VALUES ($1, $2, $3, $4)
		RETURNING id, school_id, academic_year_id, name, grade_level, created_at
	`, schoolID, input.AcademicYearID, input.Name, input.GradeLevel).Scan(
		&item.ID, &item.SchoolID, &item.AcademicYearID, &item.Name, &item.GradeLevel, &item.CreatedAt,
	)
	if err != nil {
		return nil, mapSchoolError(err)
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_class_created", "school_class", item.ID, map[string]string{
		"academic_year_id": item.AcademicYearID,
		"name":             item.Name,
		"grade_level":      item.GradeLevel,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *SchoolRepository) ListSchoolSubjects(ctx context.Context, actorID, schoolID string) ([]domain.SchoolSubject, error) {
	var hasMembership bool
	if err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2 AND status = 'active'
		)
	`, actorID, schoolID).Scan(&hasMembership); err != nil {
		return nil, err
	}
	if !hasMembership {
		return nil, domain.ErrSchoolAccessDenied
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, school_id, code, name, is_active, created_at
		FROM school_subjects
		WHERE school_id = $1
		ORDER BY is_active DESC, name, code, id
	`, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subjects := make([]domain.SchoolSubject, 0)
	for rows.Next() {
		var item domain.SchoolSubject
		if err := rows.Scan(&item.ID, &item.SchoolID, &item.Code, &item.Name, &item.IsActive, &item.CreatedAt); err != nil {
			return nil, err
		}
		subjects = append(subjects, item)
	}
	return subjects, rows.Err()
}

func (r *SchoolRepository) CreateSchoolSubject(ctx context.Context, actorID, schoolID string, input domain.CreateSchoolSubjectRequest) (*domain.SchoolSubject, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var lockedSchoolID string
	if err := tx.QueryRow(ctx, `SELECT id FROM schools WHERE id = $1 FOR UPDATE`, schoolID).Scan(&lockedSchoolID); err != nil {
		return nil, err
	}
	var isOperator bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2 AND role = 'operator' AND status = 'active'
		)
	`, actorID, schoolID).Scan(&isOperator); err != nil {
		return nil, err
	}
	if !isOperator {
		return nil, domain.ErrSchoolAccessDenied
	}

	var item domain.SchoolSubject
	err = tx.QueryRow(ctx, `
		INSERT INTO school_subjects (school_id, code, name)
		VALUES ($1, $2, $3)
		RETURNING id, school_id, code, name, is_active, created_at
	`, schoolID, input.Code, input.Name).Scan(
		&item.ID, &item.SchoolID, &item.Code, &item.Name, &item.IsActive, &item.CreatedAt,
	)
	if err != nil {
		return nil, mapSchoolError(err)
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_subject_created", "school_subject", item.ID, map[string]string{
		"code": item.Code,
		"name": item.Name,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *SchoolRepository) UpdateBranding(ctx context.Context, actorID, schoolID string, input domain.UpdateSchoolBrandingRequest) (*domain.School, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Nilai branding saat ini dibutuhkan untuk memulihkan elemen yang dikunci.
	var beforeLogo, beforeColor string
	err = tx.QueryRow(ctx, `SELECT logo_url, primary_color FROM schools WHERE id=$1`, schoolID).Scan(&beforeLogo, &beforeColor)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSchoolNotFound
	}
	if err != nil {
		return nil, err
	}
	var school domain.School
	var locked bool
	err = tx.QueryRow(ctx, `
		UPDATE schools s
		SET name = $3, slug = NULLIF($4, ''), logo_url = $5, primary_color = $6
		WHERE s.id = $1 AND EXISTS (
			SELECT 1 FROM school_memberships sm
			WHERE sm.school_id = s.id AND sm.user_id = $2
			  AND sm.role = 'operator' AND sm.status = 'active'
		)
		RETURNING s.id, s.name, COALESCE(s.slug, ''), COALESCE(s.npsn, ''), s.address, s.phone, s.email,
		          s.logo_url, s.primary_color, s.created_at, s.updated_at, s.branding_locked
	`, schoolID, actorID, input.Name, input.Slug, input.LogoURL, input.PrimaryColor).Scan(
		&school.ID, &school.Name, &school.Slug, &school.NPSN, &school.Address, &school.Phone, &school.Email,
		&school.LogoURL, &school.PrimaryColor, &school.CreatedAt, &school.UpdatedAt, &locked,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSchoolAccessDenied
	}
	if err != nil {
		return nil, mapSchoolError(err)
	}
	// Saat branding dikunci platform, operator tetap boleh mengganti nama/slug
	// tetapi elemen visual (logo, warna) dipulihkan ke nilai sebelum perubahan.
	if locked {
		if _, err := tx.Exec(ctx, `UPDATE schools SET logo_url=$2, primary_color=$3 WHERE id=$1`, schoolID, beforeLogo, beforeColor); err != nil {
			return nil, err
		}
		school.LogoURL = beforeLogo
		school.PrimaryColor = beforeColor
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_branding_updated", "school", schoolID, map[string]any{
		"updated_fields": []string{"name", "slug", "logo_url", "primary_color"}, "branding_locked": locked,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &school, nil
}

// SetSchoolBrandingLock mengunci/buka elemen branding wajib oleh admin platform.
func (r *SchoolRepository) SetSchoolBrandingLock(ctx context.Context, actorID, schoolID string, locked bool) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := tx.Exec(ctx, `UPDATE schools SET branding_locked=$1, updated_at=NOW() WHERE id=$2`, locked, schoolID)
	if err != nil {
		return fmt.Errorf("set school branding lock: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrSchoolNotFound
	}
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_branding_lock_changed", "school", schoolID, map[string]bool{
		"branding_locked": locked,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// SetQuestionBankMode diatur operator: bank soal tenant hanya tampil internal
// (tenantOnly) atau masuk katalog platform.
func (r *SchoolRepository) SetQuestionBankMode(ctx context.Context, actorID, schoolID string, tenantOnly bool) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := requireSchoolOperator(ctx, tx, actorID, schoolID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE schools SET question_bank_tenant_only=$1, updated_at=NOW() WHERE id=$2`, tenantOnly, schoolID); err != nil {
		return fmt.Errorf("set school question bank mode: %w", err)
	}
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_question_bank_mode_changed", "school", schoolID, map[string]bool{
		"question_bank_tenant_only": tenantOnly,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *SchoolRepository) AddMember(ctx context.Context, actorID, schoolID string, input domain.AddSchoolMemberRequest) (*domain.SchoolMembership, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := requireSchoolOperator(ctx, tx, actorID, schoolID); err != nil {
		return nil, err
	}
	if input.Role == domain.SchoolRoleStudent || input.Role == domain.SchoolRoleTeacher {
		if err := lockSchoolCapacity(ctx, tx, schoolID); err != nil {
			return nil, err
		}
	}
	var membership domain.SchoolMembership
	err = tx.QueryRow(ctx, `
		WITH authorized AS (
			SELECT 1 FROM school_memberships
			WHERE school_id = $1 AND user_id = $2 AND role = 'operator' AND status = 'active'
		)
		INSERT INTO school_memberships (school_id, user_id, role)
		SELECT $1, $3, $4
		WHERE EXISTS (SELECT 1 FROM authorized)
		RETURNING id, school_id, user_id, role, status, created_at
	`, schoolID, actorID, input.UserID, input.Role).Scan(
		&membership.ID, &membership.SchoolID, &membership.UserID,
		&membership.Role, &membership.Status, &membership.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		var isOperator bool
		authErr := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM school_memberships
				WHERE user_id = $1 AND school_id = $2 AND role = 'operator' AND status = 'active'
			)
		`, actorID, schoolID).Scan(&isOperator)
		if authErr != nil {
			return nil, authErr
		}
		if !isOperator {
			return nil, domain.ErrSchoolAccessDenied
		}
		return nil, domain.ErrInvalidSchoolRequest
	}
	if err != nil {
		return nil, mapSchoolError(err)
	}
	if input.Role == domain.SchoolRoleStudent || input.Role == domain.SchoolRoleTeacher {
		if err := checkSchoolCapacity(ctx, tx, schoolID, input.Role); err != nil {
			return nil, err
		}
	}
	if err = insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_member_added", "school_membership", membership.ID, map[string]string{
		"role":    membership.Role,
		"user_id": membership.UserID,
	}); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &membership, nil
}

func (r *SchoolRepository) ListMembers(ctx context.Context, actorID, schoolID string, includeSuspended bool) ([]domain.SchoolMembership, error) {
	canList, err := r.isOperatorOrPrincipal(ctx, actorID, schoolID)
	if err != nil {
		return nil, err
	}
	if !canList {
		return nil, domain.ErrSchoolAccessDenied
	}
	rows, err := r.db.Query(ctx, `
		SELECT sm.id, sm.school_id, sm.user_id, sm.role, sm.status, sm.created_at, u.name, u.email
		FROM school_memberships sm JOIN users u ON u.id = sm.user_id
		WHERE sm.school_id = $1 AND (sm.status = 'active' OR ($2 AND sm.status = 'suspended'))
		ORDER BY sm.role, u.name, u.email, sm.id
	`, schoolID, includeSuspended)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.SchoolMembership, 0)
	for rows.Next() {
		var item domain.SchoolMembership
		if err := rows.Scan(&item.ID, &item.SchoolID, &item.UserID, &item.Role, &item.Status, &item.CreatedAt, &item.Name, &item.Email); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *SchoolRepository) SetMemberStatus(ctx context.Context, actorID, schoolID, membershipID, status string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := lockSchoolCapacity(ctx, tx, schoolID); err != nil {
		return err
	}
	if err := requireSchoolOperator(ctx, tx, actorID, schoolID); err != nil {
		return err
	}
	var role, oldStatus string
	err = tx.QueryRow(ctx, `SELECT role, status FROM school_memberships
		WHERE id=$1 AND school_id=$2 FOR UPDATE`, membershipID, schoolID).Scan(&role, &oldStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrSchoolMembershipNotFound
	}
	if err != nil {
		return err
	}
	if (role != domain.SchoolRoleStudent && role != domain.SchoolRoleTeacher) ||
		(oldStatus != "active" && oldStatus != "suspended") || (status != "active" && status != "suspended") {
		return domain.ErrInvalidSchoolRequest
	}
	if oldStatus == status {
		return tx.Commit(ctx)
	}
	if _, err := tx.Exec(ctx, `UPDATE school_memberships SET status=$1 WHERE id=$2 AND school_id=$3`, status, membershipID, schoolID); err != nil {
		return err
	}
	if status == "active" {
		if err := checkSchoolCapacity(ctx, tx, schoolID, role); err != nil {
			return err
		}
	}
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "school_member_status_changed", "school_membership", membershipID, map[string]string{
		"role": role, "previous_status": oldStatus, "status": status,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *SchoolRepository) ListAuditLogs(ctx context.Context, actorID, schoolID string, limit int) ([]domain.AuditLogEntry, error) {
	canList, err := r.isOperatorOrPrincipal(ctx, actorID, schoolID)
	if err != nil {
		return nil, err
	}
	if !canList {
		return nil, domain.ErrSchoolAccessDenied
	}
	if limit <= 0 || limit > 200 {
		limit = 100
	}

	rows, err := r.db.Query(ctx, `
		SELECT id::text, COALESCE(school_id::text, ''), COALESCE(actor_id::text, ''),
		       COALESCE(actor_email, ''), action, entity_type, entity_id, detail, created_at
		FROM audit_logs
		WHERE school_id = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2
	`, schoolID, limit)
	if err != nil {
		return nil, fmt.Errorf("list school audit logs: %w", err)
	}
	defer rows.Close()

	items := make([]domain.AuditLogEntry, 0)
	for rows.Next() {
		var item domain.AuditLogEntry
		if err := rows.Scan(
			&item.ID, &item.SchoolID, &item.ActorID, &item.ActorEmail,
			&item.Action, &item.EntityType, &item.EntityID, &item.Detail, &item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *SchoolRepository) CanManage(ctx context.Context, actorID, schoolID string) (bool, error) {
	return r.isOperator(ctx, actorID, schoolID)
}

func insertTenantAuditLog(ctx context.Context, tx pgx.Tx, schoolID, actorID, action, entityType, entityID string, detail any) error {
	detailJSON, err := json.Marshal(detail)
	if err != nil {
		return fmt.Errorf("marshal tenant audit detail: %w", err)
	}
	var actorEmail string
	if err := tx.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, actorID).Scan(&actorEmail); err != nil {
		return fmt.Errorf("load tenant audit actor: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (school_id, actor_id, actor_email, action, entity_type, entity_id, detail)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, schoolID, actorID, actorEmail, action, entityType, entityID, string(detailJSON)); err != nil {
		return fmt.Errorf("insert tenant audit log: %w", err)
	}
	return nil
}

func (r *SchoolRepository) isOperator(ctx context.Context, userID, schoolID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2 AND role = 'operator' AND status = 'active'
		)
	`, userID, schoolID).Scan(&exists)
	return exists, err
}

func (r *SchoolRepository) isOperatorOrPrincipal(ctx context.Context, userID, schoolID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id = $1 AND school_id = $2
			  AND role IN ('operator', 'principal') AND status = 'active'
		)
	`, userID, schoolID).Scan(&exists)
	return exists, err
}

func mapSchoolError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if pgErr.ConstraintName == "schools_npsn_uidx" {
			return domain.ErrSchoolExists
		}
		if pgErr.ConstraintName == "academic_years_school_name_unique" {
			return domain.ErrAcademicYearExists
		}
		if pgErr.ConstraintName == "school_classes_school_year_name_unique" {
			return domain.ErrSchoolClassExists
		}
		if pgErr.ConstraintName == "school_subjects_school_code_unique" {
			return domain.ErrSchoolSubjectExists
		}
		if pgErr.ConstraintName == "schools_slug_key" {
			return domain.ErrInvalidSchoolSlug
		}
		if pgErr.ConstraintName == "school_domains_domain_key" || pgErr.ConstraintName == "school_domains_domain_unique" {
			return domain.ErrInvalidSchoolDomain
		}
		return domain.ErrSchoolMemberExists
	}
	return err
}
