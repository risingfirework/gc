package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrGradeAccessDenied = errors.New("akses input nilai ditolak")
	ErrInvalidGrade      = errors.New("data nilai tidak valid")
)

type ReportCardGrade struct {
	ID           string    `json:"id"`
	ReportCardID string    `json:"report_card_id"`
	SubjectID    string    `json:"subject_id"`
	SubjectName  string    `json:"subject_name"`
	TeacherID    string    `json:"teacher_id"`
	Score        *float64  `json:"score,omitempty"`
	Predicate    string    `json:"predicate"`
	Description  string    `json:"description"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UpsertReportCardGradeRequest struct {
	SubjectID   string   `json:"subject_id"`
	Score       *float64 `json:"score"`
	Predicate   string   `json:"predicate"`
	Description string   `json:"description"`
}

type ReportGradeService interface {
	Upsert(ctx context.Context, actorID, schoolID, reportCardID string, input UpsertReportCardGradeRequest) (*ReportCardGrade, error)
	List(ctx context.Context, actorID, schoolID, reportCardID string) ([]ReportCardGrade, error)
}

type ReportGradeRepository interface {
	Upsert(ctx context.Context, actorID, schoolID, reportCardID string, input UpsertReportCardGradeRequest) (*ReportCardGrade, error)
	List(ctx context.Context, actorID, schoolID, reportCardID string) ([]ReportCardGrade, error)
}
