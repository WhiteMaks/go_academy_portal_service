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
	validUntil := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	svc := NewPaymentService(&mockPaymentRepository{overviewRows: []database.GetPaymentsOverviewV1Row{{
		Segment: "negative_balance", AthleteID: 1,
		LastName: "A", FirstName: "B", Patronymic: "C",
		PricingGroupID: 5, PricingGroupName: "Judo",
		BillingMode:  database.RootBillingModeMonthly,
		BalanceCents: -100, MonthlyValidUntil: validUntil,
		TrainingAccessWhenInDebt: database.RootTrainingAccessWhenInDebtDeny,
		DaysUntilMonthlyEnd:      3,
	}}})
	resp, err := svc.GetPaymentsOverviewV1(context.Background(), model.GetPaymentsOverviewV1Query{})
	require.NoError(t, err)
	item := resp.NegativeBalance[0]
	require.NotNil(t, item.Patronymic)
	require.NotNil(t, item.PricingGroupID)
	require.NotNil(t, item.MonthlyValidUntil)
	require.NotNil(t, item.DaysUntilMonthlyEnd)
}

func TestPaymentMappers_WalletLedgerAndSubscription(t *testing.T) {
	now := time.Now().UTC()
	validFrom := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	validUntil := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	svc := NewPaymentService(&mockPaymentRepository{
		getAthleteWalletV1Func: func(ctx context.Context, params database.GetAthleteWalletV1Params) (database.GetAthleteWalletV1Row, error) {
			return database.GetAthleteWalletV1Row{AthleteID: 1, BalanceCents: 500}, nil
		},
		getWalletLedgerTailV1Func: func(ctx context.Context, params database.GetWalletLedgerTailV1Params) ([]database.GetWalletLedgerTailV1Row, error) {
			return []database.GetWalletLedgerTailV1Row{{
				ID: 10, EntryKind: "payment", AmountCents: 500, BalanceAfterCents: 500,
				PaymentRecordID: 7, PaymentMethod: "cash", PaymentRecordKind: "monthly", Note: "paid",
				CreatedAt: now,
			}}, nil
		},
		countWalletLedgerEntriesV1Func: func(ctx context.Context, athleteID int64) (int64, error) { return 1, nil },
		listActiveAthleteSubscriptionsFunc: func(ctx context.Context, athleteID int64) ([]database.ListActiveAthleteSubscriptionsV1Row, error) {
			return []database.ListActiveAthleteSubscriptionsV1Row{{
				ID: 2, SubscriptionType: database.RootAthleteSubscriptionTypeMonthly,
				Status:    database.RootAthleteSubscriptionStatusActive,
				ValidFrom: validFrom, ValidUntil: validUntil,
				SessionsTotal: 10, SessionsRemaining: 4, PaymentRecordID: 7,
				CreatedAt: now, UpdatedAt: now,
			}}, nil
		},
	})
	resp, err := svc.GetAthleteWalletV1(context.Background(), 1, model.GetAthleteWalletV1Query{LedgerLimit: 5})
	require.NoError(t, err)
	require.NotNil(t, resp.Ledger[0].PaymentRecordID)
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
				BalanceCentsAfter: 1000, SubscriptionID: 9, CreatedAt: time.Now().UTC(),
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
