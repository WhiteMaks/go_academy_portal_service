package database

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGetAthleteBillingProfileV1_Scan(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	athlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:  "BillScan",
		PFirstName: suffix,
		PBirthDate: time.Date(2012, 4, 1, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestAthletePhoneE164("+7940"),
	})
	require.NoError(t, err)

	profile, err := testQueries.GetAthleteBillingProfileV1(ctx, athlete.ID)
	require.NoError(t, err)
	require.Equal(t, athlete.ID, profile.AthleteID)
	require.Equal(t, RootBillingModeMonthly, profile.BillingMode)
	require.Equal(t, RootTariffOverrideInheritGroup, profile.TariffOverride)
	require.False(t, profile.IsExempt)
}
