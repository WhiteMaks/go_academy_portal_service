package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGetAthletesV1_BillingSummaryAndTariffOverrideFilter(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	_, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "AltInherit", PFirstName: suffix + "a",
		PBirthDate: mustTestDate(2012, 1, 1),
		PPhone:     uniqueTestAthletePhoneE164("+7910"),
	})
	require.NoError(t, err)

	uniqueLast := "AltTariffMult" + suffix
	uniqueFirst := "Given" + suffix
	multiplierAthlete, _ := setupPaymentTestAthleteFIO(t, ctx, uniqueLast, uniqueFirst, "altbill"+suffix)

	_, err = testQueries.UpsertAthleteBillingProfileV1(ctx, UpsertAthleteBillingProfileV1Params{
		PAthleteID:                multiplierAthlete,
		PBillingMode:              RootBillingModeMonthly,
		PTariffOverride:           RootTariffOverrideMultiplier,
		PTrainingAccessWhenInDebt: RootTrainingAccessWhenInDebtAllow,
		PGroupPriceMultiplier:     sql.NullString{String: "1.2", Valid: true},
		PRoundTariffToHundreds:    false,
		PIsExempt:                 false,
	})
	require.NoError(t, err)

	all, err := testQueries.GetAthletesV1(ctx, GetAthletesV1Params{
		PLimit: sql.NullInt32{Int32: 20, Valid: true},
	})
	require.NoError(t, err)
	require.NotEmpty(t, all)
	for _, row := range all {
		require.NotEmpty(t, row.AmountLabel)
		require.Contains(t, []string{"per_month", "per_session"}, row.AmountLabel)
	}

	searchQ := sql.NullString{String: uniqueLast + " " + uniqueFirst, Valid: true}
	tariffFilter := NullRootTariffOverride{
		RootTariffOverride: RootTariffOverrideMultiplier,
		Valid:              true,
	}
	filtered, err := testQueries.GetAthletesV1(ctx, GetAthletesV1Params{
		PQ:              searchQ,
		PLimit:          sql.NullInt32{Int32: 20, Valid: true},
		PTariffOverride: tariffFilter,
	})
	require.NoError(t, err)
	require.Len(t, filtered, 1, "filtered list must contain only created athlete")
	require.Equal(t, multiplierAthlete, filtered[0].ID)
	require.Equal(t, RootTariffOverrideMultiplier, filtered[0].TariffOverride)
	require.NotEmpty(t, filtered[0].PricingGroupName)
	require.NotEmpty(t, filtered[0].AmountLabel)

	countFiltered, err := testQueries.CountAthletesV1(ctx, CountAthletesV1Params{
		PQ:              searchQ,
		PTariffOverride: tariffFilter,
	})
	require.NoError(t, err)
	require.Equal(t, int64(len(filtered)), countFiltered)
}

func mustTestDate(y int, m int, d int) time.Time {
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
}
