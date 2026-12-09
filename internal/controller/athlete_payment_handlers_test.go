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

func TestAthleteController_BillingAndWallet_Edges(t *testing.T) {
	admin := testAdminUserService()

	t.Run("billing profile 404", func(t *testing.T) {
		pm := &mockPaymentService{
			getAthleteBillingProfileFunc: func(ctx context.Context, athleteID int64) (model.AthleteBillingProfileV1Response, error) {
				return model.AthleteBillingProfileV1Response{}, service.ErrAthleteNotFound
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAthleteBillingProfileV1, nil, gin.Params{{Key: "id", Value: "5"}})
		NewAthleteController(&mockAthleteService{}, pm, admin).GetAthleteBillingProfileV1(ctx)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("billing invalid athlete id", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAthleteBillingProfileV1, nil, gin.Params{{Key: "id", Value: "x"}})
		NewAthleteController(&mockAthleteService{}, &mockPaymentService{}, admin).GetAthleteBillingProfileV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("billing invalid athlete id", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAthleteBillingV1, nil, gin.Params{{Key: "id", Value: "x"}})
		NewAthleteController(&mockAthleteService{}, &mockPaymentService{}, admin).GetAthleteBillingV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("patch billing invalid json", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPatch, route.ApiAthleteBillingProfileV1, tJSONBody(map[string]any{"monthly_amount_cents": "bad"}), gin.Params{{Key: "id", Value: "1"}})
		NewAthleteController(&mockAthleteService{}, &mockPaymentService{}, admin).PatchAthleteBillingProfileV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("get athlete 500", func(t *testing.T) {
		am := &mockAthleteService{
			getAthleteV1Func: func(ctx context.Context, id int64) (model.AthleteV1Response, error) {
				return model.AthleteV1Response{}, context.Canceled
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAthletesV1+"/1", nil, gin.Params{{Key: "id", Value: "1"}})
		NewAthleteController(am, &mockPaymentService{}, admin).GetAthleteV1(ctx)
		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}
