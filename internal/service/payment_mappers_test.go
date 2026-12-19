package service

import (
	"context"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/autogenerate/database"
	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/stretchr/testify/require"
)

func TestPaymentMappers_RichOverviewRow(t *testing.T) {
	svc := NewPaymentService(&mockPaymentRepository{overviewRows: []database.GetPaymentsOverviewV1Row{{
		Segment: "sessions_low", AthleteID: 1,
		LastName: "A", FirstName: "B", Patronymic: "C",
		PricingGroupID: 5, PricingGroupName: "Judo",
		BillingMode:              database.RootBillingModeMonthly,
		SessionsRemaining:        2,
		ActiveBatchesCount:       1,
		TrainingAccessWhenInDebt: database.RootTrainingAccessWhenInDebtDeny,
	}}})
	resp, err := svc.GetPaymentsOverviewV1(context.Background(), model.GetPaymentsOverviewV1Query{})
	require.NoError(t, err)
	item := resp.SessionsLow[0]
	require.NotNil(t, item.Patronymic)
	require.NotNil(t, item.PricingGroupID)
	require.Equal(t, int32(2), item.SessionsRemaining)
}

func TestPaymentMappers_BillingSubscriptions(t *testing.T) {
	now := time.Now().UTC()
	validFrom := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	svc := NewPaymentService(&mockPaymentRepository{
		getAthleteBillingV1Func: func(ctx context.Context, athleteID int64) (database.GetAthleteBillingV1Row, error) {
			return database.GetAthleteBillingV1Row{AthleteID: 1, SessionsRemaining: 4}, nil
		},
		listAthletePaymentRecordsTailV1Func: func(ctx context.Context, params database.ListAthletePaymentRecordsTailV1Params) ([]database.ListAthletePaymentRecordsTailV1Row, error) {
			return []database.ListAthletePaymentRecordsTailV1Row{{
				ID: 10, Kind: database.RootPaymentKindMonthly, AmountCents: 500,
				PaidAt: now, Method: database.RootPaymentMethodCash, Note: "paid", CreatedAt: now,
			}}, nil
		},
		listActiveAthleteSubscriptionsFunc: func(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error) {
			return []database.ListActiveAthleteSubscriptionsV1Row{{
				ID: 2, SubscriptionType: database.RootAthleteSubscriptionTypeMonthly,
				Status:        database.RootAthleteSubscriptionStatusActive,
				ValidFrom:     validFrom,
				SessionsTotal: 10, SessionsRemaining: 4, PaymentRecordID: 7,
				CreatedAt: now, UpdatedAt: now,
			}}, nil
		},
	})
	resp, err := svc.GetAthleteBillingV1(context.Background(), 1, model.GetAthleteBillingV1Query{PaymentLimit: 5})
	require.NoError(t, err)
	require.Len(t, resp.PaymentRecords, 1)
	require.NotNil(t, resp.Subscriptions[0].SessionsRemaining)
}

func TestPaymentMappers_RecordPaymentAndBillingProfile(t *testing.T) {
	paidAt := model.DateOnly{Time: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)}
	note := "n"
	months := int32(2)
	svc := NewPaymentService(&mockPaymentRepository{
		recordPaymentV1Func: func(ctx context.Context, params database.RecordPaymentV1Params) (database.RecordPaymentV1Row, error) {
			return database.RecordPaymentV1Row{
				ID: 1, AthleteID: 1, Kind: database.RootPaymentKindMonthly, AmountCents: 1000,
				PaidAt: paidAt.Time, Method: database.RootPaymentMethodCard, MonthsCount: 2, Note: "n",
				SessionsRemainingAfter: 24, SubscriptionID: 9, CreatedAt: time.Now().UTC(),
			}, nil
		},
	})
	rec, err := svc.RecordPaymentV1(context.Background(), model.PostPaymentRecordV1Request{
		AthleteID: 1, Kind: "monthly", AmountCents: 1000, Method: "card", PaidAt: paidAt, MonthsCount: &months, Note: &note,
	})
	require.NoError(t, err)
	require.NotNil(t, rec.MonthsCount)
	require.NotNil(t, rec.SubscriptionID)

	svc2 := NewPaymentService(&mockPaymentRepository{
		getAthleteBillingProfileV1Func: func(ctx context.Context, athleteID int64) (database.GetAthleteBillingProfileV1Row, error) {
			return database.GetAthleteBillingProfileV1Row{
				AthleteID: 1, BillingMode: database.RootBillingModeMonthly,
				PricingGroupID: 2, MonthlyAmountCents: 3000, SessionAmountCents: 500,
				GroupPriceMultiplier: "1.25", UpdatedAt: time.Now().UTC(),
			}, nil
		},
	})
	prof, err := svc2.GetAthleteBillingProfileV1(context.Background(), 1)
	require.NoError(t, err)
	require.NotNil(t, prof.PricingGroupID)
	require.NotNil(t, prof.GroupPriceMultiplier)
}

func TestPaymentMappers_BillingActivityPaymentAndSessionDebit(t *testing.T) {
	now := time.Now().UTC()
	paidAt := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	sessionDate := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)
	svc := NewPaymentService(&mockPaymentRepository{
		getAthleteBillingV1Func: func(ctx context.Context, athleteID int64) (database.GetAthleteBillingV1Row, error) {
			return database.GetAthleteBillingV1Row{AthleteID: 7, SessionsRemaining: 3}, nil
		},
		listAthletePaymentRecordsTailV1Func: func(ctx context.Context, params database.ListAthletePaymentRecordsTailV1Params) ([]database.ListAthletePaymentRecordsTailV1Row, error) {
			return nil, nil
		},
		listActiveAthleteSubscriptionsFunc: func(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error) {
			return nil, nil
		},
		listAthleteBillingTimelineV1Func: func(ctx context.Context, params database.ListAthleteBillingTimelineV1Params) ([]database.ListAthleteBillingTimelineV1Row, error) {
			return []database.ListAthleteBillingTimelineV1Row{
				{
					OccurredAt: now, EntryType: "payment",
					PaymentID: 100, PaymentKind: "monthly", AmountCents: 50000,
					PaidAt: paidAt, Method: "cash", MonthsCount: 1, SessionsCount: 12,
					Note: "oplata",
				},
				{
					OccurredAt: now.Add(time.Minute), EntryType: "session_debit",
					ChargeID: 200, GroupID: 30, GroupName: "Judo Kids",
					SessionDate: sessionDate, SessionsDelta: -1,
				},
			}, nil
		},
	})
	resp, err := svc.GetAthleteBillingV1(context.Background(), 7, model.GetAthleteBillingV1Query{PaymentLimit: 10})
	require.NoError(t, err)
	require.Len(t, resp.Activity, 2)

	pay := resp.Activity[0]
	require.Equal(t, "payment", pay.Type)
	require.NotNil(t, pay.PaymentID)
	require.Equal(t, int64(100), *pay.PaymentID)
	require.NotNil(t, pay.AmountCents)
	require.NotNil(t, pay.PaidAt)
	require.NotNil(t, pay.MonthsCount)
	require.NotNil(t, pay.SessionsCount)
	require.NotNil(t, pay.Note)

	debit := resp.Activity[1]
	require.Equal(t, "session_debit", debit.Type)
	require.NotNil(t, debit.ChargeID)
	require.NotNil(t, debit.GroupID)
	require.NotNil(t, debit.GroupName)
	require.NotNil(t, debit.SessionDate)
	require.NotNil(t, debit.SessionsDelta)
	require.Equal(t, int32(-1), *debit.SessionsDelta)
}

func TestPaymentMappers_PaymentRecordSessionsAndAdjustment(t *testing.T) {
	now := time.Now().UTC()
	paidAt := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	sessions := int32(8)
	svc := NewPaymentService(&mockPaymentRepository{
		getAthleteBillingV1Func: func(ctx context.Context, athleteID int64) (database.GetAthleteBillingV1Row, error) {
			return database.GetAthleteBillingV1Row{AthleteID: athleteID, SessionsRemaining: 8}, nil
		},
		listAthletePaymentRecordsTailV1Func: func(ctx context.Context, params database.ListAthletePaymentRecordsTailV1Params) ([]database.ListAthletePaymentRecordsTailV1Row, error) {
			return []database.ListAthletePaymentRecordsTailV1Row{
				{
					ID: 1, Kind: database.RootPaymentKindSessionsPurchase, AmountCents: 400000,
					PaidAt: paidAt, Method: database.RootPaymentMethodCash, SessionsCount: sessions,
					CreatedAt: now,
				},
				{
					ID: 2, Kind: database.RootPaymentKindAdjustment, AmountCents: 0,
					PaidAt: paidAt, Method: database.RootPaymentMethodCash, SessionsCount: -2,
					Note: "  ", CreatedAt: now,
				},
			}, nil
		},
		listActiveAthleteSubscriptionsFunc: func(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error) {
			return nil, nil
		},
		listAthleteBillingTimelineV1Func: func(ctx context.Context, params database.ListAthleteBillingTimelineV1Params) ([]database.ListAthleteBillingTimelineV1Row, error) {
			return nil, nil
		},
	})
	resp, err := svc.GetAthleteBillingV1(context.Background(), 1, model.GetAthleteBillingV1Query{PaymentLimit: 5})
	require.NoError(t, err)
	require.Len(t, resp.PaymentRecords, 2)
	require.NotNil(t, resp.PaymentRecords[0].SessionsCount)
	require.Equal(t, sessions, *resp.PaymentRecords[0].SessionsCount)
	require.NotNil(t, resp.PaymentRecords[1].SessionsCount)
	require.Equal(t, int32(-2), *resp.PaymentRecords[1].SessionsCount)
	require.Nil(t, resp.PaymentRecords[1].Note)
}

func TestPaymentMappers_OverviewHeadSubscriptionFields(t *testing.T) {
	svc := NewPaymentService(&mockPaymentRepository{overviewRows: []database.GetPaymentsOverviewV1Row{{
		Segment: "sessions_low", AthleteID: 2,
		LastName: "X", FirstName: "Y",
		BillingMode:       database.RootBillingModeMonthly,
		SessionsRemaining: 1, ActiveBatchesCount: 1,
		HeadSubscriptionType:     database.RootAthleteSubscriptionTypeSessionsPurchase,
		HeadSessionsRemaining:    1,
		HeadSessionsTotal:        5,
		TrainingAccessWhenInDebt: database.RootTrainingAccessWhenInDebtAllow,
		ActivityStatus:           database.RootAthleteActivityStatusActive,
	}}})
	resp, err := svc.GetPaymentsOverviewV1(context.Background(), model.GetPaymentsOverviewV1Query{})
	require.NoError(t, err)
	item := resp.SessionsLow[0]
	require.NotNil(t, item.HeadSubscriptionType)
	require.NotNil(t, item.HeadSessionsRemaining)
	require.Equal(t, int32(5), *item.HeadSessionsTotal)
}
