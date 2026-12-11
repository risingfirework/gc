package domain

import "testing"

func TestDefaultReportTemplateHasLevelSpecificSections(t *testing.T) {
	smk, err := DefaultReportTemplate("SMK")
	if err != nil {
		t.Fatalf("DefaultReportTemplate() error = %v", err)
	}
	if len(smk.Sections) != 9 || smk.Sections[6] != "pkl" {
		t.Fatalf("unexpected SMK sections: %+v", smk.Sections)
	}
}

func TestDefaultReportTemplateRejectsUnknownLevel(t *testing.T) {
	if _, err := DefaultReportTemplate("TK"); err != ErrInvalidReportTemplate {
		t.Fatalf("error = %v, want %v", err, ErrInvalidReportTemplate)
	}
}
