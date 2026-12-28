package repository

import (
	"context"
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/stretchr/testify/require"
)

func (m *mockStore) GetAthleteBillingV1(ctx context.Context, athleteID int64) (database.GetAthleteBillingV1Row, error) {
	if m.getAthleteBillingV1Func != nil {
		return m.getAthleteBillingV1Func(ctx, athleteID)
	}
	return database.GetAthleteBillingV1Row{}, nil
}

func (m *mockStore) ListAthletePaymentRecordsTailV1(ctx context.Context, params database.ListAthletePaymentRecordsTailV1Params) ([]database.ListAthletePaymentRecordsTailV1Row, error) {
	if m.listAthletePaymentRecordsTailV1Func != nil {
		return m.listAthletePaymentRecordsTailV1Func(ctx, params)
	}
	return nil, nil
}

func (m *mockStore) CancelLatestAthletePaymentV1(ctx context.Context, athleteID int64) (database.CancelLatestAthletePaymentV1Row, error) {
	return database.CancelLatestAthletePaymentV1Row{AthleteID: athleteID}, nil
}

func TestPaymentRepository_BillingDelegates(t *testing.T) {
	mock := &mockStore{
		getAthleteBillingV1Func: func(ctx context.Context, athleteID int64) (database.GetAthleteBillingV1Row, error) {
			require.Equal(t, int64(7), athleteID)
			return database.GetAthleteBillingV1Row{AthleteID: 7, SessionsRemaining: 12}, nil
		},
	}
	repo := NewPaymentRepository(mock)
	billing, err := repo.GetAthleteBillingV1(context.Background(), 7)
	require.NoError(t, err)
	require.Equal(t, int32(12), billing.SessionsRemaining)
}
