package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrApprovalAccessDenied = errors.New("akses approval raport ditolak")
	ErrInvalidApproval      = errors.New("data approval raport tidak valid")
)

type ReportCardApproval struct {
	ID           string     `json:"id"`
	ReportCardID string     `json:"report_card_id"`
	ApproverID   string     `json:"approver_id"`
	Role         string     `json:"role"`
	Status       string     `json:"status"`
	Comment      string     `json:"comment"`
	ApprovedAt   *time.Time `json:"approved_at,omitempty"`
}

type ApproveReportCardRequest struct {
	Role    string `json:"role"`
	Status  string `json:"status"`
	Comment string `json:"comment"`
}

type ReportApprovalService interface {
	Approve(ctx context.Context, actorID, schoolID, reportCardID string, input ApproveReportCardRequest) (*ReportCardApproval, error)
	List(ctx context.Context, actorID, schoolID, reportCardID string) ([]ReportCardApproval, error)
}

type ReportApprovalRepository interface {
	Approve(ctx context.Context, actorID, schoolID, reportCardID string, input ApproveReportCardRequest) (*ReportCardApproval, error)
	List(ctx context.Context, actorID, schoolID, reportCardID string) ([]ReportCardApproval, error)
}
