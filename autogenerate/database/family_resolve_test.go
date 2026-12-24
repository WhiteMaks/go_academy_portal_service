package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func testLinkAthletePeers(t *testing.T, ctx context.Context, a, b int64) {
	t.Helper()
	low, high := a, b
	if low > high {
		low, high = high, a
	}
	_, err := testDatabase.ExecContext(ctx,
		`INSERT INTO root.athlete_linked_peers (athlete_id_low, athlete_id_high) VALUES ($1, $2)`,
		low, high,
	)
	require.NoError(t, err)
}

func TestResolveFamilyMemberIdsV1_SoloAthlete(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	athlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Solo", PFirstName: suffix, PBirthDate: time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7940"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	row, err := testQueries.ResolveFamilyMemberIdsV1(ctx, athlete.ID)
	require.NoError(t, err)
	require.Equal(t, int32(1), row.MemberCount)
	require.Equal(t, []int64{athlete.ID}, []int64(row.MemberIds))
}

func TestResolveFamilyMemberIdsV1_TransitiveChain(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	makeAthlete := func(name string) int64 {
		a, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
			PLastName: name, PFirstName: suffix, PBirthDate: time.Date(2012, 2, 1, 0, 0, 0, 0, time.UTC),
			PPhone: uniqueTestAthletePhoneE164("+7941"), PPatronymic: sql.NullString{},
		})
		require.NoError(t, err)
		return a.ID
	}

	a := makeAthlete("A")
	b := makeAthlete("B")
	c := makeAthlete("C")
	testLinkAthletePeers(t, ctx, a, b)
	testLinkAthletePeers(t, ctx, b, c)

	for _, startID := range []int64{a, b, c} {
		row, err := testQueries.ResolveFamilyMemberIdsV1(ctx, startID)
		require.NoError(t, err)
		require.Equal(t, int32(3), row.MemberCount)
		require.ElementsMatch(t, []int64{a, b, c}, []int64(row.MemberIds))
	}
}

func TestResolveFamilyMemberIdsV1_MaxPricingGroupByMonthly(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	groupCheap := testCreateGroupForMemberBilling(t, ctx, suffix+"Cheap")
	groupDear := testCreateGroupForMemberBilling(t, ctx, suffix+"Dear")

	_, err := testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID: groupCheap.ID, PMonthlyDefaultCents: 300_000, PSessionDefaultCents: 0,
		PSessionsPerMonth: 10,
	})
	require.NoError(t, err)
	_, err = testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID: groupDear.ID, PMonthlyDefaultCents: 500_000, PSessionDefaultCents: 0,
		PSessionsPerMonth: 12,
	})
	require.NoError(t, err)

	athCheap, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Cheap", PFirstName: suffix, PBirthDate: time.Date(2012, 3, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7942"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	athDear, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Dear", PFirstName: suffix, PBirthDate: time.Date(2012, 4, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7943"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: groupCheap.ID, PAthleteID: athCheap.ID})
	require.NoError(t, err)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: groupDear.ID, PAthleteID: athDear.ID})
	require.NoError(t, err)
	testLinkAthletePeers(t, ctx, athCheap.ID, athDear.ID)

	row, err := testQueries.ResolveFamilyMemberIdsV1(ctx, athCheap.ID)
	require.NoError(t, err)
	require.Equal(t, int32(2), row.MemberCount)
	require.Equal(t, groupDear.ID, row.PricingGroupIDForFamily)
	require.Equal(t, int64(500_000), row.MonthlyDefaultCents)
	require.Equal(t, int32(12), row.SessionsPerMonth)
}

func TestResolveFamilyMemberIdsV1_MaxPricingGroupTieBreakMinGroupID(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	groupA := testCreateGroupForMemberBilling(t, ctx, suffix+"A")
	groupB := testCreateGroupForMemberBilling(t, ctx, suffix+"B")
	require.Less(t, groupA.ID, groupB.ID, "test assumes groupA.id < groupB.id")

	for _, g := range []RootGroup{groupA, groupB} {
		_, err := testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
			PGroupID: g.ID, PMonthlyDefaultCents: 400_000, PSessionDefaultCents: 0,
			PSessionsPerMonth: 12,
		})
		require.NoError(t, err)
	}

	athA, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "TA", PFirstName: suffix, PBirthDate: time.Date(2012, 5, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7944"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	athB, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "TB", PFirstName: suffix, PBirthDate: time.Date(2012, 6, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7945"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: groupA.ID, PAthleteID: athA.ID})
	require.NoError(t, err)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: groupB.ID, PAthleteID: athB.ID})
	require.NoError(t, err)
	testLinkAthletePeers(t, ctx, athA.ID, athB.ID)

	row, err := testQueries.ResolveFamilyMemberIdsV1(ctx, athA.ID)
	require.NoError(t, err)
	require.Equal(t, groupA.ID, row.PricingGroupIDForFamily)
}

func TestResolveFamilyMemberIdsV1_FamilyDiscountFromMaxGroup(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	groupCheap := testCreateGroupForMemberBilling(t, ctx, suffix+"DiscCheap")
	groupDear := testCreateGroupForMemberBilling(t, ctx, suffix+"DiscDear")

	_, err := testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID: groupCheap.ID, PMonthlyDefaultCents: 100_000, PSessionDefaultCents: 0,
		PSessionsPerMonth: 12,
	})
	require.NoError(t, err)
	_, err = testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID: groupDear.ID, PMonthlyDefaultCents: 200_000, PSessionDefaultCents: 0,
		PSessionsPerMonth: 12,
	})
	require.NoError(t, err)

	_, err = testDatabase.ExecContext(ctx,
		`UPDATE root.group_pricing SET family_discount_cents = $1 WHERE group_id = $2`,
		int64(50_000), groupCheap.ID,
	)
	require.NoError(t, err)
	_, err = testDatabase.ExecContext(ctx,
		`UPDATE root.group_pricing SET family_discount_cents = $1 WHERE group_id = $2`,
		int64(80_000), groupDear.ID,
	)
	require.NoError(t, err)

	athCheap, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "DC", PFirstName: suffix, PBirthDate: time.Date(2012, 7, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7946"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	athDear, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "DD", PFirstName: suffix, PBirthDate: time.Date(2012, 8, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7947"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: groupCheap.ID, PAthleteID: athCheap.ID})
	require.NoError(t, err)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: groupDear.ID, PAthleteID: athDear.ID})
	require.NoError(t, err)
	testLinkAthletePeers(t, ctx, athCheap.ID, athDear.ID)

	row, err := testQueries.ResolveFamilyMemberIdsV1(ctx, athDear.ID)
	require.NoError(t, err)
	require.Equal(t, groupDear.ID, row.PricingGroupIDForFamily)
	require.Equal(t, int64(80_000), row.FamilyDiscountCents)
}
