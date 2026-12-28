package domain

import (
	"context"
	"errors"
)

var (
	ErrScheduleInvalid  = errors.New("data jadwal tidak valid")
	ErrScheduleConflict = errors.New("jadwal bentrok dengan slot lain")
)

// LessonSchedule adalah satu slot KBM: hari x blok jam ke- untuk sebuah kelas.
type LessonSchedule struct {
	ID          string `json:"id"`
	ClassID     string `json:"class_id"`
	ClassName   string `json:"class_name"`
	SubjectID   string `json:"subject_id"`
	SubjectName string `json:"subject_name"`
	TeacherID   string `json:"teacher_user_id"`
	TeacherName string `json:"teacher_name"`
	DayOfWeek   int    `json:"day_of_week"`
	PeriodStart int    `json:"period_start"`
	PeriodCount int    `json:"period_count"`
	Room        string `json:"room"`
	Note        string `json:"note"`
}

type LessonScheduleInput struct {
	SubjectID   string `json:"subject_id"`
	TeacherID   string `json:"teacher_user_id"`
	DayOfWeek   int    `json:"day_of_week"`
	PeriodStart int    `json:"period_start"`
	PeriodCount int    `json:"period_count"`
	Room        string `json:"room"`
	Note        string `json:"note"`
}

// ReplaceLessonScheduleRequest mengganti seluruh slot satu kelas dalam
// sekali simpan (semantik "simpan tabel jadwal").
type ReplaceLessonScheduleRequest struct {
	ClassID string                `json:"class_id"`
	Slots   []LessonScheduleInput `json:"slots"`
}

type LessonScheduleService interface {
	ListForClass(ctx context.Context, actorID, schoolID, classID string) ([]LessonSchedule, error)
	ListForSchool(ctx context.Context, actorID, schoolID string) ([]LessonSchedule, error)
	ReplaceForClass(ctx context.Context, actorID, schoolID string, input ReplaceLessonScheduleRequest) ([]LessonSchedule, error)
	TeacherSchedule(ctx context.Context, actorID string) ([]LessonSchedule, error)
}
