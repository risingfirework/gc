package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"tka/apps/backend/internal/domain"
)

type EReportCardService struct {
	repository domain.ReportCardRepository
}

func (s *EReportCardService) GenerateCards(ctx context.Context, actorID, schoolID string, input domain.GenerateReportCardsRequest) (*domain.GenerateReportCardsResult, error) {
	input.PeriodID = strings.TrimSpace(input.PeriodID)
	input.ClassID = strings.TrimSpace(input.ClassID)
	if _, err := uuid.Parse(input.PeriodID); err != nil {
		return nil, domain.ErrInvalidReportCardGeneration
	}

	if _, err := uuid.Parse(input.ClassID); err != nil {
		return nil, domain.ErrInvalidReportCardGeneration
	}
	if strings.TrimSpace(actorID) == "" || strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrReportCardAccessDenied
	}
	return s.repository.GenerateCards(ctx, actorID, schoolID, input)
}

func (s *EReportCardService) GradeSummary(ctx context.Context, actorID, schoolID, periodID string) ([]domain.ReportGradeSummary, error) {
	if strings.TrimSpace(actorID) == "" || strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrReportCardAccessDenied
	}
	periodID = strings.TrimSpace(periodID)
	if periodID != "" {
		if _, err := uuid.Parse(periodID); err != nil {
			return nil, domain.ErrInvalidReportCardGeneration
		}
	}
	return s.repository.GradeSummary(ctx, actorID, schoolID, periodID)
}

func (s *EReportCardService) CBTSummary(ctx context.Context, actorID, schoolID string) ([]domain.SchoolCBTSummary, error) {
	if strings.TrimSpace(actorID) == "" || strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrReportCardAccessDenied
	}
	return s.repository.CBTSummary(ctx, actorID, schoolID)
}

func NewEReportCardService(repository domain.ReportCardRepository) *EReportCardService {
	return &EReportCardService{repository: repository}
}

func (s *EReportCardService) ListCards(ctx context.Context, actorID, schoolID, periodID string) ([]domain.ReportCardSummary, error) {
	if strings.TrimSpace(actorID) == "" || strings.TrimSpace(schoolID) == "" {
		return nil, domain.ErrReportCardAccessDenied
	}
	return s.repository.ListCards(ctx, actorID, schoolID, strings.TrimSpace(periodID))
}

func (s *EReportCardService) GetCard(ctx context.Context, actorID, schoolID, cardID string) (*domain.ReportCardSummary, error) {
	if strings.TrimSpace(actorID) == "" || strings.TrimSpace(schoolID) == "" || strings.TrimSpace(cardID) == "" {
		return nil, domain.ErrReportCardAccessDenied
	}
	return s.repository.GetCard(ctx, actorID, schoolID, cardID)
}
