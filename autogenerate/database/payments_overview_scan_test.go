package database

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetPaymentsOverviewV1_Scan(t *testing.T) {
	ctx := context.Background()
	_, err := testQueries.GetPaymentsOverviewV1(ctx, GetPaymentsOverviewV1Params{PIncludeInactive: false})
	require.NoError(t, err)
}

func TestGetPaymentsOverviewV1_ExemptAthleteExcludedDespiteZeroSessions(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	payingID, _ := setupPaymentTestAthlete(t, ctx, suffix+"PayOv")
	exemptID, exemptGroupID := setupPaymentTestAthleteFIO(t, ctx, "Exempt", suffix+"Ov", suffix+"OvEx")

	_, err := testQueries.UpsertAthleteBillingProfileV1(ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID:                exemptID,
		PBillingMode:              RootBillingModeMonthly,
		PPricingGroupID:           sql.NullInt64{Int64: exemptGroupID, Valid: true},
		PTariffOverride:           RootTariffOverrideExempt,
		PIsExempt:                 true,
		PTrainingAccessWhenInDebt: RootTrainingAccessWhenInDebtAllow,
		PRoundTariffToHundreds:    false,
	})
	require.NoError(t, err)

	overview, err := testQueries.GetPaymentsOverviewV1(ctx, GetPaymentsOverviewV1Params{PIncludeInactive: false})
	require.NoError(t, err)

	var foundPaying, foundExempt bool
	for _, row := range overview {
		if row.AthleteID == payingID {
			foundPaying = true
		}
		if row.AthleteID == exemptID {
			foundExempt = true
		}
	}
	require.True(t, foundPaying, "non-exempt athlete with zero sessions must stay in overview")
	require.False(t, foundExempt, "exempt athlete must not appear in payments overview segments")
}
