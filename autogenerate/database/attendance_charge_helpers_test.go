package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// attChargeFixture — группа с тарифом, одна сессия на occurrence, опционально пул посещений.
type attChargeFixture struct {
	Ctx          context.Context
	GroupID      int64
	SessionID    int64
	Occurrence   time.Time
	SessionStart time.Time
	UnitCents    int64
}

func setupAttChargeFixture(t *testing.T, label string, startHour int) attChargeFixture {
	t.Helper()
	ctx := context.Background()
	suffix := label + randomTestSuffix()
	_, groupID := setupPaymentTestAthlete(t, ctx, suffix)
	occurrence := testTodayUTC()
	start := time.Date(2000, 1, 1, startHour%22+1, 0, 0, 0, time.UTC)
	end := start.Add(45 * time.Minute)

	rule, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID: groupID, PRecurrence: "weekly", POnceDate: sql.NullTime{},
		PDaysOfWeek: []int32{testISOWeekday(occurrence)},
		PStartTime:  start, PEndTime: end, PUntilDate: sql.NullTime{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	sessionID, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID: groupID, PRuleID: rule.ID, POccurrenceDate: occurrence, PStartTime: start,
	})
	require.NoError(t, err)

	return attChargeFixture{
		Ctx: ctx, GroupID: groupID, SessionID: sessionID, Occurrence: occurrence,
		SessionStart: start, UnitCents: 50000,
	}
}

func grantSessionsPurchase(t *testing.T, ctx context.Context, athleteID int64, sessions int32, paidAt time.Time, unitCents int64) {
	t.Helper()
	_, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindSessionsPurchase,
		PAmountCents: unitCents * int64(sessions),
		PPaidAt:      paidAt, PMethod: RootPaymentMethodCash,
		PSessionsCount: sql.NullInt32{Int32: sessions, Valid: true},
	})
	require.NoError(t, err)
}

func addAthleteToGroup(t *testing.T, ctx context.Context, groupID int64, phonePrefix, firstName string) int64 {
	t.Helper()
	row, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "AttChg", PFirstName: firstName,
		PBirthDate: time.Date(2011, 3, 3, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestAthletePhoneE164(phonePrefix), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: groupID, PAthleteID: row.ID})
	require.NoError(t, err)
	return row.ID
}

func athleteSessionsRemaining(t *testing.T, ctx context.Context, athleteID int64) int32 {
	t.Helper()
	b, err := testQueries.GetAthleteBillingV1(ctx, athleteID)
	require.NoError(t, err)
	return b.SessionsRemaining
}

func upsertAttendanceMarks(t *testing.T, ctx context.Context, groupID, sessionID int64, marks []string) []UpsertGroupAttendanceV1Row {
	t.Helper()
	rows, err := testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
		PGroupID: groupID, PSessionID: sessionID, PMarks: marks,
	})
	require.NoError(t, err)
	return rows
}

func testCountAttendanceCharges(
	t *testing.T,
	ctx context.Context,
	athleteID, groupID int64,
	sessionDate time.Time,
	coverage RootAttendanceChargeCoverage,
) int {
	t.Helper()
	var n int
	err := testDatabase.QueryRowContext(ctx, `
		SELECT COUNT(*)::int FROM root.attendance_charges
		WHERE athlete_id = $1 AND group_id = $2 AND session_date = $3::date AND coverage = $4::root.attendance_charge_coverage`,
		athleteID, groupID, sessionDate, coverage,
	).Scan(&n)
	require.NoError(t, err)
	return n
}

func testCountBillingTimelineDebits(t *testing.T, ctx context.Context, athleteID int64) int {
	t.Helper()
	rows, err := testQueries.ListAthleteBillingTimelineV1(ctx, ListAthleteBillingTimelineV1Params{
		PAthleteID: athleteID, PLimit: 50,
	})
	require.NoError(t, err)
	var n int
	for _, row := range rows {
		if row.EntryType == "session_debit" {
			n++
		}
	}
	return n
}

func warningsForAthlete(rows []UpsertGroupAttendanceV1Row, athleteID int64) []UpsertGroupAttendanceV1Row {
	out := make([]UpsertGroupAttendanceV1Row, 0)
	for _, row := range rows {
		if row.ItemType == "warning" && row.AthleteID == athleteID {
			out = append(out, row)
		}
	}
	return out
}

type applyChargeResult struct {
	Action      string
	Coverage    string
	WarningCode sql.NullString
}

func testApplyAttendanceChargeDirect(
	t *testing.T,
	ctx context.Context,
	athleteID, groupID, sessionID int64,
	sessionDate time.Time,
	newStatus string,
	prevStatus *string,
) []applyChargeResult {
	t.Helper()
	var prev any
	if prevStatus == nil {
		prev = nil
	} else {
		prev = *prevStatus
	}
	qrows, err := testDatabase.QueryContext(ctx, `
		SELECT action, coverage::text, warning_code
		FROM root.apply_attendance_charge_v1(
			$1::bigint, $2::bigint, $3::date, $4::bigint,
			$5::root.attendance_status,
			$6::root.attendance_status
		)`,
		athleteID, groupID, sessionDate, sessionID, newStatus, prev,
	)
	require.NoError(t, err)
	defer qrows.Close()
	var out []applyChargeResult
	for qrows.Next() {
		var r applyChargeResult
		require.NoError(t, qrows.Scan(&r.Action, &r.Coverage, &r.WarningCode))
		out = append(out, r)
	}
	require.NoError(t, qrows.Err())
	return out
}
