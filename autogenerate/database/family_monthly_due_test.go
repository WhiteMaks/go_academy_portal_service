package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func testUpsertFamilyBillingProfile(t *testing.T, ctx context.Context, athleteID, groupID int64) {
	t.Helper()
	_, err := testQueries.UpsertAthleteBillingProfileV1(ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID:                athleteID,
		PBillingMode:              RootBillingModeMonthly,
		PPricingGroupID:           sql.NullInt64{Int64: groupID, Valid: true},
		PTariffOverride:           RootTariffOverrideFamily,
		PIsExempt:                 false,
		PTrainingAccessWhenInDebt: RootTrainingAccessWhenInDebtAllow,
		PRoundTariffToHundreds:    true,
	})
	require.NoError(t, err)
}

func TestComputeFamilyMonthlyDueCentsV1_EpicFormula(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	group := testCreateGroupForMemberBilling(t, ctx, suffix+"FamDue")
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
			PPhone: uniqueTestAthletePhoneE164("+7950"), PPatronymic: sql.NullString{},
		})
		require.NoError(t, err)
		_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: a.ID})
		require.NoError(t, err)
		return a.ID
	}

	a1 := makeAthlete("F1")
	a2 := makeAthlete("F2")
	a3 := makeAthlete("F3")
	testLinkAthletePeers(t, ctx, a1, a2)
	testUpsertFamilyBillingProfile(t, ctx, a1, group.ID)
	testUpsertFamilyBillingProfile(t, ctx, a2, group.ID)

	twoMembers, err := testQueries.ComputeFamilyMonthlyDueCentsV1(ctx, ComputeFamilyMonthlyDueCentsV1Params{
		PAthleteID: a1,
		PMonths:    1,
	})
	require.NoError(t, err)
	require.Equal(t, int64(900_000), twoMembers)

	testLinkAthletePeers(t, ctx, a2, a3)

	testUpsertFamilyBillingProfile(t, ctx, a3, group.ID)

	oneMonth, err := testQueries.ComputeFamilyMonthlyDueCentsV1(ctx, ComputeFamilyMonthlyDueCentsV1Params{
		PAthleteID: a1,
		PMonths:    1,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1_300_000), oneMonth)

	viaWrapper, err := testQueries.ComputeMonthlyDueCentsV1(ctx, ComputeMonthlyDueCentsV1Params{
		PAthleteID: a2,
		PMonths:    1,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1_300_000), viaWrapper)

	twoMonths, err := testQueries.ComputeFamilyMonthlyDueCentsV1(ctx, ComputeFamilyMonthlyDueCentsV1Params{
		PAthleteID: a3,
		PMonths:    2,
	})
	require.NoError(t, err)
	require.Equal(t, int64(2_600_000), twoMonths)
}

func TestComputeFamilyMonthlyDueCentsV1_SoloLinkedFamilyRejected(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	athleteID, groupID := setupPaymentTestAthlete(t, ctx, suffix+"FamSolo")
	_, err := testQueries.UpsertAthleteBillingProfileV1(ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID:                athleteID,
		PBillingMode:              RootBillingModeMonthly,
		PPricingGroupID:           sql.NullInt64{Int64: groupID, Valid: true},
		PTariffOverride:           RootTariffOverrideFamily,
		PIsExempt:                 false,
		PTrainingAccessWhenInDebt: RootTrainingAccessWhenInDebtAllow,
	})
	require.Error(t, err)

	_, err = testQueries.ComputeFamilyMonthlyDueCentsV1(ctx, ComputeFamilyMonthlyDueCentsV1Params{
		PAthleteID: athleteID,
		PMonths:    1,
	})
	require.Error(t, err)
}

func TestComputeMonthlyDueCentsV1_FamilyPayerWithoutGroupUsesMaxG(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	group := testCreateGroupForMemberBilling(t, ctx, suffix+"FamNoGM")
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
		PLastName: "InGrp", PFirstName: suffix, PBirthDate: time.Date(2012, 9, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7944"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: inGroup.ID})
	require.NoError(t, err)

	outsider, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Out", PFirstName: suffix, PBirthDate: time.Date(2012, 9, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7945"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	testLinkAthletePeers(t, ctx, inGroup.ID, outsider.ID)
	testUpsertFamilyBillingProfile(t, ctx, inGroup.ID, group.ID)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: outsider.ID})
	require.NoError(t, err)
	testUpsertFamilyBillingProfile(t, ctx, outsider.ID, group.ID)
	_, err = testDatabase.ExecContext(ctx, `DELETE FROM root.group_members WHERE athlete_id = $1`, outsider.ID)
	require.NoError(t, err)
	_, err = testDatabase.ExecContext(ctx,
		`UPDATE root.athlete_billing_profiles SET pricing_group_id = NULL WHERE athlete_id = $1`,
		outsider.ID,
	)
	require.NoError(t, err)

	wrapper, err := testQueries.ComputeMonthlyDueCentsV1(ctx, ComputeMonthlyDueCentsV1Params{
		PAthleteID: outsider.ID,
		PMonths:    1,
	})
	require.NoError(t, err)
	require.Equal(t, int64(900_000), wrapper)
}

func TestComputeFamilyMonthlyDueCentsV1_RequiresFamilyOverride(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	athleteID, groupID := setupPaymentTestAthlete(t, ctx, suffix+"FamNoOv")
	_, err := testQueries.ComputeFamilyMonthlyDueCentsV1(ctx, ComputeFamilyMonthlyDueCentsV1Params{
		PAthleteID: athleteID,
		PMonths:    1,
	})
	require.Error(t, err)

	_, err = testQueries.UpsertAthleteBillingProfileV1(ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID:                athleteID,
		PBillingMode:              RootBillingModeMonthly,
		PPricingGroupID:           sql.NullInt64{Int64: groupID, Valid: true},
		PTariffOverride:           RootTariffOverrideInheritGroup,
		PIsExempt:                 false,
		PTrainingAccessWhenInDebt: RootTrainingAccessWhenInDebtAllow,
	})
	require.NoError(t, err)
	_, err = testQueries.ComputeFamilyMonthlyDueCentsV1(ctx, ComputeFamilyMonthlyDueCentsV1Params{
		PAthleteID: athleteID,
		PMonths:    1,
	})
	require.Error(t, err)
}
