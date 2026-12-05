package controller

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/WhiteMaks/go_academy_portal_service/internal/route"
	"github.com/WhiteMaks/go_academy_portal_service/internal/service"
	"github.com/stretchr/testify/require"
)

func TestPaymentController_RecordPayment_500(t *testing.T) {
	mock := &mockPaymentService{
		recordPaymentV1Func: func(ctx context.Context, request model.PostPaymentRecordV1Request) (model.PaymentRecordV1Response, error) {
			return model.PaymentRecordV1Response{}, context.Canceled
		},
	}
	body := model.PostPaymentRecordV1Request{
		AthleteID: 1, Kind: "monthly", AmountCents: 100,
		PaidAt: model.DateOnly{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		Method: "cash",
	}
	ctx, rec := testGinAdminContext(http.MethodPost, route.ApiPaymentRecordsV1, tJSONBody(body), nil)
	NewPaymentController(mock, testAdminUserService()).PostPaymentRecordV1(ctx)
	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestPaymentController_GetPaymentsOverview_500(t *testing.T) {
	mock := &mockPaymentService{
		getPaymentsOverviewV1Func: func(ctx context.Context, query model.GetPaymentsOverviewV1Query) (model.GetPaymentsOverviewV1Response, error) {
			return model.GetPaymentsOverviewV1Response{}, service.ErrPaymentNotFound
		},
	}
	ctx, rec := testGinAdminContext(http.MethodGet, route.ApiPaymentsOverviewV1, nil, nil)
	NewPaymentController(mock, testAdminUserService()).GetPaymentsOverviewV1(ctx)
	require.Equal(t, http.StatusNotFound, rec.Code)
}
