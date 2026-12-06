package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) GetGroupPricingV1(ctx context.Context, groupID int64) (database.GetGroupPricingV1Row, error) {
	if m.getGroupPricingV1Func != nil {
		return m.getGroupPricingV1Func(ctx, groupID)
	}
	return database.GetGroupPricingV1Row{}, nil
}

func (m *mockStore) RecordPaymentV1(ctx context.Context, params database.RecordPaymentV1Params) (database.RecordPaymentV1Row, error) {
	if m.recordPaymentV1Func != nil {
		return m.recordPaymentV1Func(ctx, params)
	}
	return database.RecordPaymentV1Row{}, nil
}

func TestPaymentRepository_Delegates(t *testing.T) {
	errDB := errors.New("db")

	mock := &mockStore{
		getGroupPricingV1Func: func(ctx context.Context, groupID int64) (database.GetGroupPricingV1Row, error) {
			return database.GetGroupPricingV1Row{GroupID: groupID, MonthlyDefaultCents: 1000}, nil
		},
		recordPaymentV1Func: func(ctx context.Context, params database.RecordPaymentV1Params) (database.RecordPaymentV1Row, error) {
			return database.RecordPaymentV1Row{}, errDB
		},
	}
	repo := NewPaymentRepository(mock)

	row, err := repo.GetGroupPricingV1(context.Background(), 5)
	require.NoError(t, err)
	require.Equal(t, int64(1000), row.MonthlyDefaultCents)

	_, err = repo.RecordPaymentV1(context.Background(), database.RecordPaymentV1Params{})
	require.ErrorIs(t, err, errDB)
}

func (m *mockStore) GetAthleteBillingProfileV1(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error) {
	if m.getAthleteBillingProfileV1Func != nil {
		return m.getAthleteBillingProfileV1Func(ctx, athleteID)
	}
	return database.GetAthleteBillingProfileV1Row{}, nil
}

func (m *mockStore) ListAthleteMemberGroupsV1(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error) {
	if m.listAthleteMemberGroupsV1Func != nil {
		return m.listAthleteMemberGroupsV1Func(ctx, athleteID)
	}
	return nil, nil
}

func (m *mockStore) GetAthleteWalletV1(ctx context.Context, params database.GetAthleteWalletV1Params) (database.GetAthleteWalletV1Row, error) {
	if m.getAthleteWalletV1Func != nil {
		return m.getAthleteWalletV1Func(ctx, params)
	}
	return database.GetAthleteWalletV1Row{}, nil
}

func TestPaymentRepository_BillingAndWallet_Delegates(t *testing.T) {
	mock := &mockStore{
		getAthleteBillingProfileV1Func: func(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error) {
			return database.GetAthleteBillingProfileV1Row{AthleteID: athleteID}, nil
		},
		listAthleteMemberGroupsV1Func: func(ctx context.Context, athleteID int64) ([]database.ListAthleteMemberGroupsV1Row, error) {
			return []database.ListAthleteMemberGroupsV1Row{{ID: 2, Name: "G"}}, nil
		},
		getAthleteWalletV1Func: func(ctx context.Context, params database.GetAthleteWalletV1Params) (database.GetAthleteWalletV1Row, error) {
			require.Equal(t, int64(7), params.PAthleteID)
			return database.GetAthleteWalletV1Row{AthleteID: 7, BalanceCents: 50}, nil
		},
	}
	repo := NewPaymentRepository(mock)
	prof, err := repo.GetAthleteBillingProfileV1(context.Background(), 3)
	require.NoError(t, err)
	require.Equal(t, int64(3), prof.AthleteID)

	groups, err := repo.ListAthleteMemberGroupsV1(context.Background(), 3)
	require.NoError(t, err)
	require.Len(t, groups, 1)

	wallet, err := repo.GetAthleteWalletV1(context.Background(), database.GetAthleteWalletV1Params{PAthleteID: 7})
	require.NoError(t, err)
	require.Equal(t, int64(50), wallet.BalanceCents)
}
