package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"tka/apps/backend/internal/domain"
)

// TeachingJournalService memvalidasi isian jurnal sebelum ke repository.
type TeachingJournalService struct {
	repository domain.TeachingJournalRepository
}

func NewTeachingJournalService(repository domain.TeachingJournalRepository) *TeachingJournalService {
	return &TeachingJournalService{repository: repository}
}

func (s *TeachingJournalService) validate(actorID string, input *domain.TeachingJournalInput) error {
	if !validUUID(actorID) || !validUUID(input.ClassID) || !validUUID(input.SubjectID) {
		return domain.ErrJournalInvalid
	}
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(input.LessonDate))
	if err != nil || parsed.After(time.Now().UTC().AddDate(0, 0, 1)) {
		return domain.ErrJournalInvalid
	}
	input.LessonDate = parsed.Format("2006-01-02")
	if input.PeriodStart == 0 {
		input.PeriodStart = 1
	}
	if input.PeriodCount == 0 {
		input.PeriodCount = 1
	}
	input.Material = strings.TrimSpace(input.Material)
	input.Activity = strings.TrimSpace(input.Activity)
	input.Note = strings.TrimSpace(input.Note)
	if input.PeriodStart < 1 || input.PeriodStart > 20 || input.PeriodCount < 1 || input.PeriodCount > 12 ||
		utf8.RuneCountInString(input.Material) > 2000 || utf8.RuneCountInString(input.Activity) > 4000 ||
		utf8.RuneCountInString(input.Note) > 2000 {
		return domain.ErrJournalInvalid
	}
	return nil
}

func (s *TeachingJournalService) ListForTeacher(ctx context.Context, actorID, classID, subjectID, start, end string) ([]domain.TeachingJournal, error) {
	return s.repository.ListForTeacher(ctx, actorID, classID, subjectID, start, end)
}

func (s *TeachingJournalService) ListForSchool(ctx context.Context, actorID, schoolID, classID, start, end string) ([]domain.TeachingJournal, error) {
	if !validUUID(actorID) || !validUUID(schoolID) {
		return nil, domain.ErrJournalInvalid
	}
	return s.repository.ListForSchool(ctx, actorID, schoolID, classID, start, end)
}

func (s *TeachingJournalService) Create(ctx context.Context, actorID, schoolID string, input domain.TeachingJournalInput) (*domain.TeachingJournal, error) {
	if err := s.validate(actorID, &input); err != nil {
		return nil, err
	}
	return s.repository.Create(ctx, actorID, schoolID, input)
}

func (s *TeachingJournalService) Update(ctx context.Context, actorID, schoolID, id string, input domain.TeachingJournalInput) (*domain.TeachingJournal, error) {
	if !validUUID(id) {
		return nil, domain.ErrJournalInvalid
	}
	if err := s.validate(actorID, &input); err != nil {
		return nil, err
	}
	return s.repository.Update(ctx, actorID, schoolID, id, input)
}

func (s *TeachingJournalService) Delete(ctx context.Context, actorID, schoolID, id string) error {
	if !validUUID(id) {
		return domain.ErrJournalInvalid
	}
	return s.repository.Delete(ctx, actorID, schoolID, id)
}

func (s *TeachingJournalService) TeacherAssignments(ctx context.Context, actorID string) ([]domain.ClassAssignmentOption, error) {
	return s.repository.TeacherAssignments(ctx, actorID)
}

var _ domain.TeachingJournalService = (*TeachingJournalService)(nil)
