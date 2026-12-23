package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGroupPricingV1_FamilyDiscountCents(t *testing.T) {
	ctx := context.Background()
	groupID := int64(2)

	initial, err := testQueries.GetGroupPricingV1(ctx, groupID)
	require.NoError(t, err)
	require.Equal(t, int64(100_000), initial.FamilyDiscountCents)

	updated, err := testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID:             groupID,
		PMonthlyDefaultCents: initial.MonthlyDefaultCents,
		PSessionDefaultCents: initial.SessionDefaultCents,
		PSessionsPerMonth:    initial.SessionsPerMonth,
		PFamilyDiscountCents: 150_000,
	})
	require.NoError(t, err)
	require.Equal(t, int64(150_000), updated.FamilyDiscountCents)

	got, err := testQueries.GetGroupPricingV1(ctx, groupID)
	require.NoError(t, err)
	require.Equal(t, int64(150_000), got.FamilyDiscountCents)

	// restore default discount for other tests
	_, err = testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID:             groupID,
		PMonthlyDefaultCents: got.MonthlyDefaultCents,
		PSessionDefaultCents: got.SessionDefaultCents,
		PSessionsPerMonth:    got.SessionsPerMonth,
		PFamilyDiscountCents: 100_000,
	})
	require.NoError(t, err)
}
