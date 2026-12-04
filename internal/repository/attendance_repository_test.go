package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) GetAttendanceSessionsSummaryV1(ctx context.Context, occurrenceDate time.Time) ([]database.GetAttendanceSessionsSummaryV1Row, error) {
	if m.getAttendanceSessionsSummaryV1Func != nil {
		return m.getAttendanceSessionsSummaryV1Func(ctx, occurrenceDate)
	}
	return nil, nil
}

func TestAttendanceRepository_Delegates(t *testing.T) {
	day := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	mock := &mockStore{
		getAttendanceSessionsSummaryV1Func: func(ctx context.Context, occurrenceDate time.Time) ([]database.GetAttendanceSessionsSummaryV1Row, error) {
			require.Equal(t, day, occurrenceDate)
			return []database.GetAttendanceSessionsSummaryV1Row{{SessionID: 1}}, nil
		},
	}
	rows, err := NewAttendanceRepository(mock).GetAttendanceSessionsSummaryV1(context.Background(), day)
	require.NoError(t, err)
	require.Len(t, rows, 1)

	mock = &mockStore{
		getAttendanceSessionsSummaryV1Func: func(ctx context.Context, occurrenceDate time.Time) ([]database.GetAttendanceSessionsSummaryV1Row, error) {
			return nil, errors.New("db")
		},
	}
	_, err = NewAttendanceRepository(mock).GetAttendanceSessionsSummaryV1(context.Background(), day)
	require.Error(t, err)
}
