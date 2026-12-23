package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroupPricingV1_FamilyDiscountCents(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	group := testCreateGroupForMemberBilling(t, ctx, suffix+"FamDisc")

	initial, err := testQueries.GetGroupPricingV1(ctx, group.ID)
	require.NoError(t, err)
	require.Equal(t, int64(100_000), initial.FamilyDiscountCents)

	updated, err := testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID:             group.ID,
		PMonthlyDefaultCents: initial.MonthlyDefaultCents,
		PSessionDefaultCents: initial.SessionDefaultCents,
		PSessionsPerMonth:    initial.SessionsPerMonth,
		PFamilyDiscountCents: 150_000,
	})
	require.NoError(t, err)
	require.Equal(t, int64(150_000), updated.FamilyDiscountCents)

	got, err := testQueries.GetGroupPricingV1(ctx, group.ID)
	require.NoError(t, err)
	require.Equal(t, int64(150_000), got.FamilyDiscountCents)
}
