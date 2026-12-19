package controller

import (
	"context"
	"net/http"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/route"
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestBranchController_GetBranchV1_404_SmokePath(t *testing.T) {
	branchMock := &mockBranchService{
		getBranchV1Func: func(ctx context.Context, id int64) (model.BranchV1Response, error) {
			return model.BranchV1Response{}, service.ErrBranchNotFound
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiBranchesV1+"/77", nil, gin.Params{{Key: "id", Value: "77"}})
	NewBranchController(branchMock, testAdminUserService()).GetBranchV1(ctx)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestBranchController_UpdateBranchV1_409(t *testing.T) {
	branchMock := &mockBranchService{
		updateBranchV1Func: func(ctx context.Context, id int64, request model.PutBranchV1Request) (model.BranchV1Response, error) {
			return model.BranchV1Response{}, service.ErrBranchNameConflict
		},
	}
	req := model.PutBranchV1Request{Name: "Дубль", Address: "Адрес", ActivityStatus: "active"}
	ctx, rec := testGinAdminContext(http.MethodPut, route.ApiBranchesV1+"/1", tJSONBody(req), gin.Params{{Key: "id", Value: "1"}})
	NewBranchController(branchMock, testAdminUserService()).UpdateBranchV1(ctx)
	require.Equal(t, http.StatusConflict, rec.Code)
}

func TestHallController_GetHallV1_404(t *testing.T) {
	hallMock := &mockHallService{
		getHallV1Func: func(ctx context.Context, id int64) (model.HallV1Response, error) {
			return model.HallV1Response{}, service.ErrHallNotFound
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, "/api/halls/v1/55", nil, gin.Params{{Key: "id", Value: "55"}})
	NewHallController(hallMock, testAdminUserService()).GetHallV1(ctx)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestGroupController_GetGroupV1_404(t *testing.T) {
	groupMock := &mockGroupService{
		getGroupV1Func: func(ctx context.Context, id int64) (model.GroupV1Response, error) {
			return model.GroupV1Response{}, service.ErrGroupNotFound
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupsV1+"/10", nil, gin.Params{{Key: "id", Value: "10"}})
	NewGroupController(groupMock, &mockPaymentService{}, testAdminUserService()).GetGroupV1(ctx)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestGroupController_GetGroupV1_400_invalidID(t *testing.T) {
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiGroupsV1+"/abc", nil, gin.Params{{Key: "id", Value: "abc"}})
	NewGroupController(&mockGroupService{}, &mockPaymentService{}, testAdminUserService()).GetGroupV1(ctx)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestSpecializationController_GetSpecializationV1_404_SmokePath(t *testing.T) {
	specMock := &mockSpecializationService{
		getSpecializationV1Func: func(ctx context.Context, id int64) (model.SpecializationV1Response, error) {
			return model.SpecializationV1Response{}, service.ErrSpecializationNotFound
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiSpecializationsV1+"/4", nil, gin.Params{{Key: "id", Value: "4"}})
	NewSpecializationController(specMock, testAdminUserService()).GetSpecializationV1(ctx)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestAthleteController_GetAthleteBillingV1_404(t *testing.T) {
	paymentMock := &mockPaymentService{
		getAthleteBillingV1Func: func(ctx context.Context, athleteID int64, query model.GetAthleteBillingV1Query) (model.GetAthleteBillingV1Response, error) {
			return model.GetAthleteBillingV1Response{}, service.ErrAthleteNotFound
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAthleteBillingV1, nil, gin.Params{{Key: "id", Value: "2"}})
	NewAthleteController(&mockAthleteService{}, paymentMock, testAdminUserService()).GetAthleteBillingV1(ctx)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestScheduleController_GetScheduleEventsV1_500_serviceError(t *testing.T) {
	scheduleMock := &mockScheduleService{
		getScheduleEventsV1Func: func(ctx context.Context, query model.GetScheduleEventsV1Query) (model.GetScheduleEventsV1Response, error) {
			return model.GetScheduleEventsV1Response{}, context.Canceled
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiScheduleEventsV1+"?from=2026-11-24&to=2026-11-30", nil, nil)
	NewScheduleController(scheduleMock, testAdminUserService()).GetScheduleEventsV1(ctx)
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}
