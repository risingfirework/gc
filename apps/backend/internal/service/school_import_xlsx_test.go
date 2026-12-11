package service

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"

	"tka/apps/backend/internal/domain"
)

func TestParseTeacherWorkbookMapsIndonesianHeaders(t *testing.T) {
	workbook := excelize.NewFile()
	defer func() { _ = workbook.Close() }()
	_ = workbook.SetSheetRow("Sheet1", "A1", &[]interface{}{"Nama Guru", "Email", "NIP", "NUPTK"})
	_ = workbook.SetSheetRow("Sheet1", "A2", &[]interface{}{"Guru Satu", "guru@example.com", "12345678", ""})
	var buffer bytes.Buffer
	if err := workbook.Write(&buffer); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	records, err := ParseTeacherWorkbook(&buffer)
	if err != nil {
		t.Fatalf("ParseTeacherWorkbook() error = %v", err)
	}
	if len(records) != 1 || records[0].Name != "Guru Satu" || records[0].Email != "guru@example.com" {
		t.Fatalf("unexpected records: %+v", records)
	}
}

func TestParseStudentWorkbookRequiresNameHeader(t *testing.T) {
	workbook := excelize.NewFile()
	defer func() { _ = workbook.Close() }()
	_ = workbook.SetSheetRow("Sheet1", "A1", &[]interface{}{"NISN"})
	var buffer bytes.Buffer
	if err := workbook.Write(&buffer); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	_, err := ParseStudentWorkbook(&buffer)
	if err != domain.ErrImportFormat {
		t.Fatalf("ParseStudentWorkbook() error = %v, want %v", err, domain.ErrImportFormat)
	}
}
