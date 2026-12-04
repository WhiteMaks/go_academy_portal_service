package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestPaymentService_GetGroupPricingV1_NotFound(t *testing.T) {
	svc := NewPaymentService(&mockPaymentRepository{
		getGroupPricingV1Func: func(ctx context.Context, groupID int64) (database.GetGroupPricingV1Row, error) {
			return database.GetGroupPricingV1Row{}, &pq.Error{Code: database.PgErrNoDataFound}
		},
	})
	_, err := svc.GetGroupPricingV1(context.Background(), 1)
	require.ErrorIs(t, err, ErrPaymentNotFound)
}

func TestPaymentService_PutGroupPricingV1_WithEffectiveFrom(t *testing.T) {
	effective := model.DateOnly{Time: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)}
	svc := NewPaymentService(&mockPaymentRepository{
		setGroupPricingV1Func: func(ctx context.Context, params database.SetGroupPricingV1Params) (database.SetGroupPricingV1Row, error) {
			require.True(t, params.PEffectiveFrom.Valid)
			return database.SetGroupPricingV1Row{GroupID: 2, MonthlyDefaultCents: 100}, nil
		},
	})
	resp, err := svc.PutGroupPricingV1(context.Background(), 2, model.PutGroupPricingV1Request{
		MonthlyDefaultCents: 100, SessionDefaultCents: 50, EffectiveFrom: &effective,
	})
	require.NoError(t, err)
	require.Equal(t, int64(100), resp.MonthlyDefaultCents)
}

func TestPaymentService_GetAthleteBillingProfileV1_EnrichError(t *testing.T) {
	svc := NewPaymentService(&mockPaymentRepository{
		getAthleteBillingProfileV1Func: func(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error) {
			return database.GetAthleteBillingProfileV1Row{AthleteID: athleteID, BillingMode: database.RootBillingModeMonthly}, nil
		},
		listAthleteMemberGroupsV1Func: func(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error) {
			return nil, context.Canceled
		},
	})
	_, err := svc.GetAthleteBillingProfileV1(context.Background(), 1)
	require.Error(t, err)
}

func TestAthleteService_GetAthleteV1_NotFound(t *testing.T) {
	mock := &mockAthleteRepository{
		getAthleteV1Func: func(ctx context.Context, id int64) (database.RootAthlete, error) {
			return database.RootAthlete{}, &pq.Error{Code: database.PgErrNoDataFound}
		},
	}
	_, err := NewAthleteService(mock).GetAthleteV1(context.Background(), 404)
	require.ErrorIs(t, err, ErrAthleteNotFound)
}

func TestBranchService_GetBranchesV1_WithSearch(t *testing.T) {
	mock := &mockBranchRepository{
		getBranchesV1Func: func(ctx context.Context, params database.GetBranchesV1Params) ([]database.GetBranchesV1Row, error) {
			require.True(t, params.PQ.Valid)
			return nil, nil
		},
		countBranchesV1Func: func(ctx context.Context, pQ sql.NullString) (int64, error) { return 0, nil },
	}
	_, err := NewBranchService(mock).GetBranchesV1(context.Background(), model.GetBranchesV1Query{Q: "центр"})
	require.NoError(t, err)
}
