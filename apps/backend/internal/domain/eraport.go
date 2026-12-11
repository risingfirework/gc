package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrReportPeriodAccessDenied = errors.New("akses periode raport ditolak")
	ErrReportPeriodExists       = errors.New("periode raport sudah ada")
	ErrInvalidReportPeriod      = errors.New("data periode raport tidak valid")
)

type ReportPeriod struct {
	ID             string    `json:"id"`
	SchoolID       string    `json:"school_id"`
	AcademicYearID string    `json:"academic_year_id"`
	Name           string    `json:"name"`
	Semester       string    `json:"semester"`
	Status         string    `json:"status"`
	StartsOn       string    `json:"starts_on,omitempty"`
	EndsOn         string    `json:"ends_on,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateReportPeriodRequest struct {
	AcademicYearID string `json:"academic_year_id"`
	Name           string `json:"name"`
	Semester       string `json:"semester"`
	StartsOn       string `json:"starts_on"`
	EndsOn         string `json:"ends_on"`
}

type ReportService interface {
	CreatePeriod(ctx context.Context, actorID, schoolID string, input CreateReportPeriodRequest) (*ReportPeriod, error)
	ListPeriods(ctx context.Context, actorID, schoolID string) ([]ReportPeriod, error)
}

type ReportRepository interface {
	CreatePeriod(ctx context.Context, actorID, schoolID string, input CreateReportPeriodRequest) (*ReportPeriod, error)
	ListPeriods(ctx context.Context, actorID, schoolID string) ([]ReportPeriod, error)
}
