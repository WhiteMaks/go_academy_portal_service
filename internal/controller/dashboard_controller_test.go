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

func TestDashboardController_GetDashboardBirthdaysV1_200(t *testing.T) {
	anchor := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	dashboardMock := &mockDashboardService{
		getDashboardBirthdaysV1Func: func(ctx context.Context, query model.GetDashboardBirthdaysV1Query) (model.GetDashboardBirthdaysV1Response, error) {
			require.NotNil(t, query.WindowDays)
			require.Equal(t, 4, *query.WindowDays)
			require.Equal(t, anchor.Format("2006-01-02"), query.AnchorDate.Time.Format("2006-01-02"))
			return model.GetDashboardBirthdaysV1Response{
				AnchorDate: model.DateOnly{Time: anchor},
				WindowDays: 4,
				Items:      []model.DashboardBirthdayItemV1{},
			}, nil
		},
	}
	userMock := &mockUserService{hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
		return true
	}}

	gin.SetMode(gin.TestMode)
	testContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))
	testContext.Request = httptest.NewRequest(http.MethodGet, route.ApiDashboardBirthdaysV1+"?window_days=4&anchor_date=2026-12-14", nil)

	NewDashboardController(dashboardMock, userMock).GetDashboardBirthdaysV1(testContext)
	require.Equal(t, http.StatusOK, testContext.Writer.Status())
}

func TestDashboardController_GetDashboardBirthdaysV1_403(t *testing.T) {
	userMock := &mockUserService{hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
		return false
	}}

	gin.SetMode(gin.TestMode)
	testContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))
	testContext.Request = httptest.NewRequest(http.MethodGet, route.ApiDashboardBirthdaysV1, nil)

	NewDashboardController(&mockDashboardService{}, userMock).GetDashboardBirthdaysV1(testContext)
	require.Equal(t, http.StatusForbidden, testContext.Writer.Status())
}

func TestDashboardController_GetDashboardBirthdaysV1_400_windowDaysZero(t *testing.T) {
	dashboardMock := validatingDashboardServiceMock(t)
	userMock := &mockUserService{hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
		return true
	}}

	gin.SetMode(gin.TestMode)
	testContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))
	testContext.Request = httptest.NewRequest(http.MethodGet, route.ApiDashboardBirthdaysV1+"?window_days=0", nil)

	NewDashboardController(dashboardMock, userMock).GetDashboardBirthdaysV1(testContext)
	require.Equal(t, http.StatusBadRequest, testContext.Writer.Status())
}

func TestDashboardController_GetDashboardBirthdaysV1_400_windowDays15(t *testing.T) {
	dashboardMock := validatingDashboardServiceMock(t)
	userMock := &mockUserService{hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
		return true
	}}

	gin.SetMode(gin.TestMode)
	testContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))
	testContext.Request = httptest.NewRequest(http.MethodGet, route.ApiDashboardBirthdaysV1+"?window_days=15", nil)

	NewDashboardController(dashboardMock, userMock).GetDashboardBirthdaysV1(testContext)
	require.Equal(t, http.StatusBadRequest, testContext.Writer.Status())
}

func validatingDashboardServiceMock(t *testing.T) *mockDashboardService {
	t.Helper()
	return &mockDashboardService{
		getDashboardBirthdaysV1Func: func(ctx context.Context, query model.GetDashboardBirthdaysV1Query) (model.GetDashboardBirthdaysV1Response, error) {
			if _, err := model.PrepareGetDashboardBirthdaysV1Params(query); err != nil {
				return model.GetDashboardBirthdaysV1Response{}, err
			}
			return model.GetDashboardBirthdaysV1Response{}, nil
		},
	}
}

func TestDashboardController_GetDashboardBirthdaysV1_400_invalidAnchorDate(t *testing.T) {
	userMock := &mockUserService{hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
		return true
	}}

	gin.SetMode(gin.TestMode)
	testContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))
	testContext.Request = httptest.NewRequest(http.MethodGet, route.ApiDashboardBirthdaysV1+"?anchor_date=not-a-date", nil)

	NewDashboardController(&mockDashboardService{}, userMock).GetDashboardBirthdaysV1(testContext)
	require.Equal(t, http.StatusBadRequest, testContext.Writer.Status())
}
