package service

import (
	"net/mail"
	"regexp"
	"strings"
	"time"

	"tka/apps/backend/internal/domain"
)

var digitsOnly = regexp.MustCompile(`^[0-9]+$`)

func ValidateTeacherImport(records []domain.TeacherImportRecord) domain.ImportValidationResult {
	result := domain.ImportValidationResult{Total: len(records), Issues: make([]domain.ImportIssue, 0)}
	seenEmail := map[string]int{}
	for index, record := range records {
		row := record.Row
		if row <= 0 {
			row = index + 1
		}
		rowIssues := 0
		if strings.TrimSpace(record.Name) == "" {
			result.Issues = append(result.Issues, issue(row, "name", "required", "Nama guru wajib diisi", "error"))
			rowIssues++
		}
		email := strings.ToLower(strings.TrimSpace(record.Email))
		if email == "" {
			result.Issues = append(result.Issues, issue(row, "email", "missing", "Email belum diisi", "warning"))
		} else if _, err := mail.ParseAddress(email); err != nil {
			result.Issues = append(result.Issues, issue(row, "email", "invalid_format", "Format email tidak valid", "error"))
			rowIssues++
		} else if previous, exists := seenEmail[email]; exists {
			result.Issues = append(result.Issues, issue(row, "email", "duplicate", "Email sama dengan baris "+itoa(previous), "error"))
			rowIssues++
		} else {
			seenEmail[email] = row
		}
		if value := strings.TrimSpace(record.NIP); value != "" && (!digitsOnly.MatchString(value) || len(value) < 8) {
			result.Issues = append(result.Issues, issue(row, "nip", "invalid_format", "NIP harus berupa angka minimal 8 digit", "error"))
			rowIssues++
		} else if strings.TrimSpace(record.NIP) == "" {
			result.Issues = append(result.Issues, issue(row, "nip", "missing", "NIP belum diisi", "warning"))
		}
		if strings.TrimSpace(record.NUPTK) == "" {
			result.Issues = append(result.Issues, issue(row, "nuptk", "missing", "NUPTK belum diisi", "warning"))
		}
		if rowIssues > 0 {
			result.Rejected++
		} else if hasRowWarning(result.Issues, row) {
			result.Valid++
			result.Warnings++
		} else {
			result.Valid++
		}
	}
	return result
}

func ValidateStudentImport(records []domain.StudentImportRecord) domain.ImportValidationResult {
	result := domain.ImportValidationResult{Total: len(records), Issues: make([]domain.ImportIssue, 0)}
	seenNISN := map[string]int{}
	for index, record := range records {
		row := record.Row
		if row <= 0 {
			row = index + 1
		}
		rowIssues := 0
		if strings.TrimSpace(record.Name) == "" {
			result.Issues = append(result.Issues, issue(row, "name", "required", "Nama siswa wajib diisi", "error"))
			rowIssues++
		}
		nisn := strings.TrimSpace(record.NISN)
		if nisn == "" {
			result.Issues = append(result.Issues, issue(row, "nisn", "required", "NISN wajib diisi", "error"))
			rowIssues++
		} else if !digitsOnly.MatchString(nisn) || len(nisn) != 10 {
			result.Issues = append(result.Issues, issue(row, "nisn", "invalid_format", "NISN harus berupa 10 digit angka", "error"))
			rowIssues++
		} else if previous, exists := seenNISN[nisn]; exists {
			result.Issues = append(result.Issues, issue(row, "nisn", "duplicate", "NISN sama dengan baris "+itoa(previous), "error"))
			rowIssues++
		} else {
			seenNISN[nisn] = row
		}
		if value := strings.TrimSpace(record.NIK); value != "" && (!digitsOnly.MatchString(value) || len(value) != 16) {
			result.Issues = append(result.Issues, issue(row, "nik", "invalid_format", "NIK harus 16 digit angka", "error"))
			rowIssues++
		}
		if value := strings.TrimSpace(record.BirthDate); value != "" {
			if parsed, err := time.Parse("2006-01-02", value); err != nil || parsed.After(time.Now()) {
				result.Issues = append(result.Issues, issue(row, "birth_date", "invalid_format", "Tanggal lahir harus YYYY-MM-DD dan tidak boleh di masa depan", "error"))
				rowIssues++
			}
		} else {
			result.Issues = append(result.Issues, issue(row, "birth_date", "missing", "Tanggal lahir belum diisi", "warning"))
		}
		if gender := strings.ToUpper(strings.TrimSpace(record.Gender)); gender != "" && gender != "L" && gender != "P" {
			result.Issues = append(result.Issues, issue(row, "gender", "invalid_value", "Jenis kelamin harus L atau P", "error"))
			rowIssues++
		}
		if rowIssues > 0 {
			result.Rejected++
		} else if hasRowWarning(result.Issues, row) {
			result.Valid++
			result.Warnings++
		} else {
			result.Valid++
		}
	}
	return result
}

func issue(row int, field, code, message, level string) domain.ImportIssue {
	return domain.ImportIssue{Row: row, Field: field, Code: code, Message: message, Level: level}
}

func hasRowWarning(issues []domain.ImportIssue, row int) bool {
	for _, item := range issues {
		if item.Row == row && item.Level == "warning" {
			return true
		}
	}
	return false
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	digits := make([]byte, 0, 10)
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}
