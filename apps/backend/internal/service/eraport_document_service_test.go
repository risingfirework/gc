package service

import (
	"context"
	"testing"

	"tka/apps/backend/internal/domain"
)

type documentRepositoryStub struct {
	active       *domain.IssuedDocument
	payload      domain.ReportDocumentPayload
	issuedInput  domain.IssueReportDocumentRequest
	findCalls    int
	payloadCalls int
	issueCalls   int
}

func (s *documentRepositoryStub) BuildReportPayload(context.Context, string, string) (domain.ReportDocumentPayload, error) {
	s.payloadCalls++
	return s.payload, nil
}

func (s *documentRepositoryStub) FindActiveByCard(context.Context, string, string, string) (*domain.IssuedDocument, error) {
	s.findCalls++
	return s.active, nil
}

func (s *documentRepositoryStub) IssueReportCard(_ context.Context, _ string, _ string, _ string, input domain.IssueReportDocumentRequest) (*domain.IssuedDocument, error) {
	s.issueCalls++
	s.issuedInput = input
	return &domain.IssuedDocument{
		DocumentNumber: input.DocumentNumber,
		BarcodeToken:   input.BarcodeToken,
		ContentHash:    input.ContentHash,
		Payload:        input.Payload,
	}, nil
}

func (s *documentRepositoryStub) FindByToken(context.Context, string) (*domain.IssuedDocument, error) {
	return nil, domain.ErrDocumentNotFound
}

func TestEReportDocumentServiceIssueGeneratesInternalIntegrityFields(t *testing.T) {
	repository := &documentRepositoryStub{
		payload: domain.ReportDocumentPayload{
			StudentName: "Siswa Contoh",
			NISN:        "1234567890",
		},
	}
	service := NewEReportDocumentService(repository)

	result, err := service.IssueReportCard(context.Background(), "actor", "school", "card", domain.IssueReportDocumentRequest{
		DocumentNumber: "  DOC-001 ",
		Title:          "  Raport ",
		SchoolLevel:    " smk ",
		Payload:        domain.ReportDocumentPayload{StudentName: "payload dari klien"},
	})
	if err != nil {
		t.Fatalf("IssueReportCard() error = %v", err)
	}
	if result.Payload.StudentName != "Siswa Contoh" {
		t.Fatalf("payload was not rebuilt from the repository: %+v", result.Payload)
	}
	if repository.issuedInput.BarcodeToken == "" || repository.issuedInput.ContentHash == "" {
		t.Fatalf("integrity fields were not generated: %+v", repository.issuedInput)
	}
	if repository.issuedInput.DocumentNumber != "DOC-001" {
		t.Fatalf("document number was not normalized: %q", repository.issuedInput.DocumentNumber)
	}
	if repository.issuedInput.BarcodeToken == repository.issuedInput.ContentHash ||
		len(repository.issuedInput.BarcodeToken) != 48 ||
		len(repository.issuedInput.ContentHash) != 64 {
		t.Fatalf("unexpected integrity field format: token=%q hash=%q", repository.issuedInput.BarcodeToken, repository.issuedInput.ContentHash)
	}
	if repository.payloadCalls != 1 || repository.issueCalls != 1 {
		t.Fatalf("unexpected repository calls: payload=%d issue=%d", repository.payloadCalls, repository.issueCalls)
	}
}

func TestEReportDocumentServiceIssueReturnsExistingActiveDocument(t *testing.T) {
	existing := &domain.IssuedDocument{ID: "existing", DocumentNumber: "DOC-001"}
	repository := &documentRepositoryStub{active: existing}
	service := NewEReportDocumentService(repository)

	result, err := service.IssueReportCard(context.Background(), "actor", "school", "card", domain.IssueReportDocumentRequest{
		DocumentNumber: "DOC-NEW",
		Title:          "Raport",
		SchoolLevel:    "SMA",
	})
	if err != nil {
		t.Fatalf("IssueReportCard() error = %v", err)
	}
	if result != existing {
		t.Fatalf("IssueReportCard() returned %+v, want existing document", result)
	}
	if repository.findCalls != 1 || repository.payloadCalls != 0 || repository.issueCalls != 0 {
		t.Fatalf("existing document path performed unexpected calls: find=%d payload=%d issue=%d",
			repository.findCalls, repository.payloadCalls, repository.issueCalls)
	}
}
