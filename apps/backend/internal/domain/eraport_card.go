package domain

import (
	"context"
	"errors"
	"time"
)

var ErrReportCardAccessDenied = errors.New("akses kartu raport ditolak")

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
}

type ReportCardRepository interface {
	ListCards(context.Context, string, string, string) ([]ReportCardSummary, error)
	GetCard(context.Context, string, string, string) (*ReportCardSummary, error)
}
