package controller

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/route"
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAthleteController_GetAthleteLinkedPeerCandidatesV1_200(t *testing.T) {
	athleteMock := &mockAthleteService{
		getAthleteLinkedPeerCandidatesV1Func: func(ctx context.Context, athleteID int64, query model.GetAthleteLinkedPeerCandidatesV1Query) (model.GetAthletesV1Response, error) {
			require.Equal(t, int64(3), athleteID)
			return model.GetAthletesV1Response{Athletes: []model.AthleteV1Response{{ID: 9}}, Total: 1, Limit: 5, Offset: 0}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAthleteLinkedPeerCandidatesV1, nil, gin.Params{{Key: "id", Value: "3"}})
	NewAthleteController(athleteMock, &mockPaymentService{}, testAdminUserService()).GetAthleteLinkedPeerCandidatesV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAthleteController_GetAthleteLinkedPeersV1_200(t *testing.T) {
	athleteMock := &mockAthleteService{
		getAthleteLinkedPeersV1Func: func(ctx context.Context, athleteID int64) (model.GetAthleteLinkedPeersV1Response, error) {
			require.Equal(t, int64(3), athleteID)
			return model.GetAthleteLinkedPeersV1Response{
				LinkedAthletes: []model.LinkedAthleteV1Response{
					{ID: 5, FullName: "Иванов Иван", ActivityStatus: "active"},
				},
			}, nil
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiAthleteLinkedAthletesV1, nil, gin.Params{{Key: "id", Value: "3"}})
	NewAthleteController(athleteMock, &mockPaymentService{}, testAdminUserService()).GetAthleteLinkedPeersV1(ctx)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAthleteController_LinkAthletePeerV1_400_self(t *testing.T) {
	athleteMock := &mockAthleteService{
		linkAthletePeerV1Func: func(ctx context.Context, athleteID int64, request model.PostAthleteLinkedPeerV1Request) error {
			return service.ErrAthleteLinkedSelf
		},
	}
	body := model.PostAthleteLinkedPeerV1Request{LinkedAthleteID: 1}
	ctx, rec := testGinAdminContext(http.MethodPost, route.ApiAthleteLinkedAthletesV1, tJSONBody(body), gin.Params{{Key: "id", Value: "1"}})
	NewAthleteController(athleteMock, &mockPaymentService{}, testAdminUserService()).LinkAthletePeerV1(ctx)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAthleteController_UnlinkAthletePeerV1_404(t *testing.T) {
	athleteMock := &mockAthleteService{
		unlinkAthletePeerV1Func: func(ctx context.Context, athleteID, linkedAthleteID int64) error {
			return service.ErrAthleteLinkedPeerNotFound
		},
	}
	ctx, rec := testGinAdminContext(http.MethodDelete, route.ApiAthleteLinkedAthleteByPeerV1, nil, gin.Params{
		{Key: "id", Value: "1"},
		{Key: "linkedId", Value: "9"},
	})
	NewAthleteController(athleteMock, &mockPaymentService{}, testAdminUserService()).UnlinkAthletePeerV1(ctx)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestAthleteController_LinkAthletePeerV1_403(t *testing.T) {
	ctx, rec := testGinAdminContext(http.MethodPost, route.ApiAthleteLinkedAthletesV1, tJSONBody(model.PostAthleteLinkedPeerV1Request{LinkedAthleteID: 2}), gin.Params{{Key: "id", Value: "1"}})
	NewAthleteController(&mockAthleteService{}, &mockPaymentService{}, testForbiddenUserService()).LinkAthletePeerV1(ctx)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestAthleteController_LinkAthletePeerV1_bindError(t *testing.T) {
	ctx, rec := testGinAdminContext(http.MethodPost, route.ApiAthleteLinkedAthletesV1, tJSONBody(map[string]any{}), gin.Params{{Key: "id", Value: "1"}})
	NewAthleteController(&mockAthleteService{}, &mockPaymentService{}, testAdminUserService()).LinkAthletePeerV1(ctx)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestAthleteController_LinkAthletePeerV1_500_unexpected(t *testing.T) {
	athleteMock := &mockAthleteService{
		linkAthletePeerV1Func: func(ctx context.Context, athleteID int64, request model.PostAthleteLinkedPeerV1Request) error {
			return errors.New("db down")
		},
	}
	ctx, rec := testGinAdminContext(http.MethodPost, route.ApiAthleteLinkedAthletesV1, tJSONBody(model.PostAthleteLinkedPeerV1Request{LinkedAthleteID: 2}), gin.Params{{Key: "id", Value: "1"}})
	NewAthleteController(athleteMock, &mockPaymentService{}, testAdminUserService()).LinkAthletePeerV1(ctx)
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}
