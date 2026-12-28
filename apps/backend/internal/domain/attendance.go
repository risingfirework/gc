package domain

import (
	"context"
	"errors"
)

var (
	ErrAttendanceInvalid      = errors.New("data absensi tidak valid")
	ErrAttendanceClassUnknown = errors.New("kelas tidak ditemukan di sekolah ini")
)

// Status absensi harian siswa.
const (
	AttendancePresent    = "present"
	AttendanceSick       = "sick"
	AttendancePermission = "permission"
	AttendanceAbsent     = "absent"
)

func ValidAttendanceStatus(value string) bool {
	switch value {
	case AttendancePresent, AttendanceSick, AttendancePermission, AttendanceAbsent:
		return true
	}
	return false
}

// AttendanceEntry adalah satu baris absensi per siswa pada satu tanggal.
// Status kosong berarti belum diabsen.
type AttendanceEntry struct {
	StudentUserID string `json:"student_user_id"`
	Name          string `json:"name"`
	Email         string `json:"email,omitempty"`
	Status        string `json:"status"`
	Note          string `json:"note"`
}

type AttendanceSheet struct {
	ClassID string            `json:"class_id"`
	Date    string            `json:"date"`
	Entries []AttendanceEntry `json:"entries"`
}

type AttendanceUpsertEntry struct {
	StudentUserID string `json:"student_user_id"`
	Status        string `json:"status"`
	Note          string `json:"note"`
}

type AttendanceUpsertRequest struct {
	ClassID string                  `json:"class_id"`
	Date    string                  `json:"date"`
	Entries []AttendanceUpsertEntry `json:"entries"`
}

type AttendanceSummaryRow struct {
	StudentUserID string `json:"student_user_id"`
	Name          string `json:"name"`
	Present       int    `json:"present"`
	Sick          int    `json:"sick"`
	Permission    int    `json:"permission"`
	Absent        int    `json:"absent"`
	Recorded      int    `json:"recorded"`
}

// AttendanceService mengelola absensi siswa harian (modul B1) dan absensi
// guru (modul B4).
type AttendanceService interface {
	Sheet(ctx context.Context, actorID, schoolID, classID, date string) (*AttendanceSheet, bool, error)
	Upsert(ctx context.Context, actorID, schoolID string, input AttendanceUpsertRequest) (int, error)
	Summary(ctx context.Context, actorID, schoolID, classID, start, end string) ([]AttendanceSummaryRow, error)
	TeacherSheet(ctx context.Context, actorID, schoolID, date string) (*TeacherAttendanceSheet, bool, error)
	TeacherUpsert(ctx context.Context, actorID, schoolID string, input TeacherAttendanceUpsertRequest) (int, error)
	TeacherSummary(ctx context.Context, actorID, schoolID, start, end string) ([]TeacherAttendanceSummaryRow, error)
}

// TeacherAttendanceEntry adalah status satu guru pada satu tanggal.
type TeacherAttendanceEntry struct {
	TeacherUserID string `json:"teacher_user_id"`
	Name          string `json:"name"`
	Role          string `json:"role"`
	Status        string `json:"status"`
	Note          string `json:"note"`
}

type TeacherAttendanceSheet struct {
	Date    string                   `json:"date"`
	Entries []TeacherAttendanceEntry `json:"entries"`
}

type TeacherAttendanceUpsertEntry struct {
	TeacherUserID string `json:"teacher_user_id"`
	Status        string `json:"status"`
	Note          string `json:"note"`
}

type TeacherAttendanceUpsertRequest struct {
	Date    string                         `json:"date"`
	Entries []TeacherAttendanceUpsertEntry `json:"entries"`
}

type TeacherAttendanceSummaryRow struct {
	TeacherUserID string `json:"teacher_user_id"`
	Name          string `json:"name"`
	Present       int    `json:"present"`
	Sick          int    `json:"sick"`
	Permission    int    `json:"permission"`
	Absent        int    `json:"absent"`
	Recorded      int    `json:"recorded"`
}
