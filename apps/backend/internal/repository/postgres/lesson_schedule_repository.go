package postgres

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

// LessonScheduleRepository menyimpan jadwal KBM mingguan per kelas.
// Operator/principal bebas; guru dapat melihat jadwalnya & jadwal kelas
// tempat ia ditugaskan.
type LessonScheduleRepository struct {
	db *pgxpool.Pool
}

func NewLessonScheduleRepository(db *pgxpool.Pool) *LessonScheduleRepository {
	return &LessonScheduleRepository{db: db}
}

const scheduleColumns = `sc.id::text, sc.class_id::text, c.name, sc.subject_id::text, s.name,
	sc.teacher_user_id::text, COALESCE(u.name, ''), sc.day_of_week, sc.period_start, sc.period_count,
	sc.room, sc.note`

const scheduleFrom = ` FROM lesson_schedules sc
	JOIN school_classes c ON c.id = sc.class_id
	JOIN school_subjects s ON s.id = sc.subject_id
	LEFT JOIN users u ON u.id = sc.teacher_user_id`

func scanSchedule(row pgx.Row) (domain.LessonSchedule, error) {
	var item domain.LessonSchedule
	err := row.Scan(&item.ID, &item.ClassID, &item.ClassName, &item.SubjectID, &item.SubjectName,
		&item.TeacherID, &item.TeacherName, &item.DayOfWeek, &item.PeriodStart, &item.PeriodCount,
		&item.Room, &item.Note)
	return item, err
}

func (r *LessonScheduleRepository) list(ctx context.Context, query string, args ...any) ([]domain.LessonSchedule, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list lesson schedules: %w", err)
	}
	defer rows.Close()
	items := make([]domain.LessonSchedule, 0)
	for rows.Next() {
		item, err := scanSchedule(rows)
		if err != nil {
			return nil, fmt.Errorf("scan lesson schedule: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *LessonScheduleRepository) requireWriter(ctx context.Context, actorID, schoolID string) error {
	var allowed bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM schools WHERE id=$2 AND status='active') AND EXISTS (
			SELECT 1 FROM school_memberships
			WHERE user_id=$1 AND school_id=$2 AND status='active' AND role IN ('operator','principal'))`,
		actorID, schoolID).Scan(&allowed)
	if err != nil {
		return fmt.Errorf("check schedule writer: %w", err)
	}
	if !allowed {
		return domain.ErrSchoolAccessDenied
	}
	return nil
}

func (r *LessonScheduleRepository) requireReader(ctx context.Context, actorID, schoolID string) error {
	var allowed bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM school_memberships WHERE user_id=$1 AND school_id=$2 AND status='active')`,
		actorID, schoolID).Scan(&allowed)
	if err != nil {
		return fmt.Errorf("check schedule reader: %w", err)
	}
	if !allowed {
		return domain.ErrSchoolAccessDenied
	}
	return nil
}

func (r *LessonScheduleRepository) ListForClass(ctx context.Context, actorID, schoolID, classID string) ([]domain.LessonSchedule, error) {
	if err := r.requireReader(ctx, actorID, schoolID); err != nil {
		return nil, err
	}
	return r.list(ctx, `SELECT `+scheduleColumns+scheduleFrom+`
		WHERE sc.school_id=$1 AND sc.class_id=$2
		ORDER BY sc.day_of_week, sc.period_start`, schoolID, classID)
}

func (r *LessonScheduleRepository) ListForSchool(ctx context.Context, actorID, schoolID string) ([]domain.LessonSchedule, error) {
	if err := r.requireReader(ctx, actorID, schoolID); err != nil {
		return nil, err
	}
	return r.list(ctx, `SELECT `+scheduleColumns+scheduleFrom+`
		WHERE sc.school_id=$1
		ORDER BY c.name, sc.day_of_week, sc.period_start`, schoolID)
}

func (r *LessonScheduleRepository) TeacherSchedule(ctx context.Context, actorID string) ([]domain.LessonSchedule, error) {
	return r.list(ctx, `SELECT `+scheduleColumns+scheduleFrom+`
		WHERE sc.teacher_user_id=$1
		ORDER BY sc.day_of_week, sc.period_start`, actorID)
}

// ReplaceForClass menulis ulang slot satu kelas secara atomik. Slot valid bila
// jam pertama kelas tidak tumpang tindih satu sama lain dan guru tidak mengajar
// dua kelas berbeda pada jam yang sama (di dalam maupun lintas kelas sekolah).
func (r *LessonScheduleRepository) ReplaceForClass(ctx context.Context, actorID, schoolID string, input domain.ReplaceLessonScheduleRequest) ([]domain.LessonSchedule, error) {
	if err := r.requireWriter(ctx, actorID, schoolID); err != nil {
		return nil, err
	}
	var classSchool string
	err := r.db.QueryRow(ctx, `SELECT school_id::text FROM school_classes WHERE id=$1`, input.ClassID).Scan(&classSchool)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrAttendanceClassUnknown
	}
	if err != nil {
		return nil, fmt.Errorf("resolve class school: %w", err)
	}
	if classSchool != schoolID {
		return nil, domain.ErrAttendanceClassUnknown
	}
	// Deteksi tumpang tindih antar slot dalam permintaan yang sama.
	byDay := map[int][][2]int{}
	for _, slot := range input.Slots {
		interval := [2]int{slot.PeriodStart, slot.PeriodStart + slot.PeriodCount - 1}
		for _, other := range byDay[slot.DayOfWeek] {
			if interval[0] <= other[1] && other[0] <= interval[1] {
				return nil, domain.ErrScheduleConflict
			}
		}
		byDay[slot.DayOfWeek] = append(byDay[slot.DayOfWeek], interval)
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// Bentrok guru lintas kelas (kelas lain di sekolah sama, slot lama dibiarkan
	// saat kelas yang sama): cek setiap slot baru terhadap jadwal kelas lain.
	for _, slot := range input.Slots {
		var conflict bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM lesson_schedules
				WHERE teacher_user_id=$1 AND day_of_week=$2 AND school_id=$3 AND class_id<>$4 AND
				      period_start <= $5::int + $6::int - 1 AND $5::int <= period_start + period_count - 1)`,
			slot.TeacherID, slot.DayOfWeek, schoolID, input.ClassID, slot.PeriodStart, slot.PeriodCount).Scan(&conflict); err != nil {
			return nil, fmt.Errorf("check teacher conflict: %w", err)
		}
		if conflict {
			return nil, domain.ErrScheduleConflict
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO class_subject_teachers (class_id, subject_id, teacher_user_id, school_id)
			VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`, input.ClassID, slot.SubjectID, slot.TeacherID, schoolID); err != nil {
			return nil, fmt.Errorf("sync class assignment: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM lesson_schedules WHERE class_id=$1`, input.ClassID); err != nil {
		return nil, fmt.Errorf("clear old schedule: %w", err)
	}
	for _, slot := range input.Slots {
		if _, err := tx.Exec(ctx, `
			INSERT INTO lesson_schedules (school_id, class_id, subject_id, teacher_user_id,
				day_of_week, period_start, period_count, room, note)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			schoolID, input.ClassID, slot.SubjectID, slot.TeacherID,
			slot.DayOfWeek, slot.PeriodStart, slot.PeriodCount, slot.Room, slot.Note); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return nil, domain.ErrScheduleConflict
			}
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				return nil, domain.ErrScheduleInvalid
			}
			return nil, fmt.Errorf("insert schedule slot: %w", err)
		}
	}
	if err := insertTenantAuditLog(ctx, tx, schoolID, actorID, "lesson_schedule_replaced", "school_class", input.ClassID, map[string]any{
		"slots": len(input.Slots),
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	items, err := r.ListForClass(ctx, actorID, schoolID, input.ClassID)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].DayOfWeek != items[j].DayOfWeek {
			return items[i].DayOfWeek < items[j].DayOfWeek
		}
		return items[i].PeriodStart < items[j].PeriodStart
	})
	return items, nil
}

var _ domain.LessonScheduleService = (*LessonScheduleRepository)(nil)
