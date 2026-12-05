package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/middleware"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/route"
	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAttendanceController_GetAttendanceSessionsSummaryV1_200(t *testing.T) {
	attendanceMock := &mockAttendanceService{
		getAttendanceSessionsSummaryV1Func: func(ctx context.Context, query model.GetAttendanceSessionsSummaryV1Query) ([]model.AttendanceSessionSummaryV1, error) {
			require.Equal(t, 2026, query.OccurrenceDate.Time.Year())
			require.Equal(t, time.November, query.OccurrenceDate.Time.Month())
			require.Equal(t, 25, query.OccurrenceDate.Time.Day())
			return []model.AttendanceSessionSummaryV1{
				{SessionID: 1, GroupID: 2, Title: "G", SessionPhase: "upcoming"},
			}, nil
		},
	}
	userMock := &mockUserService{hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
		return true
	}}

	gin.SetMode(gin.TestMode)
	testContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))
	testContext.Request = httptest.NewRequest(http.MethodGet, route.ApiAttendanceSessionsSummaryV1+"?occurrence_date=2026-11-25", nil)

	NewAttendanceController(attendanceMock, userMock).GetAttendanceSessionsSummaryV1(testContext)
	require.Equal(t, http.StatusOK, testContext.Writer.Status())
}

func TestAttendanceController_GetAttendanceSessionsSummaryV1_403(t *testing.T) {
	userMock := &mockUserService{hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
		return false
	}}

	gin.SetMode(gin.TestMode)
	testContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))
	testContext.Request = httptest.NewRequest(http.MethodGet, route.ApiAttendanceSessionsSummaryV1+"?occurrence_date=2026-11-25", nil)

	NewAttendanceController(&mockAttendanceService{}, userMock).GetAttendanceSessionsSummaryV1(testContext)
	require.Equal(t, http.StatusForbidden, testContext.Writer.Status())
}

func TestAttendanceController_GetAttendanceSessionsSummaryV1_400_missingOccurrenceDate(t *testing.T) {
	userMock := &mockUserService{hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
		return true
	}}

	gin.SetMode(gin.TestMode)
	testContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))
	testContext.Request = httptest.NewRequest(http.MethodGet, route.ApiAttendanceSessionsSummaryV1, nil)

	NewAttendanceController(&mockAttendanceService{}, userMock).GetAttendanceSessionsSummaryV1(testContext)
	require.Equal(t, http.StatusBadRequest, testContext.Writer.Status())
}

func TestAttendanceController_GetAttendanceSessionsSummaryV1_400_invalidOccurrenceDate(t *testing.T) {
	userMock := &mockUserService{hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
		return true
	}}

	gin.SetMode(gin.TestMode)
	testContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))
	testContext.Request = httptest.NewRequest(http.MethodGet, route.ApiAttendanceSessionsSummaryV1+"?occurrence_date=bad", nil)

	NewAttendanceController(&mockAttendanceService{}, userMock).GetAttendanceSessionsSummaryV1(testContext)
	require.Equal(t, http.StatusBadRequest, testContext.Writer.Status())
}
