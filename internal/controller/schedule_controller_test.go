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
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestScheduleController_GetScheduleFilterOptionsV1_200(t *testing.T) {
	scheduleMock := &mockScheduleService{
		getScheduleFilterOptionsV1Func: func(ctx context.Context, query model.GetScheduleFilterOptionsV1Query) (model.GetScheduleFilterOptionsV1Response, error) {
			require.True(t, query.IncludeInactiveGroups)
			return model.GetScheduleFilterOptionsV1Response{
				Branches: []model.ScheduleFilterBranchOptionV1{{ID: 1, Name: "Центр"}},
			}, nil
		},
	}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodGet, route.ApiScheduleFilterOptionsV1+"?include_inactive_groups=true", nil)
	testContext.Request = req
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewScheduleController(scheduleMock, userMock).GetScheduleFilterOptionsV1(testContext)

	require.Equal(t, http.StatusOK, recorder.Code)
}

func TestScheduleController_GetScheduleFilterOptionsV1_400_bind(t *testing.T) {
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}
	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodGet, route.ApiScheduleFilterOptionsV1+"?include_inactive_groups=maybe", nil)
	testContext.Request = req
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewScheduleController(&mockScheduleService{}, userMock).GetScheduleFilterOptionsV1(testContext)
	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestScheduleController_GetScheduleFilterOptionsV1_500(t *testing.T) {
	scheduleMock := &mockScheduleService{
		getScheduleFilterOptionsV1Func: func(ctx context.Context, query model.GetScheduleFilterOptionsV1Query) (model.GetScheduleFilterOptionsV1Response, error) {
			return model.GetScheduleFilterOptionsV1Response{}, context.Canceled
		},
	}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}
	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodGet, route.ApiScheduleFilterOptionsV1, nil)
	testContext.Request = req
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewScheduleController(scheduleMock, userMock).GetScheduleFilterOptionsV1(testContext)
	require.Equal(t, http.StatusInternalServerError, recorder.Code)
}

func TestScheduleController_GetScheduleFilterOptionsV1_403(t *testing.T) {
	scheduleMock := &mockScheduleService{}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return false
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodGet, route.ApiScheduleFilterOptionsV1, nil)
	testContext.Request = req
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("coach", string(database.RootUserRoleCoach), time.Minute))

	NewScheduleController(scheduleMock, userMock).GetScheduleFilterOptionsV1(testContext)

	require.Equal(t, http.StatusForbidden, recorder.Code)
}

func TestScheduleController_GetScheduleEventsV1_200(t *testing.T) {
	scheduleMock := &mockScheduleService{
		getScheduleEventsV1Func: func(ctx context.Context, query model.GetScheduleEventsV1Query) (model.GetScheduleEventsV1Response, error) {
			require.Equal(t, 2026, query.From.Time.Year())
			return model.GetScheduleEventsV1Response{
				Events: []model.ScheduleEventV1Response{},
				From:   query.From,
				To:     query.To,
				Total:  0,
			}, nil
		},
	}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodGet, route.ApiScheduleEventsV1+"?from=2026-11-24&to=2026-11-30", nil)
	testContext.Request = req
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewScheduleController(scheduleMock, userMock).GetScheduleEventsV1(testContext)

	require.Equal(t, http.StatusOK, recorder.Code)
}

func TestScheduleController_GetScheduleEventsV1_403(t *testing.T) {
	scheduleMock := &mockScheduleService{}
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return false
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodGet, route.ApiScheduleEventsV1+"?from=2026-11-24&to=2026-11-30", nil)
	testContext.Request = req
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("coach", string(database.RootUserRoleCoach), time.Minute))

	NewScheduleController(scheduleMock, userMock).GetScheduleEventsV1(testContext)

	require.Equal(t, http.StatusForbidden, recorder.Code)
}

func TestScheduleController_GetScheduleEventsV1_400_missingFrom(t *testing.T) {
	scheduleSvc := service.NewScheduleService(&mockScheduleRepository{})
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodGet, route.ApiScheduleEventsV1+"?to=2026-11-30", nil)
	testContext.Request = req
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewScheduleController(scheduleSvc, userMock).GetScheduleEventsV1(testContext)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestScheduleController_GetScheduleEventsV1_400_invalidRange(t *testing.T) {
	scheduleSvc := service.NewScheduleService(&mockScheduleRepository{})
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodGet, route.ApiScheduleEventsV1+"?from=2026-12-01&to=2026-11-30", nil)
	testContext.Request = req
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewScheduleController(scheduleSvc, userMock).GetScheduleEventsV1(testContext)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestScheduleController_GetScheduleEventsV1_400_spanTooLarge(t *testing.T) {
	scheduleSvc := service.NewScheduleService(&mockScheduleRepository{})
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}

	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	req := httptest.NewRequest(http.MethodGet, route.ApiScheduleEventsV1+"?from=2026-01-01&to=2027-01-31", nil)
	testContext.Request = req
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewScheduleController(scheduleSvc, userMock).GetScheduleEventsV1(testContext)

	require.Equal(t, http.StatusBadRequest, recorder.Code)
}
