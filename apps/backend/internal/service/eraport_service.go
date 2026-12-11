package service

import (
	"context"
	"strings"
	"time"

	"tka/apps/backend/internal/domain"
)

type EReportService struct {
	repository domain.ReportRepository
}

func NewEReportService(repository domain.ReportRepository) *EReportService {
	return &EReportService{repository: repository}
}

func (s *EReportService) CreatePeriod(ctx context.Context, actorID, schoolID string, input domain.CreateReportPeriodRequest) (*domain.ReportPeriod, error) {
	input.AcademicYearID = strings.TrimSpace(input.AcademicYearID)
	input.Name = strings.TrimSpace(input.Name)
	input.Semester = strings.ToLower(strings.TrimSpace(input.Semester))
	input.StartsOn = strings.TrimSpace(input.StartsOn)
	input.EndsOn = strings.TrimSpace(input.EndsOn)
	if input.AcademicYearID == "" || input.Name == "" || (input.Semester != "ganjil" && input.Semester != "genap") {
		return nil, domain.ErrInvalidReportPeriod
	}
	if input.StartsOn != "" && input.EndsOn != "" {
		start, startErr := time.Parse("2006-01-02", input.StartsOn)
		end, endErr := time.Parse("2006-01-02", input.EndsOn)
		if startErr != nil || endErr != nil || end.Before(start) {
			return nil, domain.ErrInvalidReportPeriod
		}
	}
	return s.repository.CreatePeriod(ctx, actorID, schoolID, input)
}

func (s *EReportService) ListPeriods(ctx context.Context, actorID, schoolID string) ([]domain.ReportPeriod, error) {
	if strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrInvalidReportPeriod
	}
	return s.repository.ListPeriods(ctx, actorID, schoolID)
}
