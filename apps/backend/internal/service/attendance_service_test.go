package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"tka/apps/backend/internal/domain"
)

type attendanceRepoStub struct {
	domain.AttendanceService
	lastInput domain.AttendanceUpsertRequest
	sheetDate string
}

func (s *attendanceRepoStub) Sheet(_ context.Context, _, _, _, date string) (*domain.AttendanceSheet, bool, error) {
	s.sheetDate = date
	return &domain.AttendanceSheet{Date: date, Entries: []domain.AttendanceEntry{{StudentUserID: "u1", Status: "present"}}}, true, nil
}

func (s *attendanceRepoStub) Upsert(_ context.Context, _, _ string, input domain.AttendanceUpsertRequest) (int, error) {
	s.lastInput = input
	return len(input.Entries), nil
}

func (s *attendanceRepoStub) Summary(context.Context, string, string, string, string, string) ([]domain.AttendanceSummaryRow, error) {
	return nil, nil
}

func TestAttendanceServiceDateRules(t *testing.T) {
	repo := &attendanceRepoStub{}
	svc := NewAttendanceService(repo)
	today := time.Now().UTC().Format("2006-01-02")

	if _, _, err := svc.Sheet(context.Background(), "a", "b", "c", "27-12-2026"); !errors.Is(err, domain.ErrAttendanceInvalid) {
		t.Fatalf("format tanggal salah diterima: %v", err)
	}
	if _, _, err := svc.Sheet(context.Background(), "a", "b", "c", "2099-01-01"); !errors.Is(err, domain.ErrAttendanceInvalid) {
		t.Fatal("tanggal masa depan diterima")
	}
	if _, _, err := svc.Sheet(context.Background(), "a", "b", "c", today); err != nil {
		t.Fatalf("tanggal hari ini ditolak: %v", err)
	}
	if repo.sheetDate != today {
		t.Fatalf("date tidak dinormalisasi: %q", repo.sheetDate)
	}
}

func TestAttendanceServiceUpsertValidatesEntries(t *testing.T) {
	repo := &attendanceRepoStub{}
	svc := NewAttendanceService(repo)
	user := "5f0c1a3e-2b64-4d11-9a0e-7c3d0b9e2f41"
	today := time.Now().UTC().Format("2006-01-02")

	if _, err := svc.Upsert(context.Background(), "a", "s", domain.AttendanceUpsertRequest{ClassID: "c", Date: today}); !errors.Is(err, domain.ErrAttendanceInvalid) {
		t.Fatalf("entries kosong diterima: %v", err)
	}
	if _, err := svc.Upsert(context.Background(), "a", "s", domain.AttendanceUpsertRequest{ClassID: "c", Date: today,
		Entries: []domain.AttendanceUpsertEntry{{StudentUserID: user, Status: "malas"}}}); !errors.Is(err, domain.ErrAttendanceInvalid) {
		t.Fatalf("status tak dikenal diterima: %v", err)
	}
	if _, err := svc.Upsert(context.Background(), "a", "s", domain.AttendanceUpsertRequest{ClassID: "c", Date: today,
		Entries: []domain.AttendanceUpsertEntry{{StudentUserID: "bukan-uuid", Status: "present"}}}); !errors.Is(err, domain.ErrAttendanceInvalid) {
		t.Fatalf("student_user_id non-uuid diterima: %v", err)
	}
	saved, err := svc.Upsert(context.Background(), "a", "s", domain.AttendanceUpsertRequest{ClassID: "c", Date: today,
		Entries: []domain.AttendanceUpsertEntry{{StudentUserID: user, Status: " SICK ", Note: "  flu  "}}})
	if err != nil || saved != 1 {
		t.Fatalf("upsert valid: %v %d", err, saved)
	}
	if repo.lastInput.Entries[0].Status != domain.AttendanceSick || repo.lastInput.Entries[0].Note != "flu" {
		t.Fatalf("normalisasi gagal: %+v", repo.lastInput.Entries[0])
	}
}
