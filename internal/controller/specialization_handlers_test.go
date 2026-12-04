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

func TestSpecializationController_ListAndGet_Edges(t *testing.T) {
	admin := testAdminUserService()

	t.Run("list 500", func(t *testing.T) {
		mock := &mockSpecializationService{
			getSpecializationsV1Func: func(ctx context.Context, query model.GetSpecializationsV1Query) (model.GetSpecializationsV1Response, error) {
				return model.GetSpecializationsV1Response{}, context.Canceled
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiSpecializationsV1, nil, nil)
		NewSpecializationController(mock, admin).GetSpecializationsV1(ctx)
		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("get invalid id", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiSpecializationByIDV1, nil, gin.Params{{Key: "id", Value: "0"}})
		NewSpecializationController(&mockSpecializationService{}, admin).GetSpecializationV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("create bind error", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPost, route.ApiSpecializationsV1, tJSONBody(map[string]any{"name": 1}), nil)
		NewSpecializationController(&mockSpecializationService{}, admin).CreateSpecializationV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("get 404", func(t *testing.T) {
		mock := &mockSpecializationService{
			getSpecializationV1Func: func(ctx context.Context, id int64) (model.SpecializationV1Response, error) {
				return model.SpecializationV1Response{}, service.ErrSpecializationNotFound
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiSpecializationByIDV1, nil, gin.Params{{Key: "id", Value: "9"}})
		NewSpecializationController(mock, admin).GetSpecializationV1(ctx)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}
