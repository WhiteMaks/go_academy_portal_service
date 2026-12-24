package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func setupPaymentTestAthlete(t *testing.T, ctx context.Context, suffix string) (int64, int64) {
	t.Helper()
	return setupPaymentTestAthleteFIO(t, ctx, "Pay", suffix, suffix)
}

func setupPaymentTestAthleteFIO(
	t *testing.T,
	ctx context.Context,
	athleteLastName, athleteFirstName, labelSuffix string,
) (int64, int64) {
	t.Helper()

	specID := testCreateSpecialization(t, ctx, "PaySpec "+labelSuffix)
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "Pay",
		PFirstName:         labelSuffix,
		PBirthDate:         time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:             uniqueTestPhoneE164("+7902"),
		PSpecializationIds: []int64{specID},
	})
	require.NoError(t, err)

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "PayBr " + labelSuffix, PAddress: "Addr", PNote: sql.NullString{},
	})
	require.NoError(t, err)

	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "Hall " + labelSuffix, PSubtitle: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "PayGroup " + labelSuffix, PCoachIds: []int64{coach.ID}, PHallID: hall.ID,
		PSpecializationID: specID, PAgeLabel: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	_, err = testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID: group.ID, PMonthlyDefaultCents: 350000, PSessionDefaultCents: 50000, PSessionsPerMonth: 12,
		PEffectiveFrom: sql.NullTime{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true},
	})
	require.NoError(t, err)

	athlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: athleteLastName, PFirstName: athleteFirstName,
		PBirthDate: time.Date(2012, 5, 1, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestAthletePhoneE164("+7903"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: athlete.ID})
	require.NoError(t, err)

	return athlete.ID, group.ID
}

func TestPayments_MonthlyGrantsSessions(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, _ := setupPaymentTestAthlete(t, ctx, suffix)

	paidAt := testTodayUTC()
	monthlyRow, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindMonthly, PAmountCents: 350000,
		PPaidAt: paidAt, PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)
	require.Equal(t, int32(12), monthlyRow.SessionsRemainingAfter)
	require.Greater(t, monthlyRow.SubscriptionID, int64(0))

	billing, err := testQueries.GetAthleteBillingV1(ctx, athleteID)
	require.NoError(t, err)
	require.Equal(t, int32(12), billing.SessionsRemaining)

	subs, err := testQueries.ListActiveAthleteSubscriptionsV1(ctx, athleteID)
	require.NoError(t, err)
	require.Len(t, subs, 1)
	require.Equal(t, int32(12), subs[0].SessionsRemaining)

	// Monthly rows leave sessions_count NULL in payment_records; billing list must COALESCE.
	records, err := testQueries.ListAthletePaymentRecordsTailV1(ctx, ListAthletePaymentRecordsTailV1Params{
		PAthleteID: athleteID,
		PLimit:     20,
	})
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.Equal(t, RootPaymentKindMonthly, records[0].Kind)
	require.Equal(t, int32(12), records[0].SessionsCount)
}

func TestPayments_SessionsPurchaseAndFIFO(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, groupID := setupPaymentTestAthlete(t, ctx, suffix+"fifo")

	paidAt := testTodayUTC()
	_, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindSessionsPurchase, PAmountCents: 100000,
		PPaidAt: paidAt, PMethod: RootPaymentMethodCash,
		PSessionsCount: sql.NullInt32{Int32: 2, Valid: true},
	})
	require.NoError(t, err)
	_, err = testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindSessionsPurchase, PAmountCents: 150000,
		PPaidAt: paidAt, PMethod: RootPaymentMethodCash,
		PSessionsCount: sql.NullInt32{Int32: 3, Valid: true},
	})
	require.NoError(t, err)

	start := time.Date(2000, 1, 1, 19, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 20, 0, 0, 0, time.UTC)
	rule, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID: groupID, PRecurrence: "weekly", POnceDate: sql.NullTime{},
		PDaysOfWeek: []int32{testISOWeekday(paidAt)},
		PStartTime:  start, PEndTime: end, PUntilDate: sql.NullTime{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	for day := 0; day < 3; day++ {
		occurrence := paidAt.AddDate(0, 0, day*7)
		sessionID, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
			PGroupID: groupID, PRuleID: rule.ID, POccurrenceDate: occurrence, PStartTime: start,
		})
		require.NoError(t, err)
		_, err = testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
			PGroupID: groupID, PSessionID: sessionID,
			PMarks: []string{formatAttendanceMarkComposite(athleteID, "present")},
		})
		require.NoError(t, err)
	}

	subs, err := testQueries.ListActiveAthleteSubscriptionsV1(ctx, athleteID)
	require.NoError(t, err)
	require.Len(t, subs, 1)
	require.Equal(t, int32(2), subs[0].SessionsRemaining)

	billing, err := testQueries.GetAthleteBillingV1(ctx, athleteID)
	require.NoError(t, err)
	require.Equal(t, int32(2), billing.SessionsRemaining)

	timeline, err := testQueries.ListAthleteBillingTimelineV1(ctx, ListAthleteBillingTimelineV1Params{
		PAthleteID: athleteID,
		PLimit:     20,
	})
	require.NoError(t, err)
	var debits int
	for _, row := range timeline {
		if row.EntryType == "session_debit" {
			debits++
			require.Equal(t, int32(-1), row.SessionsDelta)
			require.NotEmpty(t, row.GroupName)
		}
	}
	require.Equal(t, 3, debits)
}

func TestPayments_AttendanceAbsentSickChargeTransitions(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, groupID := setupPaymentTestAthlete(t, ctx, suffix+"absick")

	paidAt := testTodayUTC()
	_, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindSessionsPurchase, PAmountCents: 200000,
		PPaidAt: paidAt, PMethod: RootPaymentMethodCash,
		PSessionsCount: sql.NullInt32{Int32: 4, Valid: true},
	})
	require.NoError(t, err)

	start := time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 13, 0, 0, 0, time.UTC)
	rule, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID: groupID, PRecurrence: "weekly", POnceDate: sql.NullTime{},
		PDaysOfWeek: []int32{testISOWeekday(paidAt)},
		PStartTime:  start, PEndTime: end, PUntilDate: sql.NullTime{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	sessionID, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID: groupID, PRuleID: rule.ID, POccurrenceDate: paidAt, PStartTime: start,
	})
	require.NoError(t, err)

	mark := func(status string) {
		t.Helper()
		_, err := testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
			PGroupID: groupID, PSessionID: sessionID,
			PMarks: []string{formatAttendanceMarkComposite(athleteID, status)},
		})
		require.NoError(t, err)
	}

	remaining := func() int32 {
		t.Helper()
		billing, err := testQueries.GetAthleteBillingV1(ctx, athleteID)
		require.NoError(t, err)
		return billing.SessionsRemaining
	}

	startRemaining := remaining()

	mark("present")
	require.Equal(t, startRemaining-1, remaining())

	mark("absent")
	require.Equal(t, startRemaining-1, remaining(), "present→absent must not restore session")

	mark("sick")
	require.Equal(t, startRemaining, remaining(), "billable→sick must restore session")

	mark("absent")
	require.Equal(t, startRemaining-1, remaining(), "sick→absent must debit session")

	mark("sick")
	require.Equal(t, startRemaining, remaining())

	mark("present")
	require.Equal(t, startRemaining-1, remaining(), "sick→present must debit session")
}

func TestPayments_AttendanceBatchChargeDoesNotLeakPrevStatus(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteFirst, groupID := setupPaymentTestAthlete(t, ctx, suffix+"batch1")
	athleteSecondRow, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Batch", PFirstName: suffix + "b",
		PBirthDate: time.Date(2012, 8, 8, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestAthletePhoneE164("+7911"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	athleteSecond := athleteSecondRow.ID
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: groupID, PAthleteID: athleteSecond})
	require.NoError(t, err)

	paidAt := testTodayUTC()
	_, err = testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athleteSecond, PKind: RootPaymentKindSessionsPurchase, PAmountCents: 150000,
		PPaidAt: paidAt, PMethod: RootPaymentMethodCash,
		PSessionsCount: sql.NullInt32{Int32: 3, Valid: true},
	})
	require.NoError(t, err)

	start := time.Date(2000, 1, 1, 18, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 19, 0, 0, 0, time.UTC)
	rule, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID: groupID, PRecurrence: "weekly", POnceDate: sql.NullTime{},
		PDaysOfWeek: []int32{testISOWeekday(paidAt)},
		PStartTime:  start, PEndTime: end, PUntilDate: sql.NullTime{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)
	sessionID, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID: groupID, PRuleID: rule.ID, POccurrenceDate: paidAt, PStartTime: start,
	})
	require.NoError(t, err)

	_, err = testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
		PGroupID: groupID, PSessionID: sessionID,
		PMarks: []string{formatAttendanceMarkComposite(athleteFirst, "present")},
	})
	require.NoError(t, err)

	billingBefore, err := testQueries.GetAthleteBillingV1(ctx, athleteSecond)
	require.NoError(t, err)

	_, err = testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
		PGroupID: groupID, PSessionID: sessionID,
		PMarks: []string{
			formatAttendanceMarkComposite(athleteFirst, "present"),
			formatAttendanceMarkComposite(athleteSecond, "present"),
		},
	})
	require.NoError(t, err)

	billingAfter, err := testQueries.GetAthleteBillingV1(ctx, athleteSecond)
	require.NoError(t, err)
	require.Equal(t, billingBefore.SessionsRemaining-1, billingAfter.SessionsRemaining,
		"second athlete first present in batch must debit despite first athlete already marked present")
}

func TestPayments_AthletePaymentAlertsSessionsLow(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, _ := setupPaymentTestAthlete(t, ctx, suffix+"pal")

	paidAt := testTodayUTC()
	_, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindSessionsPurchase, PAmountCents: 100000,
		PPaidAt: paidAt, PMethod: RootPaymentMethodCash,
		PSessionsCount: sql.NullInt32{Int32: 2, Valid: true},
	})
	require.NoError(t, err)

	alerts, err := testQueries.GetAthletePaymentAlertsV1(ctx, []int64{athleteID})
	require.NoError(t, err)
	require.NotEmpty(t, alerts)
}

func TestPayments_OverviewSessionsSegments(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, _ := setupPaymentTestAthlete(t, ctx, suffix+"ov")

	paidAt := testTodayUTC()
	_, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindSessionsPurchase, PAmountCents: 100000,
		PPaidAt: paidAt, PMethod: RootPaymentMethodCash,
		PSessionsCount: sql.NullInt32{Int32: 2, Valid: true},
	})
	require.NoError(t, err)

	overview, err := testQueries.GetPaymentsOverviewV1(ctx, GetPaymentsOverviewV1Params{PIncludeInactive: false})
	require.NoError(t, err)
	var foundLow bool
	for _, row := range overview {
		if row.AthleteID == athleteID && row.Segment == "sessions_low" {
			foundLow = true
		}
	}
	require.True(t, foundLow)
}
