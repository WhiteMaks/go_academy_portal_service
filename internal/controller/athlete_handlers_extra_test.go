package controller

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/route"
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAthleteController_ListUpdate_Edges(t *testing.T) {
	admin := testAdminUserService()

	t.Run("list service error", func(t *testing.T) {
		am := &mockAthleteService{
			getAthletesV1Func: func(ctx context.Context, query model.GetAthletesV1Query) (model.GetAthletesV1Response, error) {
				return model.GetAthletesV1Response{}, context.Canceled
			},
		}
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAthletesV1, nil, nil)
		NewAthleteController(am, &mockPaymentService{}, admin).GetAthletesV1(ctx)
		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("list bind validation", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAthletesV1, nil, nil)
		ctx.Request.URL.RawQuery = "offset=-1"
		NewAthleteController(&mockAthleteService{}, &mockPaymentService{}, admin).GetAthletesV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("update invalid id", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiAthleteByIDV1, tJSONBody(model.PutAthleteV1Request{}), gin.Params{{Key: "id", Value: "bad"}})
		NewAthleteController(&mockAthleteService{}, &mockPaymentService{}, admin).UpdateAthleteV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("billing bind error", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAthleteBillingV1, nil, gin.Params{{Key: "id", Value: "1"}})
		ctx.Request.URL.RawQuery = "payment_limit=-1"
		NewAthleteController(&mockAthleteService{}, &mockPaymentService{}, admin).GetAthleteBillingV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("update bind error", func(t *testing.T) {
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiAthleteByIDV1, tJSONBody(map[string]any{"phone": 1}), gin.Params{{Key: "id", Value: "1"}})
		NewAthleteController(&mockAthleteService{}, &mockPaymentService{}, admin).UpdateAthleteV1(ctx)
		require.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("update 404", func(t *testing.T) {
		am := &mockAthleteService{
			updateAthleteV1Func: func(ctx context.Context, id int64, request model.PutAthleteV1Request) (model.AthleteV1Response, error) {
				return model.AthleteV1Response{}, service.ErrAthleteNotFound
			},
		}
		body := model.PutAthleteV1Request{
			LastName: "A", FirstName: "B", Phone: model.AthletePhone("+79001234567"), ActivityStatus: "active",
			BirthDate: model.DateOnly{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
		}
		ctx, rec := testGinAdminContext(http.MethodPut, route.ApiAthleteByIDV1, tJSONBody(body), gin.Params{{Key: "id", Value: "1"}})
		NewAthleteController(am, &mockPaymentService{}, admin).UpdateAthleteV1(ctx)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}
