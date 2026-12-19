package service

import (
	"context"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/stretchr/testify/require"
)

func TestDashboardService_GetDashboardBirthdaysV1_DefaultAnchorAndWindow(t *testing.T) {
	window := int32(model.DashboardBirthdaysWindowDaysDefault)

	mock := &mockDashboardRepository{
		getDashboardBirthdaysV1Func: func(ctx context.Context, params database.GetDashboardBirthdaysV1Params) ([]database.GetDashboardBirthdaysV1Row, error) {
			require.Equal(t, window, params.PWindowDays)
			require.False(t, params.PAnchorDate.IsZero())
			return nil, nil
		},
	}
	svc := NewDashboardService(mock)

	resp, err := svc.GetDashboardBirthdaysV1(context.Background(), model.GetDashboardBirthdaysV1Query{})
	require.NoError(t, err)
	require.Equal(t, model.DashboardBirthdaysWindowDaysDefault, resp.WindowDays)
	require.False(t, resp.AnchorDate.Time.IsZero())
}

func TestDashboardService_GetDashboardBirthdaysV1_MapsItemFields(t *testing.T) {
	anchor := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	birth := time.Date(2010, 3, 15, 0, 0, 0, 0, time.UTC)
	occurrence := anchor
	label := "today"
	patron := "Сергеевич"

	mock := &mockDashboardRepository{
		getDashboardBirthdaysV1Func: func(ctx context.Context, params database.GetDashboardBirthdaysV1Params) ([]database.GetDashboardBirthdaysV1Row, error) {
			return []database.GetDashboardBirthdaysV1Row{{
				PersonKind:     "athlete",
				ID:             42,
				LastName:       "Иванов",
				FirstName:      "Пётр",
				Patronymic:     patron,
				BirthDate:      birth,
				OccurrenceDate: occurrence,
				DayOffset:      0,
				RelativeLabel:  label,
				TurningAge:     16,
			}}, nil
		},
	}
	resp, err := NewDashboardService(mock).GetDashboardBirthdaysV1(context.Background(), model.GetDashboardBirthdaysV1Query{
		AnchorDate: model.DateOnly{Time: anchor},
		WindowDays: intPtr(4),
	})
	require.NoError(t, err)
	require.Len(t, resp.Items, 1)
	item := resp.Items[0]
	require.Equal(t, "athlete", item.PersonKind)
	require.Equal(t, int64(42), item.ID)
	require.NotNil(t, item.Patronymic)
	require.Equal(t, patron, *item.Patronymic)
	require.NotNil(t, item.RelativeLabel)
	require.Equal(t, label, *item.RelativeLabel)
	require.Equal(t, 16, item.TurningAge)
	require.Equal(t, "2026-12-10", resp.FromDate.Time.Format("2006-01-02"))
	require.Equal(t, "2026-12-18", resp.ToDate.Time.Format("2006-01-02"))
}

func intPtr(v int) *int {
	return &v
}
