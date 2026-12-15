package service

import (
	"context"
	"errors"

	"tka/apps/backend/internal/domain"
)

var ErrImportRejected = errors.New("impor dibatalkan karena masih ada baris dengan error")

type SchoolImportService struct {
	repository domain.SchoolImportRepository
}

func NewSchoolImportService(repository domain.SchoolImportRepository) *SchoolImportService {
	return &SchoolImportService{repository: repository}
}

func (s *SchoolImportService) CommitTeachers(ctx context.Context, actorID, schoolID, schoolLevel string, records []domain.TeacherImportRecord, validation domain.ImportValidationResult) (domain.ImportCommitResult, error) {
	if !validSchoolLevel(schoolLevel) || validation.Total != len(records) || validation.Rejected > 0 {
		return domain.ImportCommitResult{}, ErrImportRejected
	}
	return s.repository.ImportTeachers(ctx, actorID, schoolID, schoolLevel, records)
}

func (s *SchoolImportService) CommitStudents(ctx context.Context, actorID, schoolID, schoolLevel string, records []domain.StudentImportRecord, validation domain.ImportValidationResult) (domain.ImportCommitResult, error) {
	if !validSchoolLevel(schoolLevel) || validation.Total != len(records) || validation.Rejected > 0 {
		return domain.ImportCommitResult{}, ErrImportRejected
	}
	return s.repository.ImportStudents(ctx, actorID, schoolID, schoolLevel, records)
}

func validSchoolLevel(level string) bool {
	return level == "SD" || level == "SMP" || level == "SMA" || level == "SMK"
}
