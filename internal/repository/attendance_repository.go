package repository

import (
	"context"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type AttendanceRepository interface {
	GetAttendanceSessionsSummaryV1(ctx context.Context, occurrenceDate time.Time) ([]database.GetAttendanceSessionsSummaryV1Row, error)
}

type attendanceRepository struct {
	store database.Store
}

func NewAttendanceRepository(store database.Store) AttendanceRepository {
	return &attendanceRepository{store: store}
}

func (r *attendanceRepository) GetAttendanceSessionsSummaryV1(ctx context.Context, occurrenceDate time.Time) ([]database.GetAttendanceSessionsSummaryV1Row, error) {
	return r.store.GetAttendanceSessionsSummaryV1(ctx, occurrenceDate)
}
