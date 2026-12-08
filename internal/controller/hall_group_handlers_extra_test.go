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

func TestHallController_GetHallV1_Edges(t *testing.T) {
	admin := testAdminUserService()

	t.Run("invalid id", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiHallByIDV1, nil, gin.Params{{Key: "id", Value: "0"}})
		NewHallController(&mockHallService{}, admin).GetHallV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("not found", func(t *testing.T) {
		mock := &mockHallService{
			getHallV1Func: func(ctx context.Context, id int64) (model.HallV1Response, error) {
				return model.HallV1Response{}, service.ErrHallNotFound
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiHallByIDV1, nil, gin.Params{{Key: "id", Value: "3"}})
		NewHallController(mock, admin).GetHallV1(ctx)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestHallController_UpdateHallV1_Edges(t *testing.T) {
	admin := testAdminUserService()

	t.Run("invalid id", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiHallByIDV1, tJSONBody(model.PutHallV1Request{Name: "Z", ActivityStatus: "active"}), gin.Params{{Key: "id", Value: "x"}})
		NewHallController(&mockHallService{}, admin).UpdateHallV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("bind error", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiHallByIDV1, tJSONBody(map[string]any{"name": 1}), gin.Params{{Key: "id", Value: "1"}})
		NewHallController(&mockHallService{}, admin).UpdateHallV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("service error", func(t *testing.T) {
		mock := &mockHallService{
			updateHallV1Func: func(ctx context.Context, id int64, request model.PutHallV1Request) (model.HallV1Response, error) {
				return model.HallV1Response{}, context.Canceled
			},
		}
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiHallByIDV1, tJSONBody(model.PutHallV1Request{Name: "Z", ActivityStatus: "active"}), gin.Params{{Key: "id", Value: "1"}})
		NewHallController(mock, admin).UpdateHallV1(ctx)
		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestGroupController_UpdateGroupV1_NotFound(t *testing.T) {
	admin := testAdminUserService()
	mock := &mockGroupService{
		updateGroupV1Func: func(ctx context.Context, id int64, request model.PutGroupV1Request) (model.GroupV1Response, error) {
			return model.GroupV1Response{}, service.ErrGroupNotFound
		},
	}
	body := model.PutGroupV1Request{Name: "G", CoachIDs: []int64{1}, SpecializationID: 1, ActivityStatus: "active"}
	ctx, rec := testGinAdminContext(http.MethodPut, route.ApiGroupByIDV1, tJSONBody(body), gin.Params{{Key: "id", Value: "8"}})
	NewGroupController(mock, &mockPaymentService{}, admin).UpdateGroupV1(ctx)
	require.Equal(t, http.StatusNotFound, rec.Code)
}
