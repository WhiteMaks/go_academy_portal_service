package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func setupFamilyAttChargeTriple(
	t *testing.T,
	label string,
	startHour int,
	sessionsEach int32,
) (attChargeFixture, []int64) {
	t.Helper()
	fix := setupAttChargeFixture(t, label, startHour)
	ctx := fix.Ctx

	makeMember := func(phonePrefix, first string) int64 {
		return addAthleteToGroup(t, ctx, fix.GroupID, phonePrefix, first)
	}

	a := makeMember("+7960", "famA")
	b := makeMember("+7961", "famB")
	c := makeMember("+7962", "famC")
	testLinkAthletePeers(t, ctx, a, b)
	testLinkAthletePeers(t, ctx, b, c)

	for _, id := range []int64{a, b, c} {
		testUpsertFamilyBillingProfile(t, ctx, id, fix.GroupID)
	}
	if sessionsEach > 0 {
		grantFamilyMonthlyPool(t, ctx, a, fix.GroupID, fix.Occurrence)
	}

	return fix, []int64{a, b, c}
}

func grantFamilyMonthlyPool(t *testing.T, ctx context.Context, payerID, groupID int64, paidAt time.Time) {
	t.Helper()
	due, err := testQueries.ComputeFamilyMonthlyDueCentsV1(ctx, ComputeFamilyMonthlyDueCentsV1Params{
		PAthleteID: payerID,
		PMonths:    1,
	})
	require.NoError(t, err)
	_, err = testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: payerID, PKind: RootPaymentKindMonthly, PAmountCents: due,
		PPaidAt: paidAt, PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)
}

func testFamilyEventIDForCharge(
	t *testing.T,
	ctx context.Context,
	athleteID, groupID int64,
	sessionDate time.Time,
) sql.NullString {
	t.Helper()
	var v sql.NullString
	err := testDatabase.QueryRowContext(ctx, `
		SELECT family_attendance_event_id::text
		FROM root.attendance_charges
		WHERE athlete_id = $1 AND group_id = $2 AND session_date = $3::date`,
		athleteID, groupID, sessionDate,
	).Scan(&v)
	require.NoError(t, err)
	return v
}

func TestFamilyAttendanceCharge_IndividualPackDrainsSoloBeforeFamilyPool(t *testing.T) {
	fix, ids := setupFamilyAttChargeTriple(t, "findiv", 24, 0)
	ctx := fix.Ctx
	grantSessionsPurchase(t, ctx, ids[0], 6, fix.Occurrence, fix.UnitCents)
	grantFamilyMonthlyPool(t, ctx, ids[0], fix.GroupID, fix.Occurrence)

	startPayer := athleteSessionsRemaining(t, ctx, ids[0])
	startPeer := athleteSessionsRemaining(t, ctx, ids[1])

	upsertAttendanceMarks(t, ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(ids[0], "present")})

	require.Equal(t, int32(1), startPayer-athleteSessionsRemaining(t, ctx, ids[0]))
	require.Equal(t, startPeer, athleteSessionsRemaining(t, ctx, ids[1]))

	ev := testFamilyEventIDForCharge(t, ctx, ids[0], fix.GroupID, fix.Occurrence)
	require.False(t, ev.Valid, "solo individual debit must not create family event")
}

func TestFamilyAttendanceCharge_PresentFansOutToAllMembers(t *testing.T) {
	fix, ids := setupFamilyAttChargeTriple(t, "ffout", 17, 5)
	mark := func(id int64, status string) {
		upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
			[]string{formatAttendanceMarkComposite(id, status)})
	}

	start := make([]int32, len(ids))
	for i, id := range ids {
		start[i] = athleteSessionsRemaining(t, fix.Ctx, id)
	}

	mark(ids[0], "present")

	for i, id := range ids {
		require.Equal(t, start[i]-1, athleteSessionsRemaining(t, fix.Ctx, id),
			"member %d sessions", id)
		require.Equal(t, 1, testCountAttendanceCharges(t, fix.Ctx, id, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionPool))
	}

	evA := testFamilyEventIDForCharge(t, fix.Ctx, ids[0], fix.GroupID, fix.Occurrence)
	evB := testFamilyEventIDForCharge(t, fix.Ctx, ids[1], fix.GroupID, fix.Occurrence)
	require.True(t, evA.Valid && evB.Valid)
	require.Equal(t, evA.String, evB.String)
}

func TestFamilyAttendanceCharge_AbsentSameAsPresent(t *testing.T) {
	fix, ids := setupFamilyAttChargeTriple(t, "fabs", 18, 4)
	mark := func(id int64, status string) {
		upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
			[]string{formatAttendanceMarkComposite(id, status)})
	}

	start := athleteSessionsRemaining(t, fix.Ctx, ids[1])
	mark(ids[1], "absent")
	require.Equal(t, start-1, athleteSessionsRemaining(t, fix.Ctx, ids[0]))
	require.Equal(t, start-1, athleteSessionsRemaining(t, fix.Ctx, ids[2]))
}

func TestFamilyAttendanceCharge_SickRestoresAllMembers(t *testing.T) {
	fix, ids := setupFamilyAttChargeTriple(t, "fsick", 19, 6)
	mark := func(id int64, status string) {
		upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
			[]string{formatAttendanceMarkComposite(id, status)})
	}

	start := make([]int32, len(ids))
	for i, id := range ids {
		start[i] = athleteSessionsRemaining(t, fix.Ctx, id)
	}

	mark(ids[0], "present")
	mark(ids[0], "sick")

	for i, id := range ids {
		require.Equal(t, start[i], athleteSessionsRemaining(t, fix.Ctx, id))
		require.Equal(t, 0, testCountAttendanceCharges(t, fix.Ctx, id, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionPool))
	}
}

func TestFamilyAttendanceCharge_PartialDepletedDoesNotBlockSiblings(t *testing.T) {
	fix, ids := setupFamilyAttChargeTriple(t, "fpart", 20, 0)
	depleted := ids[2]
	grantFamilyMonthlyPool(t, fix.Ctx, ids[0], fix.GroupID, fix.Occurrence)

	mark := func(id int64, status string) {
		upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
			[]string{formatAttendanceMarkComposite(id, status)})
	}

	start := make([]int32, len(ids))
	for i, id := range ids {
		start[i] = athleteSessionsRemaining(t, fix.Ctx, id)
	}
	_, err := testDatabase.ExecContext(fix.Ctx, `
		UPDATE root.athlete_subscriptions
		SET sessions_remaining = 0, status = 'expired'::root.athlete_subscription_status
		WHERE athlete_id = $1 AND status = 'active'::root.athlete_subscription_status`,
		depleted,
	)
	require.NoError(t, err)
	_, err = testDatabase.ExecContext(fix.Ctx,
		`SELECT root.sync_athlete_sessions_remaining_v1($1)`, depleted)
	require.NoError(t, err)
	require.Equal(t, int32(0), athleteSessionsRemaining(t, fix.Ctx, depleted))

	mark(ids[0], "present")

	for i, id := range ids {
		if id == depleted {
			require.Equal(t, int32(-1), athleteSessionsRemaining(t, fix.Ctx, id))
			require.Equal(t, 1, testCountAttendanceCharges(t, fix.Ctx, id, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionDebt))
			continue
		}
		require.Equal(t, start[i]-1, athleteSessionsRemaining(t, fix.Ctx, id))
		require.Equal(t, 1, testCountAttendanceCharges(t, fix.Ctx, id, fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionPool))
	}
}

func testBillingTimelineSessionDebits(t *testing.T, ctx context.Context, athleteID int64) []ListAthleteBillingTimelineV1Row {
	t.Helper()
	rows, err := testQueries.ListAthleteBillingTimelineV1(ctx, ListAthleteBillingTimelineV1Params{
		PAthleteID: athleteID,
		PLimit:     50,
	})
	require.NoError(t, err)
	var debits []ListAthleteBillingTimelineV1Row
	for _, row := range rows {
		if row.EntryType == "session_debit" {
			debits = append(debits, row)
		}
	}
	return debits
}

func TestFamilyBillingTimeline_OneDebitPerViewerWithMarkAthlete(t *testing.T) {
	fix, ids := setupFamilyAttChargeTriple(t, "ftlall", 22, 5)
	ctx := fix.Ctx

	upsertAttendanceMarks(t, ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(ids[0], "present")})

	for _, viewerID := range ids {
		var ownChargeID int64
		err := testDatabase.QueryRowContext(ctx, `
			SELECT id FROM root.attendance_charges
			WHERE athlete_id = $1 AND group_id = $2 AND session_date = $3::date
			  AND coverage = 'session_pool'::root.attendance_charge_coverage`,
			viewerID, fix.GroupID, fix.Occurrence,
		).Scan(&ownChargeID)
		require.NoError(t, err)

		debits := testBillingTimelineSessionDebits(t, ctx, viewerID)
		require.Len(t, debits, 1, "viewer %d timeline debits", viewerID)
		require.Equal(t, int32(-1), debits[0].SessionsDelta)
		require.Equal(t, viewerID, debits[0].ChargeAthleteID)
		require.Equal(t, ownChargeID, debits[0].ChargeID)
		require.Equal(t, ids[0], debits[0].AttendanceMarkAthleteID)
		require.NotEmpty(t, debits[0].AttendanceMarkAthleteFullName)
	}
}

func TestFamilyBillingTimeline_UnrelatedAthleteDoesNotSeeFamilyDebits(t *testing.T) {
	fix, ids := setupFamilyAttChargeTriple(t, "ftlunrel", 23, 5)
	ctx := fix.Ctx

	upsertAttendanceMarks(t, ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(ids[0], "present")})

	var familyChargeID int64
	err := testDatabase.QueryRowContext(ctx, `
		SELECT id FROM root.attendance_charges
		WHERE athlete_id = $1 AND group_id = $2 AND session_date = $3::date
		  AND coverage = 'session_pool'::root.attendance_charge_coverage`,
		ids[1], fix.GroupID, fix.Occurrence,
	).Scan(&familyChargeID)
	require.NoError(t, err)

	outsider := addAthleteToGroup(t, ctx, fix.GroupID, "+7999", "outsider")
	grantSessionsPurchase(t, ctx, outsider, 3, fix.Occurrence, fix.UnitCents)
	upsertAttendanceMarks(t, ctx, fix.GroupID, fix.SessionID,
		[]string{formatAttendanceMarkComposite(outsider, "present")})

	outsiderDebits := testBillingTimelineSessionDebits(t, ctx, outsider)
	require.Len(t, outsiderDebits, 1)
	for _, d := range outsiderDebits {
		require.NotEqual(t, familyChargeID, d.ChargeID)
	}
}

func TestFamilyAttendanceCharge_SecondMemberMarkFansOutAgain(t *testing.T) {
	fix, ids := setupFamilyAttChargeTriple(t, "fidem", 21, 5)
	mark := func(id int64, status string) {
		upsertAttendanceMarks(t, fix.Ctx, fix.GroupID, fix.SessionID,
			[]string{formatAttendanceMarkComposite(id, status)})
	}

	start := make([]int32, len(ids))
	for i, id := range ids {
		start[i] = athleteSessionsRemaining(t, fix.Ctx, id)
	}

	mark(ids[0], "present")
	for i, id := range ids {
		require.Equal(t, start[i]-1, athleteSessionsRemaining(t, fix.Ctx, id))
	}

	mark(ids[1], "present")
	for i, id := range ids {
		require.Equal(t, start[i]-2, athleteSessionsRemaining(t, fix.Ctx, id))
	}
	require.Equal(t, 2, testCountAttendanceCharges(t, fix.Ctx, ids[1], fix.GroupID, fix.Occurrence, RootAttendanceChargeCoverageSessionPool))
}
