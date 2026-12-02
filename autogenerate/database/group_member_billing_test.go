package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func testCreateGroupForMemberBilling(t *testing.T, ctx context.Context, suffix string) RootGroup {
	t.Helper()
	specID := testCreateSpecialization(t, ctx, "MbSpec "+suffix)
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName: "Mb", PFirstName: suffix, PBirthDate: time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestPhoneE164("+7930"), PSpecializationIds: []int64{specID},
	})
	require.NoError(t, err)
	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "MbBr " + suffix, PAddress: "Addr", PNote: sql.NullString{},
	})
	require.NoError(t, err)
	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "MbHall " + suffix, PSubtitle: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)
	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "MbGroup " + suffix, PCoachID: coach.ID, PHallID: hall.ID,
		PSpecializationID: specID, PAgeLabel: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)
	return group
}

func TestAddGroupMemberV1_SetsPricingGroupWhenUnset(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	athlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Tariff", PFirstName: suffix, PBirthDate: time.Date(2012, 3, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestPhoneE164("+7920"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	group := testCreateGroupForMemberBilling(t, ctx, suffix)

	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: athlete.ID})
	require.NoError(t, err)

	profile, err := testQueries.GetAthleteBillingProfileV1(ctx, athlete.ID)
	require.NoError(t, err)
	require.True(t, profile.PricingGroupID.Valid)
	require.Equal(t, group.ID, profile.PricingGroupID.Int64)
}

func TestAddGroupMemberV1_DoesNotOverridePricingGroup(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	athlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Keep", PFirstName: suffix, PBirthDate: time.Date(2012, 3, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestPhoneE164("+7921"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	groupA := testCreateGroupForMemberBilling(t, ctx, suffix+"A")
	groupB := testCreateGroupForMemberBilling(t, ctx, suffix+"B")

	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: groupA.ID, PAthleteID: athlete.ID})
	require.NoError(t, err)

	_, err = testQueries.UpsertAthleteBillingProfileV1(ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID:                athlete.ID,
		PBillingMode:              RootBillingModeMonthly,
		PPricingGroupID:           sql.NullInt64{Int64: groupA.ID, Valid: true},
		PTariffOverride:           RootTariffOverrideInheritGroup,
		PTrainingAccessWhenInDebt: RootTrainingAccessWhenInDebtAllow,
	})
	require.NoError(t, err)

	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: groupB.ID, PAthleteID: athlete.ID})
	require.NoError(t, err)

	profile, err := testQueries.GetAthleteBillingProfileV1(ctx, athlete.ID)
	require.NoError(t, err)
	require.True(t, profile.PricingGroupID.Valid)
	require.Equal(t, groupA.ID, profile.PricingGroupID.Int64)
}
