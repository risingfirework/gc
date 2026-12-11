package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrCommonReportAccessDenied = errors.New("akses komponen raport ditolak")
	ErrInvalidAttendance        = errors.New("data kehadiran tidak valid")
	ErrInvalidExtracurricular   = errors.New("data ekstrakurikuler tidak valid")
	ErrInvalidReportNote        = errors.New("data catatan raport tidak valid")
)

type ReportAttendance struct {
	ReportCardID   string    `json:"report_card_id"`
	SickDays       int       `json:"sick_days"`
	PermissionDays int       `json:"permission_days"`
	AbsentDays     int       `json:"absent_days"`
	Note           string    `json:"note"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type UpsertAttendanceRequest struct {
	SickDays       int    `json:"sick_days"`
	PermissionDays int    `json:"permission_days"`
	AbsentDays     int    `json:"absent_days"`
	Note           string `json:"note"`
}

type ReportExtracurricular struct {
	ID           string    `json:"id"`
	ReportCardID string    `json:"report_card_id"`
	Name         string    `json:"name"`
	Predicate    string    `json:"predicate"`
	Description  string    `json:"description"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UpsertExtracurricularRequest struct {
	Name        string `json:"name"`
	Predicate   string `json:"predicate"`
	Description string `json:"description"`
}

type ReportNote struct {
	ID           string    `json:"id"`
	ReportCardID string    `json:"report_card_id"`
	NoteType     string    `json:"note_type"`
	Content      string    `json:"content"`
	AuthorID     string    `json:"author_id"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UpsertReportNoteRequest struct {
	NoteType string `json:"note_type"`
	Content  string `json:"content"`
}

type ReportCommonService interface {
	UpsertAttendance(context.Context, string, string, string, UpsertAttendanceRequest) (*ReportAttendance, error)
	UpsertExtracurricular(context.Context, string, string, string, UpsertExtracurricularRequest) (*ReportExtracurricular, error)
	UpsertNote(context.Context, string, string, string, UpsertReportNoteRequest) (*ReportNote, error)
	GetAttendance(context.Context, string, string, string) (*ReportAttendance, error)
	ListExtracurriculars(context.Context, string, string, string) ([]ReportExtracurricular, error)
	ListNotes(context.Context, string, string, string) ([]ReportNote, error)
}

type ReportCommonRepository interface {
	UpsertAttendance(context.Context, string, string, string, UpsertAttendanceRequest) (*ReportAttendance, error)
	UpsertExtracurricular(context.Context, string, string, string, UpsertExtracurricularRequest) (*ReportExtracurricular, error)
	UpsertNote(context.Context, string, string, string, UpsertReportNoteRequest) (*ReportNote, error)
	GetAttendance(context.Context, string, string, string) (*ReportAttendance, error)
	ListExtracurriculars(context.Context, string, string, string) ([]ReportExtracurricular, error)
	ListNotes(context.Context, string, string, string) ([]ReportNote, error)
}
