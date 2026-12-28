package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"tka/apps/backend/internal/domain"
)

// LessonScheduleService memvalidasi slot jadwal sebelum ke repository.
type LessonScheduleService struct {
	repository domain.LessonScheduleService
}

func NewLessonScheduleService(repository domain.LessonScheduleService) *LessonScheduleService {
	return &LessonScheduleService{repository: repository}
}

func (s *LessonScheduleService) ListForClass(ctx context.Context, actorID, schoolID, classID string) ([]domain.LessonSchedule, error) {
	return s.repository.ListForClass(ctx, actorID, schoolID, classID)
}

func (s *LessonScheduleService) ListForSchool(ctx context.Context, actorID, schoolID string) ([]domain.LessonSchedule, error) {
	return s.repository.ListForSchool(ctx, actorID, schoolID)
}

func (s *LessonScheduleService) TeacherSchedule(ctx context.Context, actorID string) ([]domain.LessonSchedule, error) {
	return s.repository.TeacherSchedule(ctx, actorID)
}

func (s *LessonScheduleService) ReplaceForClass(ctx context.Context, actorID, schoolID string, input domain.ReplaceLessonScheduleRequest) ([]domain.LessonSchedule, error) {
	if !validUUID(actorID) || !validUUID(schoolID) || !validUUID(input.ClassID) || len(input.Slots) > 60 {
		return nil, domain.ErrScheduleInvalid
	}
	for i := range input.Slots {
		slot := &input.Slots[i]
		slot.Room = strings.TrimSpace(slot.Room)
		slot.Note = strings.TrimSpace(slot.Note)
		if !validUUID(slot.SubjectID) || !validUUID(slot.TeacherID) ||
			slot.DayOfWeek < 1 || slot.DayOfWeek > 7 ||
			slot.PeriodStart < 1 || slot.PeriodStart > 20 ||
			slot.PeriodCount < 1 || slot.PeriodCount > 12 ||
			slot.PeriodStart+slot.PeriodCount-1 > 20 ||
			utf8.RuneCountInString(slot.Room) > 60 || utf8.RuneCountInString(slot.Note) > 500 {
			return nil, domain.ErrScheduleInvalid
		}
	}
	return s.repository.ReplaceForClass(ctx, actorID, schoolID, input)
}

var _ domain.LessonScheduleService = (*LessonScheduleService)(nil)
