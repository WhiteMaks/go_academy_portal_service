package controller

import (
	"bytes"
	"context"
	"encoding/json"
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

func TestPaymentController_PostPaymentRecordV1_400_missingMethod(t *testing.T) {
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}
	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = httptest.NewRequest(http.MethodPost, route.ApiPaymentRecordsV1, bytes.NewBufferString(`{
		"athlete_id": 1,
		"kind": "monthly",
		"amount_cents": 100,
		"paid_at": "2026-11-30"
	}`))
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewPaymentController(&mockPaymentService{}, userMock).PostPaymentRecordV1(testContext)
	require.Equal(t, http.StatusBadRequest, recorder.Code)
}

func TestPaymentController_PostPaymentRecordV1_201(t *testing.T) {
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}
	paymentMock := &mockPaymentService{
		recordPaymentV1Func: func(ctx context.Context, request model.PostPaymentRecordV1Request) (model.PaymentRecordV1Response, error) {
			require.Equal(t, "cash", request.Method)
			return model.PaymentRecordV1Response{ID: 10, AthleteID: 1, Method: "cash", Kind: "monthly"}, nil
		},
	}
	body := `{"athlete_id":1,"kind":"monthly","amount_cents":500000,"paid_at":"2026-11-30","method":"cash"}`
	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = httptest.NewRequest(http.MethodPost, route.ApiPaymentRecordsV1, bytes.NewBufferString(body))
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewPaymentController(paymentMock, userMock).PostPaymentRecordV1(testContext)
	require.Equal(t, http.StatusCreated, recorder.Code)
}

func TestPaymentController_GetPaymentsOverviewV1_200(t *testing.T) {
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}
	paymentMock := &mockPaymentService{
		getPaymentsOverviewV1Func: func(ctx context.Context, query model.GetPaymentsOverviewV1Query) (model.GetPaymentsOverviewV1Response, error) {
			return model.GetPaymentsOverviewV1Response{
				NegativeBalance: []model.PaymentOverviewAthleteV1{{AthleteID: 1}},
			}, nil
		},
	}
	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = httptest.NewRequest(http.MethodGet, route.ApiPaymentsOverviewV1, nil)
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewPaymentController(paymentMock, userMock).GetPaymentsOverviewV1(testContext)
	require.Equal(t, http.StatusOK, recorder.Code)

	var resp model.GetPaymentsOverviewV1Response
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &resp))
	require.Len(t, resp.NegativeBalance, 1)
}

func TestPaymentController_PostPaymentRecordV1_403(t *testing.T) {
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return false
		},
	}
	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = httptest.NewRequest(http.MethodPost, route.ApiPaymentRecordsV1, bytes.NewBufferString(`{}`))
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewPaymentController(&mockPaymentService{}, userMock).PostPaymentRecordV1(testContext)
	require.Equal(t, http.StatusForbidden, recorder.Code)
}

func TestPaymentController_PostPaymentRecordV1_404(t *testing.T) {
	userMock := &mockUserService{
		hasAccessFunc: func(ctx context.Context, payload *util.Payload, roles []database.RootUserRole) bool {
			return true
		},
	}
	paymentMock := &mockPaymentService{
		recordPaymentV1Func: func(ctx context.Context, request model.PostPaymentRecordV1Request) (model.PaymentRecordV1Response, error) {
			return model.PaymentRecordV1Response{}, service.ErrAthleteNotFound
		},
	}
	body := `{"athlete_id":1,"kind":"monthly","amount_cents":100,"paid_at":"2026-11-30","method":"cash"}`
	recorder := httptest.NewRecorder()
	testContext, _ := gin.CreateTestContext(recorder)
	testContext.Request = httptest.NewRequest(http.MethodPost, route.ApiPaymentRecordsV1, bytes.NewBufferString(body))
	testContext.Set(middleware.AuthorizationPayload, util.NewTokenPayload("admin", string(database.RootUserRoleAdmin), time.Minute))

	NewPaymentController(paymentMock, userMock).PostPaymentRecordV1(testContext)
	require.Equal(t, http.StatusNotFound, recorder.Code)
}
