package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAthleteLinkedPeersV1_TransitiveGetLinkUnlink(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	makeAthlete := func(name string) int64 {
		a, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
			PLastName: name, PFirstName: suffix, PBirthDate: time.Date(2013, 1, 10, 0, 0, 0, 0, time.UTC),
			PPhone: uniqueTestAthletePhoneE164("+7950"), PPatronymic: sql.NullString{},
		})
		require.NoError(t, err)
		return a.ID
	}

	a := makeAthlete("LinkA")
	b := makeAthlete("LinkB")
	c := makeAthlete("LinkC")

	require.NoError(t, testQueries.LinkAthletePeerV1(ctx, LinkAthletePeerV1Params{PAthleteID: a, PLinkedAthleteID: b}))
	require.NoError(t, testQueries.LinkAthletePeerV1(ctx, LinkAthletePeerV1Params{PAthleteID: b, PLinkedAthleteID: c}))

	fromA, err := testQueries.GetAthleteLinkedPeersV1(ctx, a)
	require.NoError(t, err)
	require.Len(t, fromA, 2)
	idsA := []int64{fromA[0].ID, fromA[1].ID}
	require.ElementsMatch(t, []int64{b, c}, idsA)

	fromC, err := testQueries.GetAthleteLinkedPeersV1(ctx, c)
	require.NoError(t, err)
	require.Len(t, fromC, 2)

	group := testCreateGroupForMemberBilling(t, ctx, suffix+"Fam")
	for _, athleteID := range []int64{a, b, c} {
		_, err := testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: athleteID})
		require.NoError(t, err)
	}
	testUpsertFamilyBillingProfile(t, ctx, a, group.ID)

	require.NoError(t, testQueries.LinkAthletePeerV1(ctx, LinkAthletePeerV1Params{PAthleteID: a, PLinkedAthleteID: c}))

	for _, athleteID := range []int64{a, b, c} {
		prof, err := testQueries.GetAthleteBillingProfileV1(ctx, athleteID)
		require.NoError(t, err)
		require.Equal(t, RootTariffOverrideFamily, prof.TariffOverride)
	}

	require.NoError(t, testQueries.UnlinkAthletePeerV1(ctx, UnlinkAthletePeerV1Params{PAthleteID: a, PLinkedAthleteID: c}))

	profC, err := testQueries.GetAthleteBillingProfileV1(ctx, c)
	require.NoError(t, err)
	require.Equal(t, RootTariffOverrideInheritGroup, profC.TariffOverride)

	profA, err := testQueries.GetAthleteBillingProfileV1(ctx, a)
	require.NoError(t, err)
	require.Equal(t, RootTariffOverrideFamily, profA.TariffOverride)
}

func TestUnlinkAthletePeerV1_ReconcilesSoloFamilyTariff(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	makeAthlete := func(name string) int64 {
		a, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
			PLastName: name, PFirstName: suffix, PBirthDate: time.Date(2013, 1, 10, 0, 0, 0, 0, time.UTC),
			PPhone: uniqueTestAthletePhoneE164("+7952"), PPatronymic: sql.NullString{},
		})
		require.NoError(t, err)
		return a.ID
	}

	a := makeAthlete("SoloA")
	b := makeAthlete("SoloB")
	group := testCreateGroupForMemberBilling(t, ctx, suffix+"SoloFam")
	for _, athleteID := range []int64{a, b} {
		_, err := testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: athleteID})
		require.NoError(t, err)
	}
	require.NoError(t, testQueries.LinkAthletePeerV1(ctx, LinkAthletePeerV1Params{PAthleteID: a, PLinkedAthleteID: b}))
	testUpsertFamilyBillingProfile(t, ctx, a, group.ID)

	require.NoError(t, testQueries.UnlinkAthletePeerV1(ctx, UnlinkAthletePeerV1Params{PAthleteID: a, PLinkedAthleteID: b}))

	for _, athleteID := range []int64{a, b} {
		prof, err := testQueries.GetAthleteBillingProfileV1(ctx, athleteID)
		require.NoError(t, err)
		require.Equal(t, RootTariffOverrideInheritGroup, prof.TariffOverride)
	}

	_, err := testQueries.GetAthletesV1(ctx, GetAthletesV1Params{
		PLimit: sql.NullInt32{Int32: 20, Valid: true},
	})
	require.NoError(t, err)
}

func TestUnlinkAthletePeerV1_TransitivePeerRemovesFromGraph(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	makeAthlete := func(name string) int64 {
		a, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
			PLastName: name, PFirstName: suffix, PBirthDate: time.Date(2013, 1, 10, 0, 0, 0, 0, time.UTC),
			PPhone: uniqueTestAthletePhoneE164("+7953"), PPatronymic: sql.NullString{},
		})
		require.NoError(t, err)
		return a.ID
	}

	a := makeAthlete("ChainA")
	b := makeAthlete("ChainB")
	c := makeAthlete("ChainC")

	require.NoError(t, testQueries.LinkAthletePeerV1(ctx, LinkAthletePeerV1Params{PAthleteID: a, PLinkedAthleteID: b}))
	require.NoError(t, testQueries.LinkAthletePeerV1(ctx, LinkAthletePeerV1Params{PAthleteID: b, PLinkedAthleteID: c}))

	fromA, err := testQueries.GetAthleteLinkedPeersV1(ctx, a)
	require.NoError(t, err)
	require.Len(t, fromA, 2)

	require.NoError(t, testQueries.UnlinkAthletePeerV1(ctx, UnlinkAthletePeerV1Params{PAthleteID: a, PLinkedAthleteID: c}))

	fromAAfter, err := testQueries.GetAthleteLinkedPeersV1(ctx, a)
	require.NoError(t, err)
	require.Len(t, fromAAfter, 1)
	require.Equal(t, b, fromAAfter[0].ID)

	fromC, err := testQueries.GetAthleteLinkedPeersV1(ctx, c)
	require.NoError(t, err)
	require.Empty(t, fromC)
}

func TestLinkAthletePeerV1_SelfLinkRejected(t *testing.T) {
	ctx := context.Background()
	a, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Self", PFirstName: randomTestSuffix(), PBirthDate: time.Date(2013, 2, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7951"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	err = testQueries.LinkAthletePeerV1(ctx, LinkAthletePeerV1Params{PAthleteID: a.ID, PLinkedAthleteID: a.ID})
	require.Error(t, err)
}
