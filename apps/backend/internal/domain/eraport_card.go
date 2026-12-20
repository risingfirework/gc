package domain

import (
	"context"
	"errors"
	"time"
)

var ErrReportCardAccessDenied = errors.New("akses kartu raport ditolak")
var ErrInvalidReportCardGeneration = errors.New("periode atau kelas tidak valid")

type GenerateReportCardsRequest struct {
	PeriodID string `json:"period_id"`
	ClassID  string `json:"class_id"`
}

type GenerateReportCardsResult struct {
	Created int64 `json:"created"`
	Skipped int64 `json:"skipped"`
}

type ReportGradeSummary struct {
	PeriodID     string  `json:"period_id"`
	PeriodName   string  `json:"period_name"`
	ClassID      string  `json:"class_id"`
	ClassName    string  `json:"class_name"`
	SubjectID    string  `json:"subject_id"`
	SubjectName  string  `json:"subject_name"`
	TeacherID    string  `json:"teacher_id"`
	TeacherName  string  `json:"teacher_name"`
	Count        int64   `json:"count"`
	AverageScore float64 `json:"average_score"`
}

type SchoolCBTSummary struct {
	Period       string  `json:"period"`
	ExamID       string  `json:"exam_id"`
	ExamName     string  `json:"exam_name"`
	ClassID      string  `json:"class_id"`
	ClassName    string  `json:"class_name"`
	SubjectID    string  `json:"subject_id"`
	SubjectName  string  `json:"subject_name"`
	TeacherID    string  `json:"teacher_id"`
	TeacherName  string  `json:"teacher_name"`
	Count        int64   `json:"count"`
	AverageScore float64 `json:"average_score"`
}

type ReportCardSummary struct {
	ID                  string                  `json:"id"`
	ReportPeriodID      string                  `json:"report_period_id"`
	PeriodName          string                  `json:"period_name"`
	Semester            string                  `json:"semester"`
	StudentID           string                  `json:"student_id"`
	StudentName         string                  `json:"student_name"`
	NISN                string                  `json:"nisn,omitempty"`
	ClassID             string                  `json:"class_id"`
	ClassName           string                  `json:"class_name"`
	Status              string                  `json:"status"`
	CreatedAt           time.Time               `json:"created_at"`
	UpdatedAt           time.Time               `json:"updated_at"`
	EditableSubjects    []ReportEditableSubject `json:"editable_subjects"`
	CanEditComponents   bool                    `json:"can_edit_components"`
	CanApproveTeacher   bool                    `json:"can_approve_teacher"`
	CanApprovePrincipal bool                    `json:"can_approve_principal"`
	CanIssueDocument    bool                    `json:"can_issue_document"`
}

type ReportEditableSubject struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ReportCardService interface {
	ListCards(context.Context, string, string, string) ([]ReportCardSummary, error)
	GetCard(context.Context, string, string, string) (*ReportCardSummary, error)
	GenerateCards(context.Context, string, string, GenerateReportCardsRequest) (*GenerateReportCardsResult, error)
	GradeSummary(context.Context, string, string, string) ([]ReportGradeSummary, error)
	CBTSummary(context.Context, string, string) ([]SchoolCBTSummary, error)
}

type ReportCardRepository interface {
	ListCards(context.Context, string, string, string) ([]ReportCardSummary, error)
	GetCard(context.Context, string, string, string) (*ReportCardSummary, error)
	GenerateCards(context.Context, string, string, GenerateReportCardsRequest) (*GenerateReportCardsResult, error)
	GradeSummary(context.Context, string, string, string) ([]ReportGradeSummary, error)
	CBTSummary(context.Context, string, string) ([]SchoolCBTSummary, error)
}
