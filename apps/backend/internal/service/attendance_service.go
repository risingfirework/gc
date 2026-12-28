package service

import (
	"context"
	"strings"
	"time"

	"tka/apps/backend/internal/domain"
)

// AttendanceService memvalidasi tanggal/status lalu mendelegasikan ke repository.
type AttendanceService struct {
	repository domain.AttendanceService
}

func NewAttendanceService(repository domain.AttendanceService) *AttendanceService {
	return &AttendanceService{repository: repository}
}

const attendanceDateLayout = "2006-01-02"

func normalizeAttendanceDate(value string) (string, error) {
	value = strings.TrimSpace(value)
	parsed, err := time.Parse(attendanceDateLayout, value)
	if err != nil {
		return "", domain.ErrAttendanceInvalid
	}
	if parsed.After(time.Now().UTC().AddDate(0, 0, 1)) {
		return "", domain.ErrAttendanceInvalid
	}
	return parsed.Format(attendanceDateLayout), nil
}

func (s *AttendanceService) Sheet(ctx context.Context, actorID, schoolID, classID, date string) (*domain.AttendanceSheet, bool, error) {
	normalized, err := normalizeAttendanceDate(date)
	if err != nil {
		return nil, false, err
	}
	return s.repository.Sheet(ctx, actorID, schoolID, classID, normalized)
}

func (s *AttendanceService) Upsert(ctx context.Context, actorID, schoolID string, input domain.AttendanceUpsertRequest) (int, error) {
	normalized, err := normalizeAttendanceDate(input.Date)
	if err != nil {
		return 0, err
	}
	input.Date = normalized
	if len(input.Entries) == 0 || len(input.Entries) > 500 {
		return 0, domain.ErrAttendanceInvalid
	}
	for i := range input.Entries {
		entry := &input.Entries[i]
		entry.Status = strings.ToLower(strings.TrimSpace(entry.Status))
		entry.Note = strings.TrimSpace(entry.Note)
		if len([]rune(entry.Note)) > 500 {
			return 0, domain.ErrAttendanceInvalid
		}
		if !domain.ValidAttendanceStatus(entry.Status) {
			return 0, domain.ErrAttendanceInvalid
		}
		if !validUUID(entry.StudentUserID) {
			return 0, domain.ErrAttendanceInvalid
		}
	}
	return s.repository.Upsert(ctx, actorID, schoolID, input)
}

func (s *AttendanceService) Summary(ctx context.Context, actorID, schoolID, classID, start, end string) ([]domain.AttendanceSummaryRow, error) {
	startDate, err := time.Parse(attendanceDateLayout, strings.TrimSpace(start))
	if err != nil {
		return nil, domain.ErrAttendanceInvalid
	}
	endDate, err := time.Parse(attendanceDateLayout, strings.TrimSpace(end))
	if err != nil {
		return nil, domain.ErrAttendanceInvalid
	}
	if endDate.Before(startDate) {
		return nil, domain.ErrAttendanceInvalid
	}
	if endDate.Sub(startDate) > 366*24*time.Hour {
		return nil, domain.ErrAttendanceInvalid
	}
	return s.repository.Summary(ctx, actorID, schoolID, classID,
		startDate.Format(attendanceDateLayout), endDate.Format(attendanceDateLayout))
}

func (s *AttendanceService) TeacherSheet(ctx context.Context, actorID, schoolID, date string) (*domain.TeacherAttendanceSheet, bool, error) {
	normalized, err := normalizeAttendanceDate(date)
	if err != nil {
		return nil, false, err
	}
	return s.repository.TeacherSheet(ctx, actorID, schoolID, normalized)
}

func (s *AttendanceService) TeacherUpsert(ctx context.Context, actorID, schoolID string, input domain.TeacherAttendanceUpsertRequest) (int, error) {
	normalized, err := normalizeAttendanceDate(input.Date)
	if err != nil {
		return 0, err
	}
	input.Date = normalized
	if len(input.Entries) == 0 || len(input.Entries) > 500 {
		return 0, domain.ErrAttendanceInvalid
	}
	for i := range input.Entries {
		entry := &input.Entries[i]
		entry.Status = strings.ToLower(strings.TrimSpace(entry.Status))
		entry.Note = strings.TrimSpace(entry.Note)
		if !domain.ValidAttendanceStatus(entry.Status) || !validUUID(entry.TeacherUserID) || len([]rune(entry.Note)) > 500 {
			return 0, domain.ErrAttendanceInvalid
		}
	}
	return s.repository.TeacherUpsert(ctx, actorID, schoolID, input)
}

func (s *AttendanceService) TeacherSummary(ctx context.Context, actorID, schoolID, start, end string) ([]domain.TeacherAttendanceSummaryRow, error) {
	startDate, err := time.Parse(attendanceDateLayout, strings.TrimSpace(start))
	if err != nil {
		return nil, domain.ErrAttendanceInvalid
	}
	endDate, err := time.Parse(attendanceDateLayout, strings.TrimSpace(end))
	if err != nil {
		return nil, domain.ErrAttendanceInvalid
	}
	if endDate.Before(startDate) || endDate.Sub(startDate) > 366*24*time.Hour {
		return nil, domain.ErrAttendanceInvalid
	}
	return s.repository.TeacherSummary(ctx, actorID, schoolID,
		startDate.Format(attendanceDateLayout), endDate.Format(attendanceDateLayout))
}

var _ domain.AttendanceService = (*AttendanceService)(nil)
