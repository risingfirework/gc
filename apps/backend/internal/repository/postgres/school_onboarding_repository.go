package postgres

import (
	"context"
	"fmt"

	"tka/apps/backend/internal/domain"
)

// OnboardingStatus menghitung kesiapan awal sekolah: tahun ajaran, kelas,
// mata pelajaran, guru, siswa, dan penugasan siswa ke kelas.
func (r *SchoolRepository) OnboardingStatus(ctx context.Context, actorID, schoolID string) (*domain.SchoolOnboarding, error) {
	canManage, err := r.isOperatorOrPrincipal(ctx, actorID, schoolID)
	if err != nil {
		return nil, err
	}
	if !canManage {
		return nil, domain.ErrSchoolAccessDenied
	}
	var years, classes, subjects, teachers, students, placements int
	err = r.db.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM academic_years WHERE school_id=$1),
			(SELECT COUNT(*) FROM school_classes WHERE school_id=$1),
			(SELECT COUNT(*) FROM school_subjects WHERE school_id=$1 AND is_active),
			(SELECT COUNT(*) FROM school_memberships WHERE school_id=$1 AND role='teacher' AND status='active'),
			(SELECT COUNT(*) FROM school_memberships WHERE school_id=$1 AND role='student' AND status='active'),
			(SELECT COUNT(*) FROM class_students cs
			 JOIN school_classes sc ON sc.id=cs.class_id
			 WHERE sc.school_id=$1 AND cs.status='active')`,
		schoolID).Scan(&years, &classes, &subjects, &teachers, &students, &placements)
	if err != nil {
		return nil, fmt.Errorf("school onboarding counts: %w", err)
	}
	status := &domain.SchoolOnboarding{}
	add := func(key, label string, count int) {
		done := count > 0
		status.Steps = append(status.Steps, domain.SchoolOnboardingStep{Key: key, Label: label, Done: done, Count: count})
		if done {
			status.Completed++
		}
		status.Total++
	}
	add("academic_year", "Tahun ajaran dibuat", years)
	add("class", "Kelas/rombel dibuat", classes)
	add("subject", "Mata pelajaran dibuat", subjects)
	add("teacher", "Guru diimpor atau ditambahkan", teachers)
	add("student", "Siswa diimpor atau ditambahkan", students)
	add("placement", "Siswa ditugaskan ke kelas", placements)
	return status, nil
}
