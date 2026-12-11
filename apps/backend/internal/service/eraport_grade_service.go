package service

import (
	"context"
	"strings"

	"tka/apps/backend/internal/domain"
)

type EReportGradeService struct {
	repository domain.ReportGradeRepository
}

func NewEReportGradeService(repository domain.ReportGradeRepository) *EReportGradeService {
	return &EReportGradeService{repository: repository}
}

func (s *EReportGradeService) Upsert(ctx context.Context, actorID, schoolID, reportCardID string, input domain.UpsertReportCardGradeRequest) (*domain.ReportCardGrade, error) {
	input.SubjectID = strings.TrimSpace(input.SubjectID)
	input.Predicate = strings.TrimSpace(input.Predicate)
	input.Description = strings.TrimSpace(input.Description)
	if input.SubjectID == "" || input.Score == nil || *input.Score < 0 || *input.Score > 100 {
		return nil, domain.ErrInvalidGrade
	}
	return s.repository.Upsert(ctx, actorID, schoolID, reportCardID, input)
}

func (s *EReportGradeService) List(ctx context.Context, actorID, schoolID, reportCardID string) ([]domain.ReportCardGrade, error) {
	if strings.TrimSpace(schoolID) == "" || strings.TrimSpace(reportCardID) == "" {
		return nil, domain.ErrInvalidGrade
	}
	return s.repository.List(ctx, actorID, schoolID, reportCardID)
}
