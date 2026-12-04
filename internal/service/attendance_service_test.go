package service

import (
	"context"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestAttendanceService_GetAttendanceSessionsSummaryV1_MissingDate(t *testing.T) {
	svc := NewAttendanceService(&mockAttendanceRepository{})
	_, err := svc.GetAttendanceSessionsSummaryV1(context.Background(), model.GetAttendanceSessionsSummaryV1Query{})
	require.ErrorIs(t, err, ErrGroupAttendanceValidation)
}

func TestAttendanceService_GetAttendanceSessionsSummaryV1_MapsRows(t *testing.T) {
	day := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	mock := &mockAttendanceRepository{
		getAttendanceSessionsSummaryV1Func: func(ctx context.Context, occurrenceDate time.Time) ([]database.GetAttendanceSessionsSummaryV1Row, error) {
			require.Equal(t, day, occurrenceDate)
			return []database.GetAttendanceSessionsSummaryV1Row{{
				SessionID: 10, GroupID: 5, Title: "Группа А", Present: 3, Unmarked: 1,
				OccurrenceDate: day, SessionPhase: "active",
			}}, nil
		},
	}
	svc := NewAttendanceService(mock)
	items, err := svc.GetAttendanceSessionsSummaryV1(context.Background(), model.GetAttendanceSessionsSummaryV1Query{
		OccurrenceDate: model.DateOnly{Time: day},
	})
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, int64(10), items[0].SessionID)
	require.Equal(t, int64(3), items[0].Present)
}

func TestAttendanceService_GetAttendanceSessionsSummaryV1_RepoError(t *testing.T) {
	mock := &mockAttendanceRepository{
		getAttendanceSessionsSummaryV1Func: func(ctx context.Context, occurrenceDate time.Time) ([]database.GetAttendanceSessionsSummaryV1Row, error) {
			return nil, &pq.Error{Code: database.PgErrNoDataFound, Message: "group missing"}
		},
	}
	day := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	_, err := NewAttendanceService(mock).GetAttendanceSessionsSummaryV1(context.Background(), model.GetAttendanceSessionsSummaryV1Query{
		OccurrenceDate: model.DateOnly{Time: day},
	})
	require.ErrorIs(t, err, ErrGroupNotFound)
}
