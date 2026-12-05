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

func TestBranchController_CreateAndUpdate_Edges(t *testing.T) {
	admin := testAdminUserService()

	t.Run("create bind error", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPost, route.ApiBranchesV1, tJSONBody(map[string]any{"name": 1}), nil)
		NewBranchController(&mockBranchService{}, admin).CreateBranchV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("create service error", func(t *testing.T) {
		mock := &mockBranchService{
			createBranchV1Func: func(ctx context.Context, request model.PostBranchV1Request) (model.BranchV1Response, error) {
				return model.BranchV1Response{}, context.Canceled
			},
		}
		body := model.PostBranchV1Request{Name: "A", Address: "B"}
		ctx, rec := testGinAdminContext(http.MethodPost, route.ApiBranchesV1, tJSONBody(body), nil)
		NewBranchController(mock, admin).CreateBranchV1(ctx)
		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("update invalid id", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiBranchByIDV1, tJSONBody(model.PutBranchV1Request{Name: "A", Address: "B", ActivityStatus: "active"}), gin.Params{{Key: "id", Value: "x"}})
		NewBranchController(&mockBranchService{}, admin).UpdateBranchV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("update 404", func(t *testing.T) {
		mock := &mockBranchService{
			updateBranchV1Func: func(ctx context.Context, id int64, request model.PutBranchV1Request) (model.BranchV1Response, error) {
				return model.BranchV1Response{}, service.ErrBranchNotFound
			},
		}
		body := model.PutBranchV1Request{Name: "A", Address: "B", ActivityStatus: "active"}
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiBranchByIDV1, tJSONBody(body), gin.Params{{Key: "id", Value: "4"}})
		NewBranchController(mock, admin).UpdateBranchV1(ctx)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestCoachController_UpdateCoachV1_BindError(t *testing.T) {
	ctx, rec := testGinAdminContext(http.MethodPut, route.ApiCoachByIDV1, tJSONBody(map[string]any{"phone": 1}), gin.Params{{Key: "id", Value: "1"}})
	NewCoachController(&mockCoachService{}, testAdminUserService()).UpdateCoachV1(ctx)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestCoachController_GetCoachesV1_500(t *testing.T) {
	mock := &mockCoachService{
		getCoachesV1Func: func(ctx context.Context, query model.GetCoachesV1Query) (model.GetCoachesV1Response, error) {
			return model.GetCoachesV1Response{}, context.Canceled
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiCoachesV1, nil, nil)
	NewCoachController(mock, testAdminUserService()).GetCoachesV1(ctx)
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}
