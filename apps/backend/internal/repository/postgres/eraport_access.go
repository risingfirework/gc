package postgres

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

const reportCardJoins = `
	FROM report_cards rc
	JOIN report_periods rp ON rp.id = rc.report_period_id
	JOIN class_students cs ON cs.id = rc.class_student_id AND cs.school_id = rp.school_id
	JOIN school_classes sc ON sc.id = cs.class_id AND sc.school_id = rp.school_id
		AND sc.academic_year_id = rp.academic_year_id
`

const reportTeacherAssignment = `EXISTS (
	SELECT 1 FROM class_subject_teachers cst
	WHERE cst.school_id = rp.school_id AND cst.class_id = cs.class_id
	  AND cst.teacher_user_id = :actor
)`

func reportAccess(actor string, includeStudent bool) string {
	student := ""
	if includeStudent {
		student = " OR (sm.role = 'student' AND cs.student_user_id = :actor)"
	}
	predicate := `EXISTS (
		SELECT 1 FROM school_memberships sm
		WHERE sm.school_id = rp.school_id AND sm.user_id = :actor AND sm.status = 'active'
		  AND (sm.role IN ('operator', 'principal')
		    OR (sm.role = 'teacher' AND ` + reportTeacherAssignment + `)` + student + `)
	)`
	return strings.ReplaceAll(predicate, ":actor", actor)
}

func requireReportRead(ctx context.Context, db *pgxpool.Pool, actorID, schoolID, cardID string, denied error) error {
	var allowed bool
	err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 `+reportCardJoins+`
		WHERE rp.school_id = $1 AND rc.id = $2 AND `+reportAccess("$3", true)+`)`,
		schoolID, cardID, actorID).Scan(&allowed)
	if err != nil {
		return err
	}
	if !allowed {
		return denied
	}
	return nil
}
