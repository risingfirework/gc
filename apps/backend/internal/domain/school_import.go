package domain

import (
	"context"
	"errors"
)

var (
	ErrImportFormat           = errors.New("format file impor tidak dikenali")
	ErrImportIdentityConflict = errors.New("identitas impor bertentangan dengan akun yang sudah terdaftar")
)

type TeacherImportRecord struct {
	Row   int    `json:"row"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	NIP   string `json:"nip"`
	NUPTK string `json:"nuptk"`
}

type StudentImportRecord struct {
	Row       int    `json:"row"`
	Name      string `json:"name"`
	NISN      string `json:"nisn"`
	NIPD      string `json:"nipd"`
	NIK       string `json:"nik"`
	BirthDate string `json:"birth_date"`
	Gender    string `json:"gender"`
}

type ImportIssue struct {
	Row     int    `json:"row"`
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Level   string `json:"level"`
}

type ImportValidationResult struct {
	Total    int           `json:"total"`
	Valid    int           `json:"valid"`
	Warnings int           `json:"warnings"`
	Rejected int           `json:"rejected"`
	Issues   []ImportIssue `json:"issues"`
}

type ImportCommitResult struct {
	Imported int `json:"imported"`
	Skipped  int `json:"skipped"`
}

type SchoolImportRepository interface {
	ImportTeachers(context.Context, string, string, string, []TeacherImportRecord) (ImportCommitResult, error)
	ImportStudents(context.Context, string, string, string, []StudentImportRecord) (ImportCommitResult, error)
}

type SchoolImportService interface {
	CommitTeachers(context.Context, string, string, string, []TeacherImportRecord, ImportValidationResult) (ImportCommitResult, error)
	CommitStudents(context.Context, string, string, string, []StudentImportRecord, ImportValidationResult) (ImportCommitResult, error)
}
