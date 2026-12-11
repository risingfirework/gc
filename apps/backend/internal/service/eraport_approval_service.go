package service

import (
	"context"
	"strings"

	"tka/apps/backend/internal/domain"
)

type EReportApprovalService struct {
	repository domain.ReportApprovalRepository
}

func NewEReportApprovalService(repository domain.ReportApprovalRepository) *EReportApprovalService {
	return &EReportApprovalService{repository: repository}
}

func (s *EReportApprovalService) Approve(ctx context.Context, actorID, schoolID, reportCardID string, input domain.ApproveReportCardRequest) (*domain.ReportCardApproval, error) {
	input.Role = strings.ToLower(strings.TrimSpace(input.Role))
	input.Status = strings.ToLower(strings.TrimSpace(input.Status))
	input.Comment = strings.TrimSpace(input.Comment)
	if (input.Role != "teacher" && input.Role != "principal") || (input.Status != "approved" && input.Status != "rejected") {
		return nil, domain.ErrInvalidApproval
	}
	if input.Status == "rejected" && input.Comment == "" {
		return nil, domain.ErrInvalidApproval
	}
	return s.repository.Approve(ctx, actorID, schoolID, reportCardID, input)
}

func (s *EReportApprovalService) List(ctx context.Context, actorID, schoolID, reportCardID string) ([]domain.ReportCardApproval, error) {
	if strings.TrimSpace(schoolID) == "" || strings.TrimSpace(reportCardID) == "" {
		return nil, domain.ErrInvalidApproval
	}
	return s.repository.List(ctx, actorID, schoolID, reportCardID)
}
