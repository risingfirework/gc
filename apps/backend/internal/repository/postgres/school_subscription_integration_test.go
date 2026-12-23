//go:build integration

package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"tka/apps/backend/internal/domain"
)

func TestIntegrationSchoolMemberStatus(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()
	users := NewUserRepository(pool)
	user := func(email string) string {
		t.Helper()
		u := &domain.User{Email: email, PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
		return u.ID
	}
	operator, outsider := user("status-operator@example.com"), user("status-outsider@example.com")
	principal := user("status-principal@example.com")
	studentA, studentB := user("status-a@example.com"), user("status-b@example.com")
	schools := NewSchoolRepository(pool)
	school, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Status school"}, operator)
	if err != nil {
		t.Fatal(err)
	}
	otherSchool, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Other school"}, outsider)
	if err != nil {
		t.Fatal(err)
	}
	add := func(actor, schoolID, userID, role string) *domain.SchoolMembership {
		t.Helper()
		member, err := schools.AddMember(ctx, actor, schoolID, domain.AddSchoolMemberRequest{UserID: userID, Role: role})
		if err != nil {
			t.Fatal(err)
		}
		return member
	}
	a := add(operator, school.ID, studentA, domain.SchoolRoleStudent)
	b := add(operator, school.ID, studentB, domain.SchoolRoleStudent)
	add(operator, school.ID, principal, domain.SchoolRolePrincipal)
	add(outsider, otherSchool.ID, studentA, domain.SchoolRoleStudent)
	if err := schools.SetMemberStatus(ctx, outsider, school.ID, a.ID, "suspended"); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("outsider change status: %v", err)
	}
	if err := schools.SetMemberStatus(ctx, outsider, otherSchool.ID, a.ID, "suspended"); !errors.Is(err, domain.ErrSchoolMembershipNotFound) {
		t.Fatalf("cross-school membership: %v", err)
	}
	if err := schools.SetMemberStatus(ctx, principal, school.ID, a.ID, "suspended"); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("principal cannot change status: %v", err)
	}
	for _, member := range []*domain.SchoolMembership{a, b} {
		if err := schools.SetMemberStatus(ctx, operator, school.ID, member.ID, "suspended"); err != nil {
			t.Fatal(err)
		}
	}
	active, err := schools.ListMembers(ctx, operator, school.ID, false)
	if err != nil || len(active) != 2 {
		t.Fatalf("active list: %+v, %v", active, err)
	}
	all, err := schools.ListMembers(ctx, operator, school.ID, true)
	if err != nil || len(all) != 4 {
		t.Fatalf("list including suspended: %+v, %v", all, err)
	}
	other, err := schools.ListMembers(ctx, outsider, otherSchool.ID, false)
	if err != nil || len(other) != 2 {
		t.Fatalf("other school unaffected: %+v, %v", other, err)
	}
	if _, err := schools.ListMembers(ctx, principal, school.ID, true); err != nil {
		t.Fatalf("principal can list suspended members: %v", err)
	}
	for _, member := range active {
		if err := schools.SetMemberStatus(ctx, operator, school.ID, member.ID, "suspended"); !errors.Is(err, domain.ErrInvalidSchoolRequest) {
			t.Fatalf("operator or principal cannot be suspended: %v", err)
		}
	}
	one := 1
	input := domain.SchoolSubscriptionInput{PlanName: "Sekolah", StudentLimit: &one, TeacherLimit: &one, ExpiresAt: time.Now().Add(time.Hour)}
	if err := schools.SetSubscription(ctx, operator, school.ID, input); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, id := range []string{a.ID, b.ID} {
		go func(id string) {
			<-start
			results <- schools.SetMemberStatus(ctx, operator, school.ID, id, "active")
		}(id)
	}
	close(start)
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	if first != nil || !errors.Is(second, domain.ErrSchoolCapacityExceeded) {
		t.Fatalf("concurrent reactivation: %v, %v", first, second)
	}
	all, err = schools.ListMembers(ctx, operator, school.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	var suspended string
	for _, member := range all {
		if member.Status == "suspended" {
			suspended = member.ID
		}
	}
	input.ExpiresAt = time.Now().Add(-time.Hour)
	if err := schools.SetSubscription(ctx, operator, school.ID, input); err != nil {
		t.Fatal(err)
	}
	if err := schools.SetMemberStatus(ctx, operator, school.ID, suspended, "active"); !errors.Is(err, domain.ErrSchoolCapacityExceeded) {
		t.Fatalf("expired plan reactivation: %v", err)
	}
	var auditCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE school_id=$1 AND action='school_member_status_changed'`, school.ID).Scan(&auditCount); err != nil || auditCount != 3 {
		t.Fatalf("status audit entries: %d, %v", auditCount, err)
	}
}

func TestIntegrationSchoolSubscriptionCapacity(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()
	users := NewUserRepository(pool)
	user := func(email string) string {
		t.Helper()
		u := &domain.User{Email: email, PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
		return u.ID
	}
	operator := user("subscription-operator@example.com")
	studentA := user("subscription-a@example.com")
	studentB := user("subscription-b@example.com")
	teacher := user("subscription-teacher@example.com")
	other := user("subscription-other@example.com")
	schools := NewSchoolRepository(pool)
	school, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Capacity school"}, operator)
	if err != nil {
		t.Fatal(err)
	}
	add := func(userID, role string) error {
		_, err := schools.AddMember(ctx, operator, school.ID, domain.AddSchoolMemberRequest{UserID: userID, Role: role})
		return err
	}
	if err := add(teacher, domain.SchoolRoleTeacher); err != nil {
		t.Fatalf("school without subscription: %v", err)
	}
	one := 1
	input := domain.SchoolSubscriptionInput{PlanName: "Sekolah", StudentLimit: &one, TeacherLimit: &one, ExpiresAt: time.Now().Add(time.Hour)}
	if err := schools.SetSubscription(ctx, operator, school.ID, input); err != nil {
		t.Fatal(err)
	}
	items, err := schools.ListSubscriptions(ctx)
	if err != nil || len(items) != 1 || !items[0].Configured || items[0].Teachers != 1 || items[0].StudentLimit != 1 {
		t.Fatalf("subscriptions: %+v, %v", items, err)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, id := range []string{studentA, studentB} {
		go func(id string) {
			<-start
			results <- add(id, domain.SchoolRoleStudent)
		}(id)
	}
	close(start)
	first, second := <-results, <-results
	if first != nil {
		first, second = second, first
	}
	if first != nil || !errors.Is(second, domain.ErrSchoolCapacityExceeded) {
		t.Fatalf("concurrent student additions: %v, %v", first, second)
	}
	if err := add(other, domain.SchoolRoleTeacher); !errors.Is(err, domain.ErrSchoolCapacityExceeded) {
		t.Fatalf("teacher limit: %v", err)
	}
	records := []domain.StudentImportRecord{{Row: 2, Name: "Import A", NISN: "1111111111"}, {Row: 3, Name: "Import B", NISN: "2222222222"}}
	if _, err := schools.ImportStudents(ctx, operator, school.ID, "SMA", records); !errors.Is(err, domain.ErrSchoolCapacityExceeded) {
		t.Fatalf("import beyond capacity: %v", err)
	}
	var created int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE nisn IN ('1111111111','2222222222')`).Scan(&created); err != nil || created != 0 {
		t.Fatalf("rejected import must roll back users: %d, %v", created, err)
	}
	ten := 10
	input.StudentLimit = &ten
	input.TeacherLimit = &ten
	input.ExpiresAt = time.Now().Add(-time.Hour)
	if err := schools.SetSubscription(ctx, operator, school.ID, input); err != nil {
		t.Fatal(err)
	}
	if err := add(other, domain.SchoolRoleStudent); !errors.Is(err, domain.ErrSchoolCapacityExceeded) {
		t.Fatalf("expired subscription: %v", err)
	}
	existing, err := schools.ImportTeachers(ctx, operator, school.ID, "SMA", []domain.TeacherImportRecord{
		{Row: 2, Name: "Existing teacher", Email: "subscription-teacher@example.com"},
	})
	if err != nil || existing.Skipped != 1 || existing.Imported != 0 {
		t.Fatalf("existing member import after expiration: %+v, %v", existing, err)
	}
	if _, err := schools.ImportTeachers(ctx, operator, school.ID, "SMA", []domain.TeacherImportRecord{
		{Row: 2, Name: "New teacher", Email: "subscription-new@example.com"},
	}); !errors.Is(err, domain.ErrSchoolCapacityExceeded) {
		t.Fatalf("teacher import after expiration: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE email='subscription-new@example.com'`).Scan(&created); err != nil || created != 0 {
		t.Fatalf("rejected teacher import must roll back user: %d, %v", created, err)
	}
	members, err := schools.ListMembers(ctx, operator, school.ID, false)
	if err != nil || len(members) != 3 {
		t.Fatalf("expired subscription must preserve membership access: %+v, %v", members, err)
	}
}

func TestIntegrationSchoolDomainBranding(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()
	users := NewUserRepository(pool)
	operator := &domain.User{Email: "domain-operator@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := users.Create(ctx, operator); err != nil {
		t.Fatal(err)
	}
	schools := NewSchoolRepository(pool)
	school, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "SD Domain"}, operator.ID)
	if err != nil {
		t.Fatal(err)
	}
	other, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "SMP Domain"}, operator.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := schools.UpdateBranding(ctx, operator.ID, school.ID, domain.UpdateSchoolBrandingRequest{
		Name: "SD Domain", Slug: "sd-domain", PrimaryColor: "#123456",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := schools.UpdateBranding(ctx, operator.ID, other.ID, domain.UpdateSchoolBrandingRequest{
		Name: "SMP Domain", Slug: "sd-domain", PrimaryColor: "#123456",
	}); !errors.Is(err, domain.ErrInvalidSchoolSlug) {
		t.Fatalf("duplicate slug: %v", err)
	}
	branding, err := schools.ResolveBranding(ctx, "", "SD-DOMAIN", "")
	if err != nil || branding == nil || branding.ID != school.ID || branding.MatchedBy != "slug" {
		t.Fatalf("resolve by slug: %+v, %v", branding, err)
	}
	if branding, err := schools.ResolveBranding(ctx, "", "missing", ""); err != nil || branding != nil {
		t.Fatalf("unknown slug: %+v, %v", branding, err)
	}
	domain1, err := schools.AddDomain(ctx, operator.ID, school.ID, "sdsatu.example.id")
	if err != nil || domain1.Domain != "sdsatu.example.id" {
		t.Fatalf("add domain: %+v, %v", domain1, err)
	}
	if _, err := schools.AddDomain(ctx, operator.ID, other.ID, "sdsatu.example.id"); !errors.Is(err, domain.ErrInvalidSchoolDomain) {
		t.Fatalf("duplicate domain: %v", err)
	}
	branding, err = schools.ResolveBranding(ctx, "SDSATU.example.id", "", "")
	if err != nil || branding == nil || branding.ID != school.ID || branding.MatchedBy != "domain" {
		t.Fatalf("resolve by domain: %+v, %v", branding, err)
	}
	list, err := schools.ListDomains(ctx, operator.ID, school.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("list domains: %+v, %v", list, err)
	}
	outsider := &domain.User{Email: "domain-outsider@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := users.Create(ctx, outsider); err != nil {
		t.Fatal(err)
	}
	if _, err := schools.ListDomains(ctx, outsider.ID, school.ID); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("outsider list domains: %v", err)
	}
	if err := schools.RemoveDomain(ctx, operator.ID, domain1.ID); err != nil {
		t.Fatal(err)
	}
	if branding, err := schools.ResolveBranding(ctx, "sdsatu.example.id", "", ""); err != nil || branding != nil {
		t.Fatalf("removed domain still resolves: %+v, %v", branding, err)
	}
	if err := schools.RemoveDomain(ctx, operator.ID, domain1.ID); !errors.Is(err, domain.ErrSchoolDomainNotFound) {
		t.Fatalf("remove again: %v", err)
	}
}

func TestIntegrationSchoolTenantStatus(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()
	users := NewUserRepository(pool)
	operator := &domain.User{Email: "tenant-status@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := users.Create(ctx, operator); err != nil {
		t.Fatal(err)
	}
	student := &domain.User{Email: "tenant-student@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := users.Create(ctx, student); err != nil {
		t.Fatal(err)
	}
	schools := NewSchoolRepository(pool)
	school, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Tenant status"}, operator.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := schools.AddMember(ctx, operator.ID, school.ID, domain.AddSchoolMemberRequest{UserID: student.ID, Role: domain.SchoolRoleStudent}); err != nil {
		t.Fatal(err)
	}
	if _, err := schools.GetMembership(ctx, operator.ID, school.ID); err != nil {
		t.Fatalf("active tenant access: %v", err)
	}
	if err := schools.SetSchoolStatus(ctx, operator.ID, school.ID, "deleted"); !errors.Is(err, domain.ErrInvalidSchoolStatus) {
		t.Fatalf("unknown status: %v", err)
	}
	if err := schools.SetSchoolStatus(ctx, operator.ID, school.ID, "archived"); err != nil {
		t.Fatal(err)
	}
	if err := schools.SetSchoolStatus(ctx, operator.ID, school.ID, "suspended"); !errors.Is(err, domain.ErrInvalidSchoolStatus) {
		t.Fatalf("archived -> suspended must be rejected: %v", err)
	}
	if _, err := schools.GetMembership(ctx, operator.ID, school.ID); !errors.Is(err, domain.ErrSchoolAccessDenied) {
		t.Fatalf("archived tenant still grants membership: %v", err)
	}
	if branding, err := schools.ResolveBranding(ctx, "", "", school.ID); err != nil || branding != nil {
		t.Fatalf("archived tenant must not resolve branding: %+v, %v", branding, err)
	}
	list, err := schools.ListForUser(ctx, operator.ID)
	if err != nil || len(list) != 0 {
		t.Fatalf("archived tenant must hide from list: %+v, %v", list, err)
	}
	if err := schools.SetSchoolStatus(ctx, operator.ID, school.ID, "active"); err != nil {
		t.Fatal(err)
	}
	if err := schools.SetSchoolStatus(ctx, operator.ID, school.ID, "active"); err != nil {
		t.Fatalf("idempotent status change: %v", err)
	}
	if _, err := schools.GetMembership(ctx, operator.ID, school.ID); err != nil {
		t.Fatalf("reactivated tenant access: %v", err)
	}
	if err := schools.SetSchoolStatus(ctx, operator.ID, school.ID, "suspended"); err != nil {
		t.Fatal(err)
	}
	if err := schools.SetSchoolStatus(ctx, operator.ID, school.ID, "archived"); err != nil {
		t.Fatalf("suspended -> archived: %v", err)
	}
	logs, err := schools.ListAuditLogs(ctx, operator.ID, school.ID, 20)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, entry := range logs {
		if entry.Action == "school_status_changed" {
			seen++
		}
	}
	if seen < 3 {
		t.Fatalf("expected status audit entries, got %d in %+v", seen, logs)
	}
}

func TestIntegrationSchoolInvoiceReconciliation(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()
	users := NewUserRepository(pool)
	operator := &domain.User{Email: "invoice-operator@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := users.Create(ctx, operator); err != nil {
		t.Fatal(err)
	}
	schools := NewSchoolRepository(pool)
	school, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Invoice school"}, operator.ID)
	if err != nil {
		t.Fatal(err)
	}
	amount := int64(250000)
	if _, err := schools.IssueInvoice(ctx, operator.ID, school.ID, domain.IssueSchoolInvoiceInput{AmountIDR: &amount}); !errors.Is(err, domain.ErrInvalidSchoolSubscription) {
		t.Fatalf("invoice without plan: %v", err)
	}
	one := 10
	if err := schools.SetSubscription(ctx, operator.ID, school.ID, domain.SchoolSubscriptionInput{
		PlanName: "Pilot", StudentLimit: &one, TeacherLimit: &one, ExpiresAt: time.Now().Add(24 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	first, err := schools.IssueInvoice(ctx, operator.ID, school.ID, domain.IssueSchoolInvoiceInput{AmountIDR: &amount, Note: "Termin 1"})
	if err != nil || first.PlanName != "Pilot" || first.StudentLimit != 10 || first.Status != domain.SchoolInvoiceIssued || first.InvoiceNumber == "" {
		t.Fatalf("issued invoice: %+v, %v", first, err)
	}
	if _, err := schools.IssueInvoice(ctx, operator.ID, school.ID, domain.IssueSchoolInvoiceInput{AmountIDR: &amount}); !errors.Is(err, domain.ErrSchoolInvoiceConflict) {
		t.Fatalf("second open invoice: %v", err)
	}
	paid, err := schools.ReconcileInvoice(ctx, operator.ID, first.ID, domain.ReconcileSchoolInvoiceInput{Status: domain.SchoolInvoicePaid, PaymentReference: "TRF-1"})
	if err != nil || paid.Status != domain.SchoolInvoicePaid || paid.ReconciledAt == nil {
		t.Fatalf("paid invoice: %+v, %v", paid, err)
	}
	if _, err := schools.ReconcileInvoice(ctx, operator.ID, first.ID, domain.ReconcileSchoolInvoiceInput{Status: domain.SchoolInvoiceVoid, Note: "salah"}); !errors.Is(err, domain.ErrSchoolInvoiceConflict) {
		t.Fatalf("paid invoice is final: %v", err)
	}
	second, err := schools.IssueInvoice(ctx, operator.ID, school.ID, domain.IssueSchoolInvoiceInput{AmountIDR: &amount})
	if err != nil {
		t.Fatal(err)
	}
	voided, err := schools.ReconcileInvoice(ctx, operator.ID, second.ID, domain.ReconcileSchoolInvoiceInput{Status: domain.SchoolInvoiceVoid, Note: "dibatalkan"})
	if err != nil || voided.Status != domain.SchoolInvoiceVoid {
		t.Fatalf("void invoice: %+v, %v", voided, err)
	}
	if _, err := schools.ReconcileInvoice(ctx, operator.ID, "75000000-0000-0000-0000-000000000099", domain.ReconcileSchoolInvoiceInput{Status: domain.SchoolInvoicePaid, PaymentReference: "X"}); !errors.Is(err, domain.ErrSchoolInvoiceNotFound) {
		t.Fatalf("missing invoice: %v", err)
	}
	logs, err := schools.ListAuditLogs(ctx, operator.ID, school.ID, 20)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, log := range logs {
		seen[log.Action] = true
	}
	for _, action := range []string{"school_invoice_issued", "school_invoice_paid", "school_invoice_voided"} {
		if !seen[action] {
			t.Fatalf("missing audit %s in %+v", action, logs)
		}
	}
}
