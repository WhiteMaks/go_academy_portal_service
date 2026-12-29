package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFamilyAttendanceCharge_TwoPresentThenAbsentNoExtraDebit(t *testing.T) {
	fix, ids := setupFamilyAttChargeTriple(t, "f2abs", 26, 10)
	mark := func(id int64, status string) {
		upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
			[]string{formatAttendanceMarkComposite(id, status)})
	}

	start := athleteSessionsRemaining(t, fix.Ctx, ids[0])
	mark(ids[0], "present")
	mark(ids[1], "present")
	afterBoth := athleteSessionsRemaining(t, fix.Ctx, ids[0])
	require.Equal(t, start-2, afterBoth)

	mark(ids[0], "absent")
	mark(ids[1], "absent")
	for _, id := range ids {
		require.Equal(t, afterBoth, athleteSessionsRemaining(t, fix.Ctx, id))
	}
}

func TestFamilyAttendanceCharge_BatchTwoPresentThenBothSickRestoresAll(t *testing.T) {
	fix, ids := setupFamilyAttChargeTriple(t, "fbatchsk", 31, 10)
	ctx := fix.Ctx
	start := athleteSessionsRemaining(t, ctx, ids[0])

	upsertAttendanceMarks(t, ctx, fix.GroupID, fix.SessionID, []string{
		formatAttendanceMarkComposite(ids[0], "present"),
		formatAttendanceMarkComposite(ids[1], "present"),
	})
	require.Equal(t, start-2, athleteSessionsRemaining(t, ctx, ids[0]))

	upsertAttendanceMarks(t, ctx, fix.GroupID, fix.SessionID, []string{
		formatAttendanceMarkComposite(ids[0], "sick"),
		formatAttendanceMarkComposite(ids[1], "sick"),
	})
	for _, id := range ids {
		require.Equal(t, start, athleteSessionsRemaining(t, ctx, id))
		require.Equal(t, 0, testCountAttendanceCharges(t, ctx, id, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionPool))
	}
}

func TestFamilyAttendanceCharge_RepeatPresentSameMemberFamilyPoolIdempotent(t *testing.T) {
	fix, ids := setupFamilyAttChargeTriple(t, "frepr2", 32, 10)
	start := athleteSessionsRemaining(t, fix.Ctx, ids[0])
	mark := func(status string) {
		upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
			[]string{formatAttendanceMarkComposite(ids[0], status)})
	}
	mark("present")
	mark("present")
	mark("absent")
	for _, id := range ids {
		require.Equal(t, start-1, athleteSessionsRemaining(t, fix.Ctx, id))
	}
}

func TestFamilyAttendanceCharge_SameDayTwoSectionsEachFansOutOnce(t *testing.T) {
	fix, ids := setupFamilyTwoSectionThreeDays(t, "2sec1d")
	ctx := fix.Ctx
	member := ids[0]
	start := athleteSessionsRemaining(t, ctx, member)

	upsertAttendanceMarks(t, ctx, fix.KarateGID, fix.Sessions[0][0],
		[]string{formatAttendanceMarkComposite(member, "present")})
	upsertAttendanceMarks(t, ctx, fix.KickGID, fix.Sessions[0][1],
		[]string{formatAttendanceMarkComposite(member, "present")})

	for _, id := range ids {
		require.Equal(t, start-2, athleteSessionsRemaining(t, ctx, id), "member %d", id)
	}
}

func TestFamilyAttendanceCharge_OneSickAfterTwoPresentRestoresOneEventAllMembers(t *testing.T) {
	fix, ids := setupFamilyAttChargeTriple(t, "f1sck", 28, 10)
	mark := func(id int64, status string) {
		upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
			[]string{formatAttendanceMarkComposite(id, status)})
	}

	start := athleteSessionsRemaining(t, fix.Ctx, ids[0])
	mark(ids[0], "present")
	mark(ids[1], "present")
	require.Equal(t, start-2, athleteSessionsRemaining(t, fix.Ctx, ids[0]))

	mark(ids[0], "sick")
	for _, id := range ids {
		require.Equal(t, start-1, athleteSessionsRemaining(t, fix.Ctx, id))
	}
}

func TestFamilyAttendanceCharge_RegressionProdLikeEightFansOutEachMember(t *testing.T) {
	fix, ids := setupFamilyTwoSectionThreeDays(t, "prod8")
	ctx := fix.Ctx

	start := athleteSessionsRemaining(t, ctx, ids[0])
	require.Equal(t, int32(36), start)

	karateOnly, kickA, kickB := ids[0], ids[1], ids[2]
	for di := 0; di < 3; di++ {
		upsertAttendanceMarks(t, ctx, fix.KarateGID, fix.Sessions[di][0],
			[]string{formatAttendanceMarkComposite(karateOnly, "present")})
		kickMarks := []string{formatAttendanceMarkComposite(kickA, "present")}
		if di < 2 {
			kickMarks = append(kickMarks, formatAttendanceMarkComposite(kickB, "present"))
		} else {
			kickMarks = append(kickMarks, formatAttendanceMarkComposite(kickB, "sick"))
		}
		upsertAttendanceMarks(t, ctx, fix.KickGID, fix.Sessions[di][1], kickMarks)
	}

	for _, id := range ids {
		require.Equal(t, int32(28), athleteSessionsRemaining(t, ctx, id), "member %d", id)
	}
}

type familyTwoSectionFixture struct {
	Ctx       context.Context
	KarateGID int64
	KickGID   int64
	Sessions  [3][2]int64
}

func setupFamilyTwoSectionThreeDays(t *testing.T, label string) (familyTwoSectionFixture, []int64) {
	t.Helper()
	ctx := context.Background()
	suffix := label + randomTestSuffix()
	_, karateGID := setupPaymentTestAthlete(t, ctx, suffix+"Kar")
	_, kickGID := setupPaymentTestAthlete(t, ctx, suffix+"Kick")

	dates := []time.Time{
		time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC),
	}
	dow := []int32{3, 5, 1}
	startKar := time.Date(2000, 1, 1, 10, 0, 0, 0, time.UTC)
	startKick := time.Date(2000, 1, 1, 18, 0, 0, 0, time.UTC)

	var sessions [3][2]int64
	for gi, groupID := range []int64{karateGID, kickGID} {
		start := startKar
		if gi == 1 {
			start = startKick
		}
		rule, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
			PGroupID: groupID, PRecurrence: "weekly", PDaysOfWeek: dow,
			PStartTime: start, PEndTime: start.Add(45 * time.Minute),
		})
		require.NoError(t, err)
		for di, day := range dates {
			sid, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
				PGroupID: groupID, PRuleID: rule.ID, POccurrenceDate: day, PStartTime: start,
			})
			require.NoError(t, err)
			sessions[di][gi] = sid
		}
	}

	makeMember := func(prefix, first string) int64 {
		row, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
			PLastName: "Prod", PFirstName: first,
			PBirthDate: time.Date(2011, 6, 1, 0, 0, 0, 0, time.UTC),
			PPhone:     uniqueTestAthletePhoneE164(prefix),
		})
		require.NoError(t, err)
		for _, gid := range []int64{karateGID, kickGID} {
			_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: gid, PAthleteID: row.ID})
			require.NoError(t, err)
		}
		return row.ID
	}

	a := makeMember("+7970", "KarOnly")
	b := makeMember("+7971", "KickA")
	c := makeMember("+7972", "KickB")
	testLinkAthletePeers(t, ctx, a, b)
	testLinkAthletePeers(t, ctx, b, c)
	for _, id := range []int64{a, b, c} {
		testUpsertFamilyBillingProfile(t, ctx, id, karateGID)
	}
	due, err := testQueries.ComputeFamilyMonthlyDueCentsV1(ctx, ComputeFamilyMonthlyDueCentsV1Params{
		PAthleteID: a, PMonths: 1,
	})
	require.NoError(t, err)
	_, err = testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: a, PKind: RootPaymentKindMonthly, PAmountCents: due,
		PPaidAt: dates[0], PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)

	return familyTwoSectionFixture{Ctx: ctx, KarateGID: karateGID, KickGID: kickGID, Sessions: sessions}, []int64{a, b, c}
}

func TestFamilyAttendanceCharge_CancelSessionRestoresFanOutBalance(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	group, rule, start, _ := createCancellationTestGroupWithDailyRule(t, ctx, "fam"+suffix)
	occurrence := futureClubDate(t, 16)

	_, err := testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID: group.ID, PMonthlyDefaultCents: 350000, PSessionDefaultCents: 50000, PSessionsPerMonth: 12,
		PEffectiveFrom: sql.NullTime{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true},
	})
	require.NoError(t, err)

	sessionID, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID: group.ID, PRuleID: rule.ID, POccurrenceDate: occurrence, PStartTime: start,
	})
	require.NoError(t, err)

	makeMember := func(prefix, first string) int64 {
		row, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
			PLastName: "FCan", PFirstName: first,
			PBirthDate: time.Date(2011, 3, 3, 0, 0, 0, 0, time.UTC),
			PPhone:     uniqueTestAthletePhoneE164(prefix),
		})
		require.NoError(t, err)
		_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: row.ID})
		require.NoError(t, err)
		return row.ID
	}
	a := makeMember("+7980", "fcA")
	b := makeMember("+7981", "fcB")
	c := makeMember("+7982", "fcC")
	testLinkAthletePeers(t, ctx, a, b)
	testLinkAthletePeers(t, ctx, b, c)
	for _, id := range []int64{a, b, c} {
		testUpsertFamilyBillingProfile(t, ctx, id, group.ID)
	}

	due, err := testQueries.ComputeFamilyMonthlyDueCentsV1(ctx, ComputeFamilyMonthlyDueCentsV1Params{
		PAthleteID: a, PMonths: 1,
	})
	require.NoError(t, err)
	_, err = testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: a, PKind: RootPaymentKindMonthly, PAmountCents: due,
		PPaidAt: occurrence, PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)

	startRem := make([]int32, 3)
	for i, id := range []int64{a, b, c} {
		startRem[i] = athleteSessionsRemaining(t, ctx, id)
	}

	upsertAttendanceMarks(t, ctx, group.ID, sessionID,
		[]string{formatAttendanceMarkComposite(a, "present")})
	for i, id := range []int64{a, b, c} {
		require.Equal(t, startRem[i]-1, athleteSessionsRemaining(t, ctx, id))
	}

	err = testQueries.CancelTrainingSessionsV1(ctx, CancelTrainingSessionsV1Params{
		PGroupID: group.ID,
		PSlots:   []string{formatTrainingSessionSlotComposite(rule.ID, occurrence, start)},
	})
	require.NoError(t, err)

	for i, id := range []int64{a, b, c} {
		require.Equal(t, startRem[i], athleteSessionsRemaining(t, ctx, id))
		require.Equal(t, 0, testCountAttendanceCharges(t, ctx, id, group.ID, occurrence, RootAttendanceChargeCoverageSessionPool))
	}
}

func TestFamilyAttendanceCharge_TwoSessionsSameGroupSameDayTwoFanOuts(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	_, _, _, group := createAttendanceTestGroupFixtures(t, ctx, "fam2slot"+suffix)
	_, err := testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID: group.ID, PMonthlyDefaultCents: 350000, PSessionDefaultCents: 50000, PSessionsPerMonth: 12,
		PEffectiveFrom: sql.NullTime{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true},
	})
	require.NoError(t, err)

	morningStart := time.Date(2000, 1, 1, 9, 0, 0, 0, time.UTC)
	morningEnd := time.Date(2000, 1, 1, 10, 0, 0, 0, time.UTC)
	eveningStart := time.Date(2000, 1, 1, 18, 0, 0, 0, time.UTC)
	eveningEnd := time.Date(2000, 1, 1, 19, 30, 0, 0, time.UTC)
	occurrence := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)

	ruleAM, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID: group.ID, PRecurrence: "weekly", PDaysOfWeek: []int32{3},
		PStartTime: morningStart, PEndTime: morningEnd,
	})
	require.NoError(t, err)
	rulePM, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID: group.ID, PRecurrence: "weekly", PDaysOfWeek: []int32{3},
		PStartTime: eveningStart, PEndTime: eveningEnd,
	})
	require.NoError(t, err)

	sessionAM, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID: group.ID, PRuleID: ruleAM.ID, POccurrenceDate: occurrence, PStartTime: morningStart,
	})
	require.NoError(t, err)
	sessionPM, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID: group.ID, PRuleID: rulePM.ID, POccurrenceDate: occurrence, PStartTime: eveningStart,
	})
	require.NoError(t, err)

	makeMember := func(prefix, first string) int64 {
		return addAthleteToGroup(t, ctx, group.ID, prefix, first)
	}
	a := makeMember("+7983", "slotA")
	b := makeMember("+7984", "slotB")
	c := makeMember("+7985", "slotC")
	testLinkAthletePeers(t, ctx, a, b)
	testLinkAthletePeers(t, ctx, b, c)
	for _, id := range []int64{a, b, c} {
		testUpsertFamilyBillingProfile(t, ctx, id, group.ID)
	}

	due, err := testQueries.ComputeFamilyMonthlyDueCentsV1(ctx, ComputeFamilyMonthlyDueCentsV1Params{
		PAthleteID: a, PMonths: 1,
	})
	require.NoError(t, err)
	_, err = testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: a, PKind: RootPaymentKindMonthly, PAmountCents: due,
		PPaidAt: occurrence, PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)

	start := athleteSessionsRemaining(t, ctx, a)
	upsertAttendanceMarks(t, ctx, group.ID, sessionAM,
		[]string{formatAttendanceMarkComposite(a, "present")})
	upsertAttendanceMarks(t, ctx, group.ID, sessionPM,
		[]string{formatAttendanceMarkComposite(a, "present")})

	for _, id := range []int64{a, b, c} {
		require.Equal(t, start-2, athleteSessionsRemaining(t, ctx, id))
		require.Equal(t, 2, testCountAttendanceCharges(t, ctx, id, group.ID, occurrence, RootAttendanceChargeCoverageSessionPool))
	}
}
