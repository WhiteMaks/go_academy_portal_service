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

func TestAthleteController_CancelLatestAthletePaymentV1_200(t *testing.T) {
	admin := testAdminUserService()
	pm := &mockPaymentService{
		cancelLatestAthletePaymentV1Func: func(ctx context.Context, athleteID int64) (model.CancelLatestAthletePaymentV1Response, error) {
			return model.CancelLatestAthletePaymentV1Response{
				AthleteID:         athleteID,
				SessionsRemaining: 12,
				Cancelled: model.CancelLatestAthletePaymentCancelledV1{
					PaymentID: 99, Kind: "adjustment", SessionsDelta: 12,
				},
			}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodPost, route.ApiAthleteCancelLatestPaymentV1, nil, gin.Params{{Key: "id", Value: "5"}})
	NewAthleteController(&mockAthleteService{}, pm, admin).CancelLatestAthletePaymentV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAthleteController_CancelLatestAthletePaymentV1_403(t *testing.T) {
	ctx, rec := testGinAdminContext(http.MethodPost, route.ApiAthleteCancelLatestPaymentV1, nil, gin.Params{{Key: "id", Value: "1"}})
	NewAthleteController(&mockAthleteService{}, &mockPaymentService{}, testForbiddenUserService()).CancelLatestAthletePaymentV1(ctx)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestAthleteController_CancelLatestAthletePaymentV1_404(t *testing.T) {
	pm := &mockPaymentService{
		cancelLatestAthletePaymentV1Func: func(ctx context.Context, athleteID int64) (model.CancelLatestAthletePaymentV1Response, error) {
			return model.CancelLatestAthletePaymentV1Response{}, service.ErrAthleteNotFound
		},
	}
	ctx, rec := testGinAdminContext(http.MethodPost, route.ApiAthleteCancelLatestPaymentV1, nil, gin.Params{{Key: "id", Value: "9"}})
	NewAthleteController(&mockAthleteService{}, pm, testAdminUserService()).CancelLatestAthletePaymentV1(ctx)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestAthleteController_CancelLatestAthletePaymentV1_409(t *testing.T) {
	pm := &mockPaymentService{
		cancelLatestAthletePaymentV1Func: func(ctx context.Context, athleteID int64) (model.CancelLatestAthletePaymentV1Response, error) {
			return model.CancelLatestAthletePaymentV1Response{}, service.ErrPaymentConflict
		},
	}
	ctx, rec := testGinAdminContext(http.MethodPost, route.ApiAthleteCancelLatestPaymentV1, nil, gin.Params{{Key: "id", Value: "9"}})
	NewAthleteController(&mockAthleteService{}, pm, testAdminUserService()).CancelLatestAthletePaymentV1(ctx)
	require.Equal(t, http.StatusConflict, rec.Code)
}
