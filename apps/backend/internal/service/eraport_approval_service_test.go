package service

import (
	"context"
	"testing"

	"tka/apps/backend/internal/domain"
)

type reportApprovalRepositoryStub struct {
	input domain.ApproveReportCardRequest
}

func (s *reportApprovalRepositoryStub) Approve(_ context.Context, _ string, _ string, _ string, input domain.ApproveReportCardRequest) (*domain.ReportCardApproval, error) {
	s.input = input
	return &domain.ReportCardApproval{Role: input.Role, Status: input.Status, Comment: input.Comment}, nil
}

func (s *reportApprovalRepositoryStub) List(context.Context, string, string, string) ([]domain.ReportCardApproval, error) {
	return nil, nil
}

func TestEReportApprovalServiceNormalizesApprovedInput(t *testing.T) {
	repository := &reportApprovalRepositoryStub{}
	service := NewEReportApprovalService(repository)

	_, err := service.Approve(context.Background(), "actor", "school", "card", domain.ApproveReportCardRequest{
		Role:   " PRINCIPAL ",
		Status: " APPROVED ",
	})
	if err != nil {
		t.Fatalf("Approve() error = %v", err)
	}
	if repository.input.Role != "principal" || repository.input.Status != "approved" {
		t.Fatalf("approval input was not normalized: %+v", repository.input)
	}
}

func TestEReportApprovalServiceRequiresRejectionComment(t *testing.T) {
	service := NewEReportApprovalService(&reportApprovalRepositoryStub{})

	_, err := service.Approve(context.Background(), "actor", "school", "card", domain.ApproveReportCardRequest{
		Role:   "teacher",
		Status: "rejected",
	})
	if err != domain.ErrInvalidApproval {
		t.Fatalf("Approve() error = %v, want %v", err, domain.ErrInvalidApproval)
	}
}

func TestEReportApprovalServiceRejectsInvalidRoleAndStatus(t *testing.T) {
	service := NewEReportApprovalService(&reportApprovalRepositoryStub{})

	for _, input := range []domain.ApproveReportCardRequest{
		{Role: "operator", Status: "approved"},
		{Role: "teacher", Status: "pending"},
	} {
		if _, err := service.Approve(context.Background(), "actor", "school", "card", input); err != domain.ErrInvalidApproval {
			t.Fatalf("Approve(%+v) error = %v, want %v", input, err, domain.ErrInvalidApproval)
		}
	}
}
