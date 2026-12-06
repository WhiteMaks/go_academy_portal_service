package controller

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/route"
	"github.com/stretchr/testify/require"
)

func TestAttendanceController_SessionsSummary_Edges(t *testing.T) {
	admin := testAdminUserService()

	t.Run("missing occurrence_date", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAttendanceSessionsSummaryV1, nil, nil)
		ctx.Request.URL.RawQuery = "occurrence_date="
		NewAttendanceController(&mockAttendanceService{}, admin).GetAttendanceSessionsSummaryV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("service error", func(t *testing.T) {
		mock := &mockAttendanceService{
			getAttendanceSessionsSummaryV1Func: func(ctx context.Context, query model.GetAttendanceSessionsSummaryV1Query) ([]model.AttendanceSessionSummaryV1, error) {
				return nil, context.Canceled
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAttendanceSessionsSummaryV1, nil, nil)
		ctx.Request.URL.RawQuery = "occurrence_date=2026-01-15"
		NewAttendanceController(mock, admin).GetAttendanceSessionsSummaryV1(ctx)
		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("success", func(t *testing.T) {
		day := model.DateOnly{Time: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)}
		mock := &mockAttendanceService{
			getAttendanceSessionsSummaryV1Func: func(ctx context.Context, query model.GetAttendanceSessionsSummaryV1Query) ([]model.AttendanceSessionSummaryV1, error) {
				require.Equal(t, day.Time.Year(), query.OccurrenceDate.Time.Year())
				return []model.AttendanceSessionSummaryV1{}, nil
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAttendanceSessionsSummaryV1, nil, nil)
		ctx.Request.URL.RawQuery = "occurrence_date=2026-01-15"
		NewAttendanceController(mock, admin).GetAttendanceSessionsSummaryV1(ctx)
		require.Equal(t, http.StatusOK, rec.Code)
	})
}
