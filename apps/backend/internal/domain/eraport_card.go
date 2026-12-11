package domain

import (
	"context"
	"errors"
	"time"
)

var ErrReportCardAccessDenied = errors.New("akses kartu raport ditolak")

type ReportCardSummary struct {
	ID             string    `json:"id"`
	ReportPeriodID string    `json:"report_period_id"`
	PeriodName     string    `json:"period_name"`
	Semester       string    `json:"semester"`
	StudentID      string    `json:"student_id"`
	StudentName    string    `json:"student_name"`
	NISN           string    `json:"nisn,omitempty"`
	ClassID        string    `json:"class_id"`
	ClassName      string    `json:"class_name"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ReportCardService interface {
	ListCards(context.Context, string, string, string) ([]ReportCardSummary, error)
	GetCard(context.Context, string, string, string) (*ReportCardSummary, error)
}

type ReportCardRepository interface {
	ListCards(context.Context, string, string, string) ([]ReportCardSummary, error)
	GetCard(context.Context, string, string, string) (*ReportCardSummary, error)
}
