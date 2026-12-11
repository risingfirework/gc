package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrDocumentAccessDenied = errors.New("dokumen belum memenuhi syarat penerbitan")
	ErrDocumentNotFound     = errors.New("dokumen tidak ditemukan")
)

type IssuedDocument struct {
	ID             string                `json:"id"`
	SchoolID       string                `json:"school_id"`
	ReportCardID   string                `json:"report_card_id,omitempty"`
	DocumentType   string                `json:"document_type"`
	DocumentNumber string                `json:"document_number"`
	Title          string                `json:"title"`
	BarcodeToken   string                `json:"barcode_token"`
	ContentHash    string                `json:"content_hash"`
	SchoolLevel    string                `json:"school_level"`
	IssuedAt       time.Time             `json:"issued_at"`
	RevokedAt      *time.Time            `json:"revoked_at,omitempty"`
	Payload        ReportDocumentPayload `json:"payload"`
}

type ReportDocumentGrade struct {
	Subject   string  `json:"subject"`
	Score     float64 `json:"score"`
	Predicate string  `json:"predicate"`
}

type ReportDocumentPayload struct {
	StudentName string                `json:"student_name"`
	NISN        string                `json:"nisn"`
	ClassName   string                `json:"class_name"`
	Grades      []ReportDocumentGrade `json:"grades"`
	Attendance  string                `json:"attendance"`
	Notes       string                `json:"notes"`
}

type IssueReportDocumentRequest struct {
	DocumentNumber string                `json:"document_number"`
	Title          string                `json:"title"`
	SchoolLevel    string                `json:"school_level"`
	Payload        ReportDocumentPayload `json:"payload"`
	BarcodeToken   string                `json:"-"`
	ContentHash    string                `json:"-"`
}

type DocumentService interface {
	IssueReportCard(context.Context, string, string, string, IssueReportDocumentRequest) (*IssuedDocument, error)
	Verify(context.Context, string) (*IssuedDocument, error)
	PDF(context.Context, string) ([]byte, string, error)
}

type DocumentRepository interface {
	BuildReportPayload(context.Context, string, string) (ReportDocumentPayload, error)
	FindActiveByCard(context.Context, string, string, string) (*IssuedDocument, error)
	IssueReportCard(context.Context, string, string, string, IssueReportDocumentRequest) (*IssuedDocument, error)
	FindByToken(context.Context, string) (*IssuedDocument, error)
}
