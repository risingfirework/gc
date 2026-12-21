//go:build integration

package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	deliveryhttp "tka/apps/backend/internal/delivery/http"
	"tka/apps/backend/internal/domain"
	"tka/apps/backend/internal/service"
)

type reportHTTPTestAuth struct{ domain.AuthService }

func (reportHTTPTestAuth) ValidateAccessToken(_ context.Context, token string) (*domain.AuthClaims, error) {
	return &domain.AuthClaims{UserID: token}, nil
}

func TestIntegrationEReportAssignmentAccess(t *testing.T) {
	pool := applyMigrations(t, assignmentTestDatabase(t))
	ctx := context.Background()
	users := &UserRepository{db: pool}
	user := func(name string) *domain.User {
		t.Helper()
		u := &domain.User{Email: "report-" + name + "@example.com", PasswordHash: "hash", Role: "student", SchoolLevel: "SMA"}
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
		return u
	}
	operator, teacher, teacherB := user("operator"), user("teacher"), user("teacher-b")
	student, studentB, principal, outsider := user("student"), user("student-b"), user("principal"), user("outsider")
	schools := NewSchoolRepository(pool)
	school, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Report school"}, operator.ID)
	if err != nil {
		t.Fatal(err)
	}
	otherSchool, err := schools.Create(ctx, domain.CreateSchoolRequest{Name: "Other school"}, outsider.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []domain.AddSchoolMemberRequest{
		{UserID: teacher.ID, Role: domain.SchoolRoleTeacher},
		{UserID: teacherB.ID, Role: domain.SchoolRoleTeacher},
		{UserID: student.ID, Role: domain.SchoolRoleStudent},
		{UserID: studentB.ID, Role: domain.SchoolRoleStudent},
		{UserID: principal.ID, Role: domain.SchoolRolePrincipal},
	} {
		if _, err := schools.AddMember(ctx, operator.ID, school.ID, m); err != nil {
			t.Fatal(err)
		}
	}
	year, err := schools.CreateAcademicYear(ctx, operator.ID, school.ID, domain.CreateAcademicYearRequest{
		Name: "2026/2027", StartsOn: "2026-07-01", EndsOn: "2027-06-30",
	})
	if err != nil {
		t.Fatal(err)
	}
	class := func(name string) *domain.SchoolClass {
		t.Helper()
		c, err := schools.CreateSchoolClass(ctx, operator.ID, school.ID, domain.CreateSchoolClassRequest{AcademicYearID: year.ID, Name: name, GradeLevel: "SMA"})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	first, second := class("A"), class("B")
	subject := func(code string) *domain.SchoolSubject {
		t.Helper()
		s, err := schools.CreateSchoolSubject(ctx, operator.ID, school.ID, domain.CreateSchoolSubjectRequest{Code: code, Name: code})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	math, science := subject("MAT"), subject("SCI")
	for _, assignment := range []struct{ classID, studentID string }{{first.ID, student.ID}, {second.ID, studentB.ID}} {
		if err := schools.AssignClassStudent(ctx, operator.ID, school.ID, assignment.classID, assignment.studentID); err != nil {
			t.Fatal(err)
		}
	}
	for _, assignment := range []struct{ classID, teacherID, subjectID string }{
		{first.ID, teacher.ID, math.ID}, {first.ID, teacherB.ID, science.ID}, {second.ID, teacherB.ID, math.ID},
	} {
		if err := schools.AssignClassTeacher(ctx, operator.ID, school.ID, assignment.classID, assignment.teacherID, assignment.subjectID); err != nil {
			t.Fatal(err)
		}
	}
	var periodID string
	if err := pool.QueryRow(ctx, `INSERT INTO report_periods (school_id, academic_year_id, name, semester) VALUES ($1,$2,'Ganjil','ganjil') RETURNING id`, school.ID, year.ID).Scan(&periodID); err != nil {
		t.Fatal(err)
	}
	makeCard := func(classID, studentID string) string {
		t.Helper()
		var id string
		err := pool.QueryRow(ctx, `INSERT INTO report_cards (report_period_id, class_student_id)
			SELECT $1, id FROM class_students WHERE class_id=$2 AND student_user_id=$3 RETURNING id`, periodID, classID, studentID).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	cardA, cardB := makeCard(first.ID, student.ID), makeCard(second.ID, studentB.ID)
	cards, grades := NewEReportCardRepository(pool), NewEReportGradeRepository(pool)
	common, approvals := NewEReportCommonRepository(pool), NewEReportApprovalRepository(pool)
	score := 85.0
	input := domain.UpsertReportCardGradeRequest{SubjectID: math.ID, Score: &score}

	router := deliveryhttp.NewRouter(reportHTTPTestAuth{}, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), "", deliveryhttp.RouterOptions{
		School:          service.NewSchoolService(schools),
		EReport:         service.NewEReportService(NewEReportRepository(pool)),
		EReportCard:     service.NewEReportCardService(cards),
		EReportGrade:    service.NewEReportGradeService(grades),
		EReportCommon:   service.NewEReportCommonService(common),
		EReportApproval: service.NewEReportApprovalService(approvals),
		Document:        service.NewEReportDocumentService(NewEReportDocumentRepository(pool)),
	})
	request := func(actor, method, path, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+actor)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s %s: got HTTP %d, want %d: %s", method, path, rec.Code, status, rec.Body.String())
		}
		return rec
	}
	base := "/api/v1/schools/" + school.ID + "/report-cards/"
	generateBody := fmt.Sprintf(`{"period_id":%q,"class_id":%q}`, periodID, first.ID)
	request(teacher.ID, http.MethodPost, base+"generate", generateBody, http.StatusForbidden)
	request(operator.ID, http.MethodPost, base+"generate", `{"period_id":"bad","class_id":"bad"}`, http.StatusUnprocessableEntity)
	generated := request(operator.ID, http.MethodPost, base+"generate", generateBody, http.StatusOK)
	var generation domain.GenerateReportCardsResult
	if err := json.Unmarshal(generated.Body.Bytes(), &generation); err != nil || generation.Created != 0 || generation.Skipped != 1 {
		t.Fatalf("HTTP generation result: %+v, %v", generation, err)
	}
	request(teacher.ID, http.MethodGet, "/api/v1/schools/", "", http.StatusOK)
	request(teacher.ID, http.MethodGet, "/api/v1/schools/"+school.ID+"/classes?academic_year_id="+year.ID, "", http.StatusOK)
	request(teacher.ID, http.MethodGet, "/api/v1/schools/"+school.ID+"/report-periods/", "", http.StatusOK)
	anonymous := httptest.NewRecorder()
	router.ServeHTTP(anonymous, httptest.NewRequest(http.MethodGet, base, nil))
	if anonymous.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous report cards: HTTP %d", anonymous.Code)
	}
	var cardList struct {
		Cards []domain.ReportCardSummary `json:"report_cards"`
	}
	if err := json.Unmarshal(request(teacher.ID, http.MethodGet, base, "", http.StatusOK).Body.Bytes(), &cardList); err != nil ||
		len(cardList.Cards) != 1 || cardList.Cards[0].ID != cardA {
		t.Fatalf("HTTP teacher card list: %+v, %v", cardList.Cards, err)
	}
	var detail struct {
		Card domain.ReportCardSummary `json:"report_card"`
	}
	if err := json.Unmarshal(request(teacher.ID, http.MethodGet, base+cardA, "", http.StatusOK).Body.Bytes(), &detail); err != nil ||
		len(detail.Card.EditableSubjects) != 1 || detail.Card.EditableSubjects[0].ID != math.ID {
		t.Fatalf("HTTP teacher detail: %+v, %v", detail.Card, err)
	}
	for _, suffix := range []string{"", "/grades", "/approvals", "/attendance", "/extracurriculars", "/notes"} {
		request(teacher.ID, http.MethodGet, base+cardB+suffix, "", http.StatusForbidden)
	}
	for _, suffix := range []string{"/grades", "/approvals", "/attendance", "/extracurriculars", "/notes"} {
		request(teacher.ID, http.MethodGet, base+cardA+suffix, "", http.StatusOK)
	}
	var emptyAttendance struct {
		Attendance *domain.ReportAttendance `json:"attendance"`
	}
	if err := json.Unmarshal(request(teacher.ID, http.MethodGet, base+cardA+"/attendance", "", http.StatusOK).Body.Bytes(), &emptyAttendance); err != nil || emptyAttendance.Attendance != nil {
		t.Fatalf("HTTP unfilled attendance: %+v, %v", emptyAttendance.Attendance, err)
	}
	request(teacher.ID, http.MethodGet, base+cardA+"/grades/", "", http.StatusOK)
	request(teacher.ID, http.MethodGet, base+cardA+"/approvals/", "", http.StatusOK)
	request(teacher.ID, http.MethodPost, base+cardA+"/grades", fmt.Sprintf(`{"subject_id":%q,"score":85}`, science.ID), http.StatusForbidden)
	request(teacher.ID, http.MethodPost, base+cardA+"/grades", fmt.Sprintf(`{"subject_id":%q,"score":85}`, math.ID), http.StatusOK)
	request(teacher.ID, http.MethodPost, base+cardA+"/grades/", fmt.Sprintf(`{"subject_id":%q,"score":85}`, math.ID), http.StatusOK)
	request(teacher.ID, http.MethodGet, base+"summary", "", http.StatusForbidden)
	request(student.ID, http.MethodGet, base+"summary", "", http.StatusForbidden)
	request(operator.ID, http.MethodGet, base+"summary?period_id=invalid", "", http.StatusUnprocessableEntity)
	var summary struct {
		Items []domain.ReportGradeSummary `json:"summary"`
	}
	if err := json.Unmarshal(request(principal.ID, http.MethodGet, base+"summary?period_id="+periodID, "", http.StatusOK).Body.Bytes(), &summary); err != nil ||
		len(summary.Items) != 1 || summary.Items[0].AverageScore != 85 || summary.Items[0].Count != 1 ||
		summary.Items[0].ClassID != first.ID || summary.Items[0].TeacherID != teacher.ID || summary.Items[0].SubjectID != math.ID {
		t.Fatalf("HTTP grade summary: %+v, %v", summary.Items, err)
	}
	request(teacher.ID, http.MethodPut, base+cardB+"/attendance", `{"sick_days":1,"permission_days":0,"absent_days":0}`, http.StatusForbidden)
	request(teacher.ID, http.MethodPut, base+cardA+"/attendance", `{"sick_days":1,"permission_days":0,"absent_days":0}`, http.StatusOK)
	request(teacher.ID, http.MethodPut, base+cardA+"/notes", `{"note_type":"homeroom","content":"Baik"}`, http.StatusOK)
	var listed struct {
		Grades []domain.ReportCardGrade `json:"grades"`
	}
	if err := json.Unmarshal(request(student.ID, http.MethodGet, base+cardA+"/grades", "", http.StatusOK).Body.Bytes(), &listed); err != nil ||
		len(listed.Grades) != 1 || listed.Grades[0].SubjectID != math.ID || listed.Grades[0].Score == nil || *listed.Grades[0].Score != 85 {
		t.Fatalf("HTTP student grades: %+v, %v", listed.Grades, err)
	}
	request(student.ID, http.MethodGet, base+cardB+"/grades", "", http.StatusForbidden)
	request(teacher.ID, http.MethodPost, base+cardB+"/approvals", `{"role":"teacher","status":"approved"}`, http.StatusForbidden)
	request(teacher.ID, http.MethodPost, base+cardA+"/approvals", `{"role":"teacher","status":"approved"}`, http.StatusOK)
	request(principal.ID, http.MethodPost, base+cardA+"/approvals", `{"role":"principal","status":"approved"}`, http.StatusOK)
	documentBody := `{"document_number":"REPORT-TEST","title":"Raport","school_level":"SMA"}`
	request(teacher.ID, http.MethodPost, base+cardA+"/documents", documentBody, http.StatusForbidden)
	var document struct {
		Item domain.IssuedDocument `json:"document"`
	}
	if err := json.Unmarshal(request(principal.ID, http.MethodPost, base+cardA+"/documents", documentBody, http.StatusCreated).Body.Bytes(), &document); err != nil || document.Item.BarcodeToken == "" {
		t.Fatalf("HTTP issue document: %+v, %v", document.Item, err)
	}
	request(principal.ID, http.MethodPost, base+cardA+"/documents/", documentBody, http.StatusCreated)
	pdf := httptest.NewRecorder()
	router.ServeHTTP(pdf, httptest.NewRequest(http.MethodGet, "/api/v1/documents/"+document.Item.BarcodeToken+".pdf", nil))
	if pdf.Code != http.StatusOK || pdf.Header().Get("Content-Type") != "application/pdf" || !strings.HasPrefix(pdf.Body.String(), "%PDF-") {
		t.Fatalf("public PDF: status=%d type=%q", pdf.Code, pdf.Header().Get("Content-Type"))
	}

	card, err := cards.GetCard(ctx, teacher.ID, school.ID, cardA)
	if err != nil || len(card.EditableSubjects) != 1 || card.EditableSubjects[0].ID != math.ID || !card.CanApproveTeacher || !card.CanEditComponents || card.CanIssueDocument {
		t.Fatalf("assigned teacher capabilities: %+v, %v", card, err)
	}
	list, err := cards.ListCards(ctx, teacher.ID, school.ID, "")
	if err != nil || len(list) != 1 || list[0].ID != cardA {
		t.Fatalf("teacher card list: %+v, %v", list, err)
	}
	if _, err := cards.GetCard(ctx, teacher.ID, school.ID, cardB); !errors.Is(err, domain.ErrReportCardAccessDenied) {
		t.Fatalf("other class card: %v", err)
	}
	if _, err := cards.GetCard(ctx, teacher.ID, otherSchool.ID, cardA); !errors.Is(err, domain.ErrReportCardAccessDenied) {
		t.Fatalf("other school card: %v", err)
	}
	if _, err := grades.Upsert(ctx, teacher.ID, school.ID, cardA, input); err != nil {
		t.Fatalf("assigned subject: %v", err)
	}
	if _, err := grades.Upsert(ctx, teacher.ID, school.ID, cardB, input); !errors.Is(err, domain.ErrGradeAccessDenied) {
		t.Fatalf("other class write: %v", err)
	}
	input.SubjectID = science.ID
	if _, err := grades.Upsert(ctx, teacher.ID, school.ID, cardA, input); !errors.Is(err, domain.ErrGradeAccessDenied) {
		t.Fatalf("other subject write: %v", err)
	}
	if _, err := grades.Upsert(ctx, teacherB.ID, school.ID, cardA, input); err != nil {
		t.Fatalf("second teacher write: %v", err)
	}
	readGrades, err := grades.List(ctx, teacher.ID, school.ID, cardA)
	if err != nil || len(readGrades) != 2 || readGrades[0].SubjectName == "" {
		t.Fatalf("assigned class grades: %+v, %v", readGrades, err)
	}
	if _, err := grades.List(ctx, teacher.ID, school.ID, cardB); !errors.Is(err, domain.ErrGradeAccessDenied) {
		t.Fatalf("other class grades: %v", err)
	}
	if _, err := grades.List(ctx, student.ID, school.ID, cardB); !errors.Is(err, domain.ErrGradeAccessDenied) {
		t.Fatalf("other student grades: %v", err)
	}
	if attendance, err := common.GetAttendance(ctx, teacher.ID, school.ID, cardA); err != nil || attendance == nil || attendance.SickDays != 1 {
		t.Fatalf("saved attendance: %+v, %v", attendance, err)
	}
	if _, err := common.GetAttendance(ctx, teacher.ID, school.ID, cardB); !errors.Is(err, domain.ErrCommonReportAccessDenied) {
		t.Fatalf("other class attendance: %v", err)
	}
	if _, err := common.UpsertAttendance(ctx, teacher.ID, school.ID, cardB, domain.UpsertAttendanceRequest{}); !errors.Is(err, domain.ErrCommonReportAccessDenied) {
		t.Fatalf("other class attendance write: %v", err)
	}
	if _, err := common.ListExtracurriculars(ctx, teacher.ID, school.ID, cardB); !errors.Is(err, domain.ErrCommonReportAccessDenied) {
		t.Fatalf("other class extracurriculars: %v", err)
	}
	if _, err := common.UpsertExtracurricular(ctx, teacher.ID, school.ID, cardB, domain.UpsertExtracurricularRequest{Name: "Club"}); !errors.Is(err, domain.ErrCommonReportAccessDenied) {
		t.Fatalf("other class extracurricular write: %v", err)
	}
	if _, err := common.ListNotes(ctx, teacher.ID, school.ID, cardB); !errors.Is(err, domain.ErrCommonReportAccessDenied) {
		t.Fatalf("other class notes: %v", err)
	}
	if _, err := common.UpsertNote(ctx, teacher.ID, school.ID, cardB, domain.UpsertReportNoteRequest{NoteType: "homeroom", Content: "Note"}); !errors.Is(err, domain.ErrCommonReportAccessDenied) {
		t.Fatalf("other class note write: %v", err)
	}
	if _, err := approvals.List(ctx, teacher.ID, school.ID, cardB); !errors.Is(err, domain.ErrApprovalAccessDenied) {
		t.Fatalf("other class approvals: %v", err)
	}
	approval := domain.ApproveReportCardRequest{Role: "teacher", Status: "approved"}
	if _, err := approvals.Approve(ctx, teacher.ID, school.ID, cardB, approval); !errors.Is(err, domain.ErrApprovalAccessDenied) {
		t.Fatalf("other class approval: %v", err)
	}
	if _, err := approvals.Approve(ctx, teacher.ID, school.ID, cardA, approval); err != nil {
		t.Fatalf("assigned class approval: %v", err)
	}
	if _, err := approvals.Approve(ctx, principal.ID, school.ID, cardA, domain.ApproveReportCardRequest{Role: "principal", Status: "approved"}); err != nil {
		t.Fatalf("principal approval: %v", err)
	}
	for _, actor := range []string{operator.ID, principal.ID} {
		items, err := cards.ListCards(ctx, actor, school.ID, "")
		if err != nil || len(items) != 2 {
			t.Fatalf("staff card list: %+v, %v", items, err)
		}
	}
	principalCard, err := cards.GetCard(ctx, principal.ID, school.ID, cardA)
	if err != nil || !principalCard.CanEditComponents || !principalCard.CanApprovePrincipal || !principalCard.CanIssueDocument || principalCard.CanApproveTeacher || len(principalCard.EditableSubjects) != 0 {
		t.Fatalf("principal capabilities: %+v, %v", principalCard, err)
	}
	studentCard, err := cards.GetCard(ctx, student.ID, school.ID, cardA)
	if err != nil || studentCard.CanEditComponents || studentCard.CanApproveTeacher || studentCard.CanApprovePrincipal || studentCard.CanIssueDocument || len(studentCard.EditableSubjects) != 0 {
		t.Fatalf("student capabilities: %+v, %v", studentCard, err)
	}
	if _, err := grades.List(ctx, student.ID, school.ID, cardA); err != nil {
		t.Fatalf("own grades: %v", err)
	}
	if _, err := cards.GetCard(ctx, outsider.ID, school.ID, cardA); !errors.Is(err, domain.ErrReportCardAccessDenied) {
		t.Fatalf("other school member: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE school_memberships SET status='suspended' WHERE school_id=$1 AND user_id=$2 AND role='teacher'`, school.ID, teacher.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := cards.GetCard(ctx, teacher.ID, school.ID, cardA); !errors.Is(err, domain.ErrReportCardAccessDenied) {
		t.Fatalf("suspended teacher: %v", err)
	}
	if _, err := schools.AddMember(ctx, operator.ID, school.ID, domain.AddSchoolMemberRequest{UserID: teacher.ID, Role: domain.SchoolRoleOperator}); err != nil {
		t.Fatal(err)
	}
	list, err = cards.ListCards(ctx, teacher.ID, school.ID, "")
	if err != nil || len(list) != 2 {
		t.Fatalf("active operator and suspended teacher: %+v, %v", list, err)
	}
	input.SubjectID = math.ID
	if _, err := grades.Upsert(ctx, teacher.ID, school.ID, cardA, input); !errors.Is(err, domain.ErrGradeAccessDenied) {
		t.Fatalf("suspended teacher with operator role writes grade: %v", err)
	}
	activeSchools, err := schools.ListForUser(ctx, teacher.ID)
	if err != nil || len(activeSchools) != 1 || len(activeSchools[0].MembershipRoles) != 1 || activeSchools[0].MembershipRoles[0] != "operator" {
		t.Fatalf("suspended school role excluded: %+v, %v", activeSchools, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE school_memberships SET status='active' WHERE school_id=$1 AND user_id=$2 AND role='teacher'`, school.ID, teacher.ID); err != nil {
		t.Fatal(err)
	}
	list, err = cards.ListCards(ctx, teacher.ID, school.ID, "")
	if err != nil || len(list) != 2 {
		t.Fatalf("multiple active roles duplicate cards: %+v, %v", list, err)
	}
	userSchools, err := schools.ListForUser(ctx, teacher.ID)
	if err != nil || len(userSchools) != 1 {
		t.Fatalf("multiple active roles duplicate schools: %+v, %v", userSchools, err)
	}
	if len(userSchools[0].MembershipRoles) != 2 || userSchools[0].MembershipRoles[0] != "operator" || userSchools[0].MembershipRoles[1] != "teacher" {
		t.Fatalf("active school roles: %+v", userSchools[0].MembershipRoles)
	}
	if _, err := grades.Upsert(ctx, teacher.ID, school.ID, cardA, input); err != nil {
		t.Fatalf("teacher with multiple active roles: %v", err)
	}
	if items, err := grades.List(ctx, teacher.ID, school.ID, cardA); err != nil || len(items) != 2 {
		t.Fatalf("multiple active roles duplicate grades: %+v, %v", items, err)
	}
	if err := schools.AssignClassStudent(ctx, operator.ID, school.ID, second.ID, student.ID); err != nil {
		t.Fatal(err)
	}
	if card, err := cards.GetCard(ctx, teacher.ID, school.ID, cardA); err != nil || card.ClassID != first.ID {
		t.Fatalf("historical card after transfer: %+v, %v", card, err)
	}
	studentC := user("student-c")
	if _, err := schools.AddMember(ctx, operator.ID, school.ID, domain.AddSchoolMemberRequest{UserID: studentC.ID, Role: domain.SchoolRoleStudent}); err != nil {
		t.Fatal(err)
	}
	if err := schools.AssignClassStudent(ctx, operator.ID, school.ID, first.ID, studentC.ID); err != nil {
		t.Fatal(err)
	}
	if result, err := cards.GenerateCards(ctx, operator.ID, school.ID, domain.GenerateReportCardsRequest{PeriodID: periodID, ClassID: first.ID}); err != nil || result.Created != 1 {
		t.Fatalf("generate third student card: %+v, %v", result, err)
	}
	var cardC string
	if err := pool.QueryRow(ctx, `SELECT rc.id FROM report_cards rc JOIN class_students cs ON cs.id=rc.class_student_id
		WHERE rc.report_period_id=$1 AND cs.student_user_id=$2`, periodID, studentC.ID).Scan(&cardC); err != nil {
		t.Fatal(err)
	}
	score95 := 95.0
	if _, err := grades.Upsert(ctx, teacher.ID, school.ID, cardC, domain.UpsertReportCardGradeRequest{SubjectID: math.ID, Score: &score95}); err != nil {
		t.Fatal(err)
	}
	summaryRows, err := cards.GradeSummary(ctx, operator.ID, school.ID, periodID)
	if err != nil || len(summaryRows) != 2 {
		t.Fatalf("grouped summary: %+v, %v", summaryRows, err)
	}
	for _, row := range summaryRows {
		if row.SubjectID == math.ID && (row.Count != 2 || row.AverageScore != 90 || row.TeacherID != teacher.ID) {
			t.Fatalf("mathematics average: %+v", row)
		}
		if row.SubjectID == science.ID && (row.Count != 1 || row.AverageScore != 85 || row.TeacherID != teacherB.ID) {
			t.Fatalf("science average: %+v", row)
		}
	}
}
