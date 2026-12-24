package database

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRoundScaledTariffUnitCentsV1_Table(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name   string
		unit   int64
		round  bool
		expect int64
	}{
		{"off passthrough", 384_000, false, 384_000},
		{"epic 3840 down", 384_000, true, 380_000},
		{"epic 3860 up", 386_000, true, 390_000},
		{"epic 4000 exact", 400_000, true, 400_000},
		{"remainder 50 down", 385_000, true, 380_000},
		{"zero no bump", 0, true, 0},
		{"below 100 rub min", 3_000, true, 10_000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := testQueries.RoundScaledTariffUnitCentsV1(ctx, RoundScaledTariffUnitCentsV1Params{
				PUnitCents:       tc.unit,
				PRoundToHundreds: tc.round,
			})
			require.NoError(t, err)
			require.Equal(t, tc.expect, got)
		})
	}
}

func TestComputeMonthlyDue_WithRoundToHundreds(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, groupID := setupPaymentTestAthlete(t, ctx, suffix+"brh")

	_, err := testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID:             groupID,
		PMonthlyDefaultCents: 480_000,
		PSessionDefaultCents: 50_000,
		PSessionsPerMonth:    12,
	})
	require.NoError(t, err)

	_, err = testQueries.UpsertAthleteBillingProfileV1(ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID:                athleteID,
		PBillingMode:              RootBillingModeMonthly,
		PPricingGroupID:           sql.NullInt64{Int64: groupID, Valid: true},
		PTariffOverride:           RootTariffOverrideMultiplier,
		PGroupPriceMultiplier:     sql.NullString{String: "0.8", Valid: true},
		PIsExempt:                 false,
		PTrainingAccessWhenInDebt: RootTrainingAccessWhenInDebtAllow,
		PRoundTariffToHundreds:    true,
	})
	require.NoError(t, err)

	monthly, err := testQueries.ComputeMonthlyDueCentsV1(ctx, ComputeMonthlyDueCentsV1Params{
		PAthleteID: athleteID,
		PMonths:    1,
	})
	require.NoError(t, err)
	require.Equal(t, int64(380_000), monthly)

	months3, err := testQueries.ComputeMonthlyDueCentsV1(ctx, ComputeMonthlyDueCentsV1Params{
		PAthleteID: athleteID,
		PMonths:    3,
	})
	require.NoError(t, err)
	require.Equal(t, int64(380_000*3), months3)

	session, err := testQueries.ComputeSessionUnitCentsV1(ctx, ComputeSessionUnitCentsV1Params{
		PAthleteID: athleteID,
		PGroupID:   sql.NullInt64{Int64: groupID, Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, int64(40_000), session) // 500 * 0.8 = 400 -> round to 400 rub
}

func TestBillingProfile_RoundTariffRoundTrip(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, groupID := setupPaymentTestAthlete(t, ctx, suffix+"rt")

	row, err := testQueries.UpsertAthleteBillingProfileV1(ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID:                athleteID,
		PBillingMode:              RootBillingModeMonthly,
		PPricingGroupID:           sql.NullInt64{Int64: groupID, Valid: true},
		PTariffOverride:           RootTariffOverrideMultiplier,
		PGroupPriceMultiplier:     sql.NullString{String: "0.8", Valid: true},
		PIsExempt:                 false,
		PTrainingAccessWhenInDebt: RootTrainingAccessWhenInDebtAllow,
		PRoundTariffToHundreds:    true,
	})
	require.NoError(t, err)
	require.True(t, row.RoundTariffToHundreds)

	got, err := testQueries.GetAthleteBillingProfileV1(ctx, athleteID)
	require.NoError(t, err)
	require.True(t, got.RoundTariffToHundreds)
}

func TestComputeMonthly_IgnoreRoundWhenNotMultiplier(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, groupID := setupPaymentTestAthlete(t, ctx, suffix+"ign")

	_, err := testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID:             groupID,
		PMonthlyDefaultCents: 480_000,
		PSessionDefaultCents: 50_000,
		PSessionsPerMonth:    12,
	})
	require.NoError(t, err)

	_, err = testQueries.UpsertAthleteBillingProfileV1(ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID:                athleteID,
		PBillingMode:              RootBillingModeMonthly,
		PPricingGroupID:           sql.NullInt64{Int64: groupID, Valid: true},
		PTariffOverride:           RootTariffOverrideInheritGroup,
		PIsExempt:                 false,
		PTrainingAccessWhenInDebt: RootTrainingAccessWhenInDebtAllow,
		PRoundTariffToHundreds:    true,
	})
	require.NoError(t, err)

	monthly, err := testQueries.ComputeMonthlyDueCentsV1(ctx, ComputeMonthlyDueCentsV1Params{
		PAthleteID: athleteID,
		PMonths:    1,
	})
	require.NoError(t, err)
	require.Equal(t, int64(480_000), monthly)
}
