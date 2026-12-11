package service

import (
	"context"
	"strings"

	"tka/apps/backend/internal/domain"
)

type EReportCommonService struct {
	repository domain.ReportCommonRepository
}

func NewEReportCommonService(repository domain.ReportCommonRepository) *EReportCommonService {
	return &EReportCommonService{repository: repository}
}

func (s *EReportCommonService) UpsertAttendance(ctx context.Context, actorID, schoolID, cardID string, input domain.UpsertAttendanceRequest) (*domain.ReportAttendance, error) {
	if input.SickDays < 0 || input.PermissionDays < 0 || input.AbsentDays < 0 || strings.TrimSpace(cardID) == "" {
		return nil, domain.ErrInvalidAttendance
	}
	input.Note = strings.TrimSpace(input.Note)
	return s.repository.UpsertAttendance(ctx, actorID, schoolID, cardID, input)
}

func (s *EReportCommonService) UpsertExtracurricular(ctx context.Context, actorID, schoolID, cardID string, input domain.UpsertExtracurricularRequest) (*domain.ReportExtracurricular, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Predicate = strings.TrimSpace(input.Predicate)
	input.Description = strings.TrimSpace(input.Description)
	if input.Name == "" || strings.TrimSpace(cardID) == "" {
		return nil, domain.ErrInvalidExtracurricular
	}
	return s.repository.UpsertExtracurricular(ctx, actorID, schoolID, cardID, input)
}

func (s *EReportCommonService) UpsertNote(ctx context.Context, actorID, schoolID, cardID string, input domain.UpsertReportNoteRequest) (*domain.ReportNote, error) {
	input.NoteType = strings.ToLower(strings.TrimSpace(input.NoteType))
	input.Content = strings.TrimSpace(input.Content)
	if strings.TrimSpace(cardID) == "" || input.Content == "" ||
		(input.NoteType != "homeroom" && input.NoteType != "attitude" && input.NoteType != "promotion") {
		return nil, domain.ErrInvalidReportNote
	}
	return s.repository.UpsertNote(ctx, actorID, schoolID, cardID, input)
}

func (s *EReportCommonService) GetAttendance(ctx context.Context, actorID, schoolID, cardID string) (*domain.ReportAttendance, error) {
	if strings.TrimSpace(schoolID) == "" || strings.TrimSpace(cardID) == "" {
		return nil, domain.ErrInvalidAttendance
	}
	return s.repository.GetAttendance(ctx, actorID, schoolID, cardID)
}

func (s *EReportCommonService) ListExtracurriculars(ctx context.Context, actorID, schoolID, cardID string) ([]domain.ReportExtracurricular, error) {
	if strings.TrimSpace(schoolID) == "" || strings.TrimSpace(cardID) == "" {
		return nil, domain.ErrInvalidExtracurricular
	}
	return s.repository.ListExtracurriculars(ctx, actorID, schoolID, cardID)
}

func (s *EReportCommonService) ListNotes(ctx context.Context, actorID, schoolID, cardID string) ([]domain.ReportNote, error) {
	if strings.TrimSpace(schoolID) == "" || strings.TrimSpace(cardID) == "" {
		return nil, domain.ErrInvalidReportNote
	}
	return s.repository.ListNotes(ctx, actorID, schoolID, cardID)
}
