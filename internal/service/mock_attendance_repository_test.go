package service

import (
	"context"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
)

type mockAttendanceRepository struct {
	getAttendanceSessionsSummaryV1Func func(ctx context.Context, occurrenceDate time.Time) ([]database.GetAttendanceSessionsSummaryV1Row, error)
}

func (m *mockAttendanceRepository) GetAttendanceSessionsSummaryV1(ctx context.Context, occurrenceDate time.Time) ([]database.GetAttendanceSessionsSummaryV1Row, error) {
	return m.getAttendanceSessionsSummaryV1Func(ctx, occurrenceDate)
}
