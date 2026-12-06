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

func TestHallController_GetBranchHallsV1_InvalidBranchAndQuery(t *testing.T) {
	admin := testAdminUserService()
	ctx, rec := testGinAdminContext(http.MethodGet, "/api/branches/v1/0/halls/v1", nil, gin.Params{{Key: "id", Value: "0"}})
	NewHallController(&mockHallService{}, admin).GetBranchHallsV1(ctx)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	ctx, rec = testGinAdminContext(http.MethodGet, "/api/branches/v1/1/halls/v1?limit=999", nil, gin.Params{{Key: "id", Value: "1"}})
	ctx.Request.URL.RawQuery = "limit=999"
	NewHallController(&mockHallService{}, admin).GetBranchHallsV1(ctx)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHallController_CreateHallV1_400_inactiveBranch(t *testing.T) {
	mock := &mockHallService{
		createHallV1Func: func(ctx context.Context, request model.PostHallV1Request) (model.HallV1Response, error) {
			return model.HallV1Response{}, service.ErrHallCannotActivateInactiveBranch
		},
	}
	ctx, rec := testGinAdminContext(http.MethodPost, route.ApiHallV1, tJSONBody(model.PostHallV1Request{BranchID: 1, Name: "Z"}), nil)
	NewHallController(mock, testAdminUserService()).CreateHallV1(ctx)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestBranchController_GetBranchesV1_400And500(t *testing.T) {
	admin := testAdminUserService()
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiBranchesV1+"?limit=100", nil, nil)
	ctx.Request.URL.RawQuery = "limit=100"
	NewBranchController(&mockBranchService{}, admin).GetBranchesV1(ctx)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	mock := &mockBranchService{
		getBranchesV1Func: func(ctx context.Context, query model.GetBranchesV1Query) (model.GetBranchesV1Response, error) {
			return model.GetBranchesV1Response{}, context.Canceled
		},
	}
	ctx, rec = testGinAdminContext(http.MethodGet, route.ApiBranchesV1, nil, nil)
	NewBranchController(mock, admin).GetBranchesV1(ctx)
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestPaymentController_GetPaymentsOverviewV1_400_bind(t *testing.T) {
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiPaymentsOverviewV1+"?billing_mode=invalid_mode_xyz", nil, nil)
	ctx.Request.URL.RawQuery = "billing_mode=invalid_mode_xyz"
	NewPaymentController(&mockPaymentService{}, testAdminUserService()).GetPaymentsOverviewV1(ctx)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
