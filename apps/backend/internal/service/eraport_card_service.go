package service

import (
	"context"
	"strings"

	"tka/apps/backend/internal/domain"
)

type EReportCardService struct {
	repository domain.ReportCardRepository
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
