package service

import (
	"io"
	"strings"

	"github.com/xuri/excelize/v2"

	"tka/apps/backend/internal/domain"
)

func ParseTeacherWorkbook(reader io.Reader) ([]domain.TeacherImportRecord, error) {
	rows, err := readWorkbook(reader)
	if err != nil {
		return nil, err
	}
	_, indexes, err := importColumns(rows[0], map[string][]string{
		"name":  {"nama", "namaguru", "namalengkap"},
		"email": {"email", "surel"},
		"phone": {"nohp", "nomorhp", "telepon", "telp"},
		"nip":   {"nip"},
		"nuptk": {"nuptk"},
	})
	if err != nil {
		return nil, err
	}
	result := make([]domain.TeacherImportRecord, 0, len(rows)-1)
	for rowIndex, row := range rows[1:] {
		result = append(result, domain.TeacherImportRecord{
			Row:   rowIndex + 2,
			Name:  cell(row, indexes["name"]),
			Email: cell(row, indexes["email"]),
			Phone: cell(row, indexes["phone"]),
			NIP:   cell(row, indexes["nip"]),
			NUPTK: cell(row, indexes["nuptk"]),
		})
	}
	return result, nil
}

func ParseStudentWorkbook(reader io.Reader) ([]domain.StudentImportRecord, error) {
	rows, err := readWorkbook(reader)
	if err != nil {
		return nil, err
	}
	_, indexes, err := importColumns(rows[0], map[string][]string{
		"name":       {"nama", "namasiswa", "namapesertadidik", "namalengkap"},
		"nisn":       {"nisn"},
		"nipd":       {"nipd", "nis"},
		"nik":        {"nik"},
		"birth_date": {"tanggallahir", "tgllahir", "birthdate"},
		"gender":     {"jeniskelamin", "jk", "gender"},
	})
	if err != nil {
		return nil, err
	}
	result := make([]domain.StudentImportRecord, 0, len(rows)-1)
	for rowIndex, row := range rows[1:] {
		result = append(result, domain.StudentImportRecord{
			Row:       rowIndex + 2,
			Name:      cell(row, indexes["name"]),
			NISN:      cell(row, indexes["nisn"]),
			NIPD:      cell(row, indexes["nipd"]),
			NIK:       cell(row, indexes["nik"]),
			BirthDate: cell(row, indexes["birth_date"]),
			Gender:    cell(row, indexes["gender"]),
		})
	}
	return result, nil
}

func readWorkbook(reader io.Reader) ([][]string, error) {
	workbook, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, domain.ErrImportFormat
	}
	defer func() { _ = workbook.Close() }()
	sheets := workbook.GetSheetList()
	if len(sheets) == 0 {
		return nil, domain.ErrImportFormat
	}
	rows, err := workbook.GetRows(sheets[0])
	if err != nil || len(rows) == 0 {
		return nil, domain.ErrImportFormat
	}
	return rows, nil
}

func importColumns(headers []string, aliases map[string][]string) ([]string, map[string]int, error) {
	normalized := make(map[string]int, len(headers))
	for index, header := range headers {
		normalized[normalizeHeader(header)] = index
	}
	indexes := make(map[string]int, len(aliases))
	for field, fieldAliases := range aliases {
		for _, alias := range fieldAliases {
			if index, exists := normalized[alias]; exists {
				indexes[field] = index
				break
			}
		}
	}
	for _, field := range []string{"name"} {
		if _, exists := indexes[field]; !exists {
			return nil, nil, domain.ErrImportFormat
		}
	}
	return headers, indexes, nil
}

func normalizeHeader(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	replacer := strings.NewReplacer(" ", "", "_", "", "-", "", ".", "", "/", "")
	return replacer.Replace(value)
}

func cell(row []string, index int) string {
	if index < 0 || index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}
