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

// AttendanceService mengelola absensi siswa harian (modul B1).
type AttendanceService interface {
	Sheet(ctx context.Context, actorID, schoolID, classID, date string) (*AttendanceSheet, bool, error)
	Upsert(ctx context.Context, actorID, schoolID string, input AttendanceUpsertRequest) (int, error)
	Summary(ctx context.Context, actorID, schoolID, classID, start, end string) ([]AttendanceSummaryRow, error)
}
