package domain

import (
	"context"
	"errors"
)

var (
	ErrJournalInvalid    = errors.New("data jurnal tidak valid")
	ErrJournalNotFound   = errors.New("jurnal mengajar tidak ditemukan")
	ErrJournalAssignment = errors.New("guru tidak ditugaskan pada kelas/mapel ini")
)

// TeachingJournal adalah satu entri kegiatan belajar-mengajar.
type TeachingJournal struct {
	ID           string `json:"id"`
	ClassID      string `json:"class_id"`
	ClassName    string `json:"class_name"`
	SubjectID    string `json:"subject_id"`
	SubjectName  string `json:"subject_name"`
	TeacherID    string `json:"teacher_user_id"`
	TeacherName  string `json:"teacher_name,omitempty"`
	LessonDate   string `json:"lesson_date"`
	PeriodStart  int    `json:"period_start"`
	PeriodCount  int    `json:"period_count"`
	Material     string `json:"material"`
	Activity     string `json:"activity"`
	Note         string `json:"note"`
	StudentsMiss int    `json:"absent_students"`
	CreatedAt    string `json:"created_at"`
}

type TeachingJournalInput struct {
	ClassID     string `json:"class_id"`
	SubjectID   string `json:"subject_id"`
	LessonDate  string `json:"lesson_date"`
	PeriodStart int    `json:"period_start"`
	PeriodCount int    `json:"period_count"`
	Material    string `json:"material"`
	Activity    string `json:"activity"`
	Note        string `json:"note"`
}

// TeachingJournalRepository adalah antarmuka data modul jurnal mengajar.
type TeachingJournalRepository interface {
	ListForTeacher(ctx context.Context, actorID, classID, subjectID, start, end string) ([]TeachingJournal, error)
	ListForSchool(ctx context.Context, actorID, schoolID, classID, start, end string) ([]TeachingJournal, error)
	TeacherAssignments(ctx context.Context, actorID string) ([]ClassAssignmentOption, error)
	Create(ctx context.Context, actorID, schoolID string, input TeachingJournalInput) (*TeachingJournal, error)
	Update(ctx context.Context, actorID, schoolID, id string, input TeachingJournalInput) (*TeachingJournal, error)
	Delete(ctx context.Context, actorID, schoolID, id string) error
}

type TeachingJournalService interface {
	ListForTeacher(ctx context.Context, actorID string, classID string, subjectID string, start string, end string) ([]TeachingJournal, error)
	// ListForSchool: jurnal seluruh guru untuk operator/kepala sekolah.
	ListForSchool(ctx context.Context, actorID string, schoolID string, classID string, start string, end string) ([]TeachingJournal, error)
	Create(ctx context.Context, actorID string, schoolID string, input TeachingJournalInput) (*TeachingJournal, error)
	Update(ctx context.Context, actorID string, schoolID string, id string, input TeachingJournalInput) (*TeachingJournal, error)
	Delete(ctx context.Context, actorID string, schoolID string, id string) error
	// Options daftar kelas+mapel yang ditugaskan ke guru ini.
	TeacherAssignments(ctx context.Context, actorID string) ([]ClassAssignmentOption, error)
}

// ClassAssignmentOption adalah pasangan kelas-mapel aktif untuk guru.
type ClassAssignmentOption struct {
	ClassID     string `json:"class_id"`
	ClassName   string `json:"class_name"`
	SchoolID    string `json:"school_id"`
	SchoolName  string `json:"school_name"`
	SubjectID   string `json:"subject_id"`
	SubjectName string `json:"subject_name"`
}
