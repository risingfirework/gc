package service

import (
	"testing"

	"tka/apps/backend/internal/domain"
)

func TestValidateTeacherImportSeparatesErrorsAndWarnings(t *testing.T) {
	result := ValidateTeacherImport([]domain.TeacherImportRecord{
		{Name: "Guru Valid", Email: "guru@example.com"},
		{Name: "", Email: "not-an-email"},
	})
	if result.Total != 2 || result.Valid != 1 || result.Rejected != 1 || result.Warnings != 1 {
		t.Fatalf("unexpected summary: %+v", result)
	}
}

func TestValidateStudentImportRejectsDuplicateNISN(t *testing.T) {
	result := ValidateStudentImport([]domain.StudentImportRecord{
		{Name: "Siswa 1", NISN: "0012345678", BirthDate: "2018-01-01"},
		{Name: "Siswa 2", NISN: "0012345678", BirthDate: "2018-01-01"},
	})
	if result.Rejected != 1 {
		t.Fatalf("Rejected = %d, want 1; result: %+v", result.Rejected, result)
	}
}
