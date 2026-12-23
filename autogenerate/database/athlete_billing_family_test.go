package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestUpsertAthleteBillingProfileV1_FamilyPropagatesToComponent(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	group := testCreateGroupForMemberBilling(t, ctx, suffix+"FamProp")
	makeAthlete := func(name string) int64 {
		a, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
			PLastName: name, PFirstName: suffix, PBirthDate: time.Date(2012, 4, 1, 0, 0, 0, 0, time.UTC),
			PPhone: uniqueTestAthletePhoneE164("+7952"), PPatronymic: sql.NullString{},
		})
		require.NoError(t, err)
		_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: a.ID})
		require.NoError(t, err)
		return a.ID
	}

	a1 := makeAthlete("P1")
	a2 := makeAthlete("P2")
	a3 := makeAthlete("P3")
	testLinkAthletePeers(t, ctx, a1, a2)
	testLinkAthletePeers(t, ctx, a2, a3)

	testUpsertFamilyBillingProfile(t, ctx, a1, group.ID)

	for _, id := range []int64{a1, a2, a3} {
		prof, err := testQueries.GetAthleteBillingProfileV1(ctx, id)
		require.NoError(t, err)
		require.Equal(t, RootTariffOverrideFamily, prof.TariffOverride)
		require.Equal(t, RootBillingModeMonthly, prof.BillingMode)
	}
}

func TestUpsertAthleteBillingProfileV1_FamilyRequiresTwoLinked(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, groupID := setupPaymentTestAthlete(t, ctx, suffix+"FamOne")
	_, err := testQueries.UpsertAthleteBillingProfileV1(ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID:                athleteID,
		PBillingMode:              RootBillingModeMonthly,
		PPricingGroupID:           sql.NullInt64{Int64: groupID, Valid: true},
		PTariffOverride:           RootTariffOverrideFamily,
		PIsExempt:                 false,
		PTrainingAccessWhenInDebt: RootTrainingAccessWhenInDebtAllow,
	})
	require.Error(t, err)
}

func TestUpsertAthleteBillingProfileV1_FamilyRequiresMonthlyMode(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	group := testCreateGroupForMemberBilling(t, ctx, suffix+"FamSS")
	a1, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "SS1", PFirstName: suffix, PBirthDate: time.Date(2012, 5, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7953"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	a2, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "SS2", PFirstName: suffix, PBirthDate: time.Date(2012, 5, 2, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7954"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	for _, id := range []int64{a1.ID, a2.ID} {
		_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: id})
		require.NoError(t, err)
	}
	testLinkAthletePeers(t, ctx, a1.ID, a2.ID)

	_, err = testQueries.UpsertAthleteBillingProfileV1(ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID:                a1.ID,
		PBillingMode:              RootBillingModeSingleSession,
		PPricingGroupID:           sql.NullInt64{Int64: group.ID, Valid: true},
		PTariffOverride:           RootTariffOverrideFamily,
		PIsExempt:                 false,
		PTrainingAccessWhenInDebt: RootTrainingAccessWhenInDebtAllow,
	})
	require.Error(t, err)
}

func TestGetAthleteFamilyContextV1_ActivePreview(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	group := testCreateGroupForMemberBilling(t, ctx, suffix+"FamCtx")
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
			PLastName: name, PFirstName: suffix, PBirthDate: time.Date(2012, 6, 1, 0, 0, 0, 0, time.UTC),
			PPhone: uniqueTestAthletePhoneE164("+7955"), PPatronymic: sql.NullString{},
		})
		require.NoError(t, err)
		_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: a.ID})
		require.NoError(t, err)
		return a.ID
	}
	a1 := makeAthlete("C1")
	a2 := makeAthlete("C2")
	testLinkAthletePeers(t, ctx, a1, a2)
	testUpsertFamilyBillingProfile(t, ctx, a1, group.ID)

	fctx, err := testQueries.GetAthleteFamilyContextV1(ctx, a1)
	require.NoError(t, err)
	require.True(t, fctx.FamilyTariffActive)
	require.Equal(t, int32(2), fctx.MemberCount)
	require.ElementsMatch(t, []int64{a1, a2}, fctx.MemberIds)
	require.Equal(t, int64(900_000), fctx.MonthlyPreviewCents)
}
