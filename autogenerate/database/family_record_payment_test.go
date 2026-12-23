package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func setupFamilyPaymentTriple(t *testing.T, ctx context.Context, suffix string) (a1, a2, a3 int64) {
	t.Helper()

	group := testCreateGroupForMemberBilling(t, ctx, suffix+"FamPay")
	_, err := testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID: group.ID, PMonthlyDefaultCents: 500_000, PSessionDefaultCents: 0,
		PSessionsPerMonth: 12,
	})
	require.NoError(t, err)
	_, err = testDatabase.ExecContext(ctx,
		`UPDATE root.group_pricing SET family_discount_cents = $1 WHERE group_id = $2`,
		int64(100_000), group.ID,
	)
	require.NoError(t, err)

	makeAthlete := func(name string) int64 {
		a, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
			PLastName: name, PFirstName: suffix, PBirthDate: time.Date(2012, 9, 1, 0, 0, 0, 0, time.UTC),
			PPhone: uniqueTestAthletePhoneE164("+7951"), PPatronymic: sql.NullString{},
		})
		require.NoError(t, err)
		_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: a.ID})
		require.NoError(t, err)
		return a.ID
	}

	a1 = makeAthlete("FP1")
	a2 = makeAthlete("FP2")
	a3 = makeAthlete("FP3")
	testLinkAthletePeers(t, ctx, a1, a2)
	testLinkAthletePeers(t, ctx, a2, a3)

	for _, id := range []int64{a1, a2, a3} {
		testUpsertFamilyBillingProfile(t, ctx, id, group.ID)
	}
	return a1, a2, a3
}

func TestRecordPaymentV1_FamilyMonthlyPayerWithoutGroupMembership(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	group := testCreateGroupForMemberBilling(t, ctx, suffix+"FamPayNoGrp")
	_, err := testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID: group.ID, PMonthlyDefaultCents: 500_000, PSessionDefaultCents: 0,
		PSessionsPerMonth: 12,
	})
	require.NoError(t, err)
	_, err = testDatabase.ExecContext(ctx,
		`UPDATE root.group_pricing SET family_discount_cents = $1 WHERE group_id = $2`,
		int64(100_000), group.ID,
	)
	require.NoError(t, err)

	inGroup, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "PG1", PFirstName: suffix, PBirthDate: time.Date(2012, 9, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7946"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: inGroup.ID})
	require.NoError(t, err)

	payer, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "PG2", PFirstName: suffix, PBirthDate: time.Date(2012, 9, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7947"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	testLinkAthletePeers(t, ctx, inGroup.ID, payer.ID)
	testUpsertFamilyBillingProfile(t, ctx, inGroup.ID, group.ID)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: payer.ID})
	require.NoError(t, err)
	testUpsertFamilyBillingProfile(t, ctx, payer.ID, group.ID)
	_, err = testDatabase.ExecContext(ctx, `DELETE FROM root.group_members WHERE athlete_id = $1`, payer.ID)
	require.NoError(t, err)
	_, err = testDatabase.ExecContext(ctx,
		`UPDATE root.athlete_billing_profiles SET pricing_group_id = NULL WHERE athlete_id = $1`,
		payer.ID,
	)
	require.NoError(t, err)

	_, err = testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: payer.ID, PKind: RootPaymentKindMonthly, PAmountCents: 900_000,
		PPaidAt: testTodayUTC(), PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)
}

func TestRecordPaymentV1_FamilyMonthlyGrantsAllMembers(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	a1, a2, a3 := setupFamilyPaymentTriple(t, ctx, suffix+"All")

	paidAt := testTodayUTC()
	row, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: a2, PKind: RootPaymentKindMonthly, PAmountCents: 1_200_000,
		PPaidAt: paidAt, PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, a2, row.AthleteID)
	require.Equal(t, int32(36), row.SessionsRemainingAfter)
	require.Greater(t, row.SubscriptionID, int64(0))

	for _, id := range []int64{a1, a2, a3} {
		billing, err := testQueries.GetAthleteBillingV1(ctx, id)
		require.NoError(t, err)
		require.Equal(t, int32(36), billing.SessionsRemaining)

		subs, err := testQueries.ListActiveAthleteSubscriptionsV1(ctx, id)
		require.NoError(t, err)
		require.Len(t, subs, 1)
		require.Equal(t, int32(36), subs[0].SessionsTotal)
		require.Equal(t, row.ID, subs[0].PaymentRecordID)
	}

	var paymentCount int
	err = testDatabase.QueryRowContext(ctx,
		`SELECT COUNT(*)::int FROM root.payment_records WHERE id = $1`,
		row.ID,
	).Scan(&paymentCount)
	require.NoError(t, err)
	require.Equal(t, 1, paymentCount)

	for _, id := range []int64{a1, a3} {
		records, err := testQueries.ListAthletePaymentRecordsTailV1(ctx, ListAthletePaymentRecordsTailV1Params{
			PAthleteID: id, PLimit: 10,
		})
		require.NoError(t, err)
		require.Empty(t, records)
	}
}

func TestRecordPaymentV1_FamilyMonthlyWrongAmountRejected(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	a1, _, _ := setupFamilyPaymentTriple(t, ctx, suffix+"WrongAmt")

	_, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: a1, PKind: RootPaymentKindMonthly, PAmountCents: 1_000_000,
		PPaidAt: testTodayUTC(), PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.Error(t, err)
}

func TestRecordPaymentV1_FamilyMonthlySoloRejected(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, groupID := setupPaymentTestAthlete(t, ctx, suffix+"FamSoloPay")
	_, err := testQueries.UpsertAthleteBillingProfileV1(ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID:                athleteID,
		PBillingMode:              RootBillingModeMonthly,
		PPricingGroupID:           sql.NullInt64{Int64: groupID, Valid: true},
		PTariffOverride:           RootTariffOverrideFamily,
		PIsExempt:                 false,
		PTrainingAccessWhenInDebt: RootTrainingAccessWhenInDebtAllow,
		PRoundTariffToHundreds:    true,
	})
	require.Error(t, err)

	_, err = testDatabase.ExecContext(ctx, `
		INSERT INTO root.athlete_billing_profiles (
			athlete_id, billing_mode, pricing_group_id, tariff_override,
			is_exempt, training_access_when_in_debt, round_tariff_to_hundreds, updated_at
		) VALUES ($1, 'monthly', $2, 'family', false, 'allow', true, now())
		ON CONFLICT (athlete_id) DO UPDATE SET
			billing_mode = EXCLUDED.billing_mode,
			pricing_group_id = EXCLUDED.pricing_group_id,
			tariff_override = EXCLUDED.tariff_override,
			updated_at = now()`,
		athleteID, groupID,
	)
	require.NoError(t, err)

	_, err = testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindMonthly, PAmountCents: 0,
		PPaidAt: testTodayUTC(), PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.Error(t, err)
}
