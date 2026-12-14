package repository

import (
	"context"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func TestDashboardRepository_GetDashboardBirthdaysV1_Delegates(t *testing.T) {
	anchor := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	mock := &mockStore{
		getDashboardBirthdaysV1Func: func(ctx context.Context, params database.GetDashboardBirthdaysV1Params) ([]database.GetDashboardBirthdaysV1Row, error) {
			require.Equal(t, anchor, params.PAnchorDate)
			require.Equal(t, int32(4), params.PWindowDays)
			return []database.GetDashboardBirthdaysV1Row{{ID: 1}}, nil
		},
	}
	rows, err := NewDashboardRepository(mock).GetDashboardBirthdaysV1(context.Background(), database.GetDashboardBirthdaysV1Params{
		PAnchorDate: anchor,
		PWindowDays: 4,
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
}
