//go:build integration

package postgres

import (
	"context"
	"testing"
	"time"

	"tka/apps/backend/internal/domain"
)

func TestIntegrationSubscriptionHistoryAndHelp(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()
	users := NewUserRepository(pool)
	operator := &domain.User{Email: "history-operator@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := users.Create(ctx, operator); err != nil {
		t.Fatal(err)
	}
	schools := NewSchoolRepository(pool)
	school, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "History school"}, operator.ID)
	if err != nil {
		t.Fatal(err)
	}
	one, two := 10, 20
	if err := schools.SetSubscription(ctx, operator.ID, school.ID, domain.SchoolSubscriptionInput{
		PlanName: "Pilot", StudentLimit: &one, TeacherLimit: &two, ExpiresAt: time.Now().Add(24 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	events, err := schools.ListSubscriptionEvents(ctx, school.ID)
	if err != nil || len(events) != 1 || events[0].Action != "configured" || events[0].PlanName != "Pilot" ||
		events[0].StudentLimit == nil || *events[0].StudentLimit != 10 {
		t.Fatalf("configured event: %+v, %v", events, err)
	}
	if err := schools.SetSubscription(ctx, operator.ID, school.ID, domain.SchoolSubscriptionInput{
		PlanName: "Pilot 2", StudentLimit: &two, TeacherLimit: &two, ExpiresAt: time.Now().Add(48 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if err := schools.SetSchoolStatus(ctx, operator.ID, school.ID, "archived"); err != nil {
		t.Fatal(err)
	}
	events, err = schools.ListSubscriptionEvents(ctx, school.ID)
	if err != nil || len(events) != 3 || events[0].Action != "removed" {
		t.Fatalf("removal event: %+v, %v", events, err)
	}

	admin := NewAdminRepository(pool)
	settings, err := admin.GetSiteSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings.HelpContent = "## Cara masuk\nBuka portal sekolah."
	saved, err := admin.UpdateSiteSettings(ctx, *settings)
	if err != nil {
		t.Fatal(err)
	}
	if saved.HelpContent != settings.HelpContent {
		t.Fatalf("help content not persisted: %q", saved.HelpContent)
	}
	reloaded, err := admin.GetSiteSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.HelpContent != settings.HelpContent {
		t.Fatalf("help content reload mismatch: %q", reloaded.HelpContent)
	}
}

func TestIntegrationTenantPackageVisibility(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()
	users := NewUserRepository(pool)
	member := &domain.User{Email: "tenant-member@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	outsider := &domain.User{Email: "tenant-outsider@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := users.Create(ctx, member); err != nil {
		t.Fatal(err)
	}
	if err := users.Create(ctx, outsider); err != nil {
		t.Fatal(err)
	}
	schools := NewSchoolRepository(pool)
	school, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Visibility school"}, member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := schools.AddMember(ctx, member.ID, school.ID, domain.AddSchoolMemberRequest{UserID: member.ID, Role: domain.SchoolRoleStudent}); err != nil {
		t.Fatal(err)
	}

	payments := NewPaymentRepository(pool)
	var platformID, tenantID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO packages(title,description,price,validity_days,status,jenjang,exam_type,visibility)
		VALUES('Platform paket','uji',5000,30,'active','SMA','sell','platform') RETURNING id`).Scan(&platformID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO packages(title,description,price,validity_days,status,jenjang,exam_type,visibility,tenant_school_id)
		VALUES('Tenant paket','uji',5000,30,'active','SMA','sell','tenant',$1) RETURNING id`, school.ID).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}

	anonymous, err := payments.ListPackages(ctx, 10, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(anonymous) != 1 || anonymous[0].Title != "Platform paket" {
		t.Fatalf("anonymous catalog: %+v", anonymous)
	}
	inside, err := payments.ListPackages(ctx, 10, 0, member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(inside) != 2 {
		t.Fatalf("member catalog: %+v", inside)
	}
	outside, err := payments.ListPackages(ctx, 10, 0, outsider.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(outside) != 1 {
		t.Fatalf("outsider catalog: %+v", outside)
	}

	tenant, err := payments.GetPackage(ctx, tenantID)
	if err != nil {
		t.Fatal(err)
	}
	if tenant.Visibility != "tenant" || tenant.TenantSchoolID != school.ID {
		t.Fatalf("package visibility: %+v", tenant)
	}
	isMember, err := payments.IsSchoolMember(ctx, school.ID, member.ID)
	if err != nil || !isMember {
		t.Fatalf("member check: %v, %v", isMember, err)
	}
	isOutsider, err := payments.IsSchoolMember(ctx, school.ID, outsider.ID)
	if err != nil || isOutsider {
		t.Fatalf("outsider check: %v, %v", isOutsider, err)
	}
}

func TestIntegrationSchoolBrandingLockAndMode(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()
	users := NewUserRepository(pool)
	operator := &domain.User{Email: "lock-operator@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
	if err := users.Create(ctx, operator); err != nil {
		t.Fatal(err)
	}
	schools := NewSchoolRepository(pool)
	school, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Lock school"}, operator.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Set branding awal yang lengkap, lalu kunci.
	if _, err := schools.UpdateBranding(ctx, operator.ID, school.ID, domain.UpdateSchoolBrandingRequest{
		Name: "Lock school", Slug: "lock-school", LogoURL: "/api/v1/media/0f9e8d7c-6b5a-4321-fedc-ba9876543210", PrimaryColor: "#00a894",
	}); err != nil {
		t.Fatal(err)
	}
	if err := schools.SetSchoolBrandingLock(ctx, operator.ID, school.ID, true); err != nil {
		t.Fatal(err)
	}
	// Operator masih boleh mengubah nama, tetapi logo dan warna tetap terkunci.
	updated, err := schools.UpdateBranding(ctx, operator.ID, school.ID, domain.UpdateSchoolBrandingRequest{
		Name: "Lock school baru", LogoURL: "/api/v1/media/11111111-2222-3333-4444-555555555555", PrimaryColor: "#ff0000",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Lock school baru" {
		t.Fatalf("locked name must stay editable: %+v", updated)
	}
	if updated.LogoURL != "/api/v1/media/0f9e8d7c-6b5a-4321-fedc-ba9876543210" || updated.PrimaryColor != "#00a894" {
		t.Fatalf("locked visual changed: %+v", updated)
	}
	if err := schools.SetSchoolBrandingLock(ctx, operator.ID, "00000000-0000-0000-0000-0000000000ff", true); err != domain.ErrSchoolNotFound {
		t.Fatalf("unknown school lock: %v", err)
	}
	if err := schools.SetQuestionBankMode(ctx, operator.ID, school.ID, true); err != nil {
		t.Fatal(err)
	}
	list, err := schools.ListForUser(ctx, operator.ID)
	if err != nil || len(list) != 1 || !list[0].BrandingLocked || !list[0].QuestionBankTenantOnly {
		t.Fatalf("school flags after updates: %+v, %v", list, err)
	}
	teacher := NewTeacherRepository(pool)
	teacherID := operator.ID
	schoolID, tenantOnly, err := teacher.SchoolQuestionBankMode(ctx, teacherID)
	if err != nil {
		t.Fatal(err)
	}
	if schoolID != "" || tenantOnly {
		t.Fatalf("operator account must not resolve teacher mode: %s, %v", schoolID, tenantOnly)
	}
	if err := schools.SetSchoolBrandingLock(ctx, operator.ID, school.ID, false); err != nil {
		t.Fatal(err)
	}
	list, err = schools.ListForUser(ctx, operator.ID)
	if err != nil || len(list) != 1 || list[0].BrandingLocked {
		t.Fatalf("unlock failed: %+v, %v", list, err)
	}
}
