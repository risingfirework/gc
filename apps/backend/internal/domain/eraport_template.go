package domain

import "errors"

var ErrInvalidReportTemplate = errors.New("konfigurasi template raport tidak valid")

type ReportTemplate struct {
	Level             string   `json:"level"`
	Title             string   `json:"title"`
	IncludeAttendance bool     `json:"include_attendance"`
	IncludeActivities bool     `json:"include_activities"`
	Sections          []string `json:"sections"`
}

func DefaultReportTemplate(level string) (ReportTemplate, error) {
	template := ReportTemplate{
		Level:             level,
		Title:             "Rapor Peserta Didik",
		IncludeAttendance: true,
		IncludeActivities: true,
		Sections:          []string{"identity", "grades", "attendance", "notes", "approval"},
	}
	switch level {
	case "SD":
		template.Sections = append(template.Sections, "learning_goals", "profile_lulusan")
	case "SMP":
		template.Sections = append(template.Sections, "profile_lulusan", "transcript")
	case "SMA":
		template.Sections = append(template.Sections, "subject_groups", "profile_lulusan", "transcript")
	case "SMK":
		template.Sections = append(template.Sections, "profile_lulusan", "pkl", "ukk", "skill_passport")
	default:
		return ReportTemplate{}, ErrInvalidReportTemplate
	}
	return template, nil
}
