package service

import (
	"context"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/stretchr/testify/require"
)

type mockPaymentRepository struct {
	overviewRows []database.GetPaymentsOverviewV1Row
}

func (m *mockPaymentRepository) GetPaymentsOverviewV1(ctx context.Context, params database.GetPaymentsOverviewV1Params) ([]database.GetPaymentsOverviewV1Row, error) {
	return m.overviewRows, nil
}

func (m *mockPaymentRepository) RecordPaymentV1(ctx context.Context, params database.RecordPaymentV1Params) (database.RecordPaymentV1Row, error) {
	return database.RecordPaymentV1Row{}, nil
}

func (m *mockPaymentRepository) GetAthleteBillingProfileV1(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error) {
	return database.GetAthleteBillingProfileV1Row{AthleteID: athleteID}, nil
}

func (m *mockPaymentRepository) UpsertAthleteBillingProfileV1(ctx context.Context, params database.UpsertAthleteBillingProfileV1Params) (database.UpsertAthleteBillingProfileV1Row, error) {
	return database.UpsertAthleteBillingProfileV1Row{AthleteID: params.PAthleteID}, nil
}

func (m *mockPaymentRepository) GetGroupPricingV1(ctx context.Context, groupID int64) (database.GetGroupPricingV1Row, error) {
	return database.GetGroupPricingV1Row{GroupID: groupID}, nil
}

func (m *mockPaymentRepository) SetGroupPricingV1(ctx context.Context, params database.SetGroupPricingV1Params) (database.SetGroupPricingV1Row, error) {
	return database.SetGroupPricingV1Row{GroupID: params.PGroupID}, nil
}

func (m *mockPaymentRepository) GetAthletePaymentAlertsV1(ctx context.Context, athleteIDs []int64) ([]database.GetAthletePaymentAlertsV1Row, error) {
	return nil, nil
}

func (m *mockPaymentRepository) GetAthleteWalletV1(ctx context.Context, params database.GetAthleteWalletV1Params) (database.GetAthleteWalletV1Row, error) {
	return database.GetAthleteWalletV1Row{AthleteID: params.PAthleteID}, nil
}

func (m *mockPaymentRepository) GetWalletLedgerTailV1(ctx context.Context, params database.GetWalletLedgerTailV1Params) ([]database.GetWalletLedgerTailV1Row, error) {
	return nil, nil
}

func (m *mockPaymentRepository) CountWalletLedgerEntriesV1(ctx context.Context, athleteID int64) (int64, error) {
	return 0, nil
}

func (m *mockPaymentRepository) ListActiveAthleteSubscriptionsV1(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error) {
	return nil, nil
}

func (m *mockPaymentRepository) ListAthleteMemberGroupsV1(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error) {
	return nil, nil
}

func TestPaymentService_GetPaymentsOverviewV1_Segments(t *testing.T) {
	svc := NewPaymentService(&mockPaymentRepository{overviewRows: []database.GetPaymentsOverviewV1Row{
		{Segment: "negative_balance", AthleteID: 1, BillingMode: database.RootBillingModeMonthly},
		{Segment: "subscription_expiring", AthleteID: 2, BillingMode: database.RootBillingModeMonthly},
		{Segment: "no_coverage", AthleteID: 3, BillingMode: database.RootBillingModeMonthly},
	}})
	resp, err := svc.GetPaymentsOverviewV1(context.Background(), model.GetPaymentsOverviewV1Query{})
	require.NoError(t, err)
	require.Len(t, resp.NegativeBalance, 1)
	require.Len(t, resp.SubscriptionExpiring, 1)
	require.Len(t, resp.NoCoverage, 1)
}

func TestPaymentService_RecordPaymentV1_Validation(t *testing.T) {
	svc := NewPaymentService(&mockPaymentRepository{})
	_, err := svc.RecordPaymentV1(context.Background(), model.PostPaymentRecordV1Request{
		AthleteID: 1, Kind: "monthly", AmountCents: 100, Method: "",
	})
	require.ErrorIs(t, err, ErrPaymentValidation)
}
