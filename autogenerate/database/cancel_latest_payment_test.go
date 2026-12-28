package database

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func recordAdjustment(t *testing.T, ctx context.Context, athleteID int64, sessions int32, note string) {
	t.Helper()
	_, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID:     athleteID,
		PKind:          RootPaymentKindAdjustment,
		PAmountCents:   0,
		PPaidAt:        testTodayUTC(),
		PMethod:        RootPaymentMethodCash,
		PSessionsCount: sql.NullInt32{Int32: sessions, Valid: true},
		PNote:          sql.NullString{String: note, Valid: note != ""},
	})
	require.NoError(t, err)
}

func TestCancelLatestAthletePaymentV1_EmptyHistory(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, _ := setupPaymentTestAthlete(t, ctx, suffix+"CancelEmpty")

	_, err := testQueries.CancelLatestAthletePaymentV1(ctx, athleteID)
	require.Error(t, err)
	var pqErr *pq.Error
	require.True(t, errors.As(err, &pqErr))
	require.Equal(t, PgErrInvalidParameterValue, pqErr.Code)
}

func TestCancelLatestAthletePaymentV1_LifoAdjustmentsAndMonthly(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, _ := setupPaymentTestAthlete(t, ctx, suffix+"Lifo")

	paidAt := testTodayUTC()
	_, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindMonthly, PAmountCents: 350000,
		PPaidAt: paidAt, PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)
	recordAdjustment(t, ctx, athleteID, 12, "plus")
	recordAdjustment(t, ctx, athleteID, -24, "minus")

	billing, err := testQueries.GetAthleteBillingV1(ctx, athleteID)
	require.NoError(t, err)
	require.Equal(t, int32(0), billing.SessionsRemaining)

	cancelRow, err := testQueries.CancelLatestAthletePaymentV1(ctx, athleteID)
	require.NoError(t, err)
	require.Equal(t, int32(-24), cancelRow.SessionsDelta)
	require.Equal(t, RootPaymentKindAdjustment, cancelRow.CancelledKind)
	require.Equal(t, int32(24), cancelRow.SessionsRemaining)

	cancelRow, err = testQueries.CancelLatestAthletePaymentV1(ctx, athleteID)
	require.NoError(t, err)
	require.Equal(t, int32(12), cancelRow.SessionsDelta)
	require.Equal(t, int32(12), cancelRow.SessionsRemaining)

	cancelRow, err = testQueries.CancelLatestAthletePaymentV1(ctx, athleteID)
	require.NoError(t, err)
	require.Equal(t, RootPaymentKindMonthly, cancelRow.CancelledKind)
	require.Equal(t, int32(0), cancelRow.SessionsRemaining)

	records, err := testQueries.ListAthletePaymentRecordsTailV1(ctx, ListAthletePaymentRecordsTailV1Params{
		PAthleteID: athleteID, PLimit: 10,
	})
	require.NoError(t, err)
	require.Empty(t, records)
}

func TestCancelLatestAthletePaymentV1_SessionsPurchase(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, _ := setupPaymentTestAthlete(t, ctx, suffix+"SessPurch")

	_, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindSessionsPurchase, PAmountCents: 250000,
		PPaidAt: testTodayUTC(), PMethod: RootPaymentMethodCash,
		PSessionsCount: sql.NullInt32{Int32: 5, Valid: true},
	})
	require.NoError(t, err)

	row, err := testQueries.CancelLatestAthletePaymentV1(ctx, athleteID)
	require.NoError(t, err)
	require.Equal(t, RootPaymentKindSessionsPurchase, row.CancelledKind)
	require.Equal(t, int32(0), row.SessionsRemaining)
}

func TestCancelLatestAthletePaymentV1_PartialBatchBlocked(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	athleteID, groupID := setupPaymentTestAthlete(t, ctx, suffix+"Partial")

	_, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: athleteID, PKind: RootPaymentKindSessionsPurchase, PAmountCents: 200000,
		PPaidAt: testTodayUTC(), PMethod: RootPaymentMethodCash,
		PSessionsCount: sql.NullInt32{Int32: 4, Valid: true},
	})
	require.NoError(t, err)

	start := time.Date(2000, 1, 1, 19, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 20, 0, 0, 0, time.UTC)
	paidAt := testTodayUTC()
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
		PMarks: []string{formatAttendanceMarkComposite(athleteID, "present")},
	})
	require.NoError(t, err)

	_, err = testQueries.CancelLatestAthletePaymentV1(ctx, athleteID)
	require.Error(t, err)
	var pqErr *pq.Error
	require.True(t, errors.As(err, &pqErr))
	require.Equal(t, PgErrInvalidParameterValue, pqErr.Code)
}

func TestCancelLatestAthletePaymentV1_FamilyMonthly(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	a1, a2, a3 := setupFamilyPaymentTriple(t, ctx, suffix+"FamCancel")

	_, err := testQueries.RecordPaymentV1(ctx, RecordPaymentV1Params{
		PAthleteID: a2, PKind: RootPaymentKindMonthly, PAmountCents: 1_300_000,
		PPaidAt: testTodayUTC(), PMethod: RootPaymentMethodCash,
		PMonthsCount: sql.NullInt32{Int32: 1, Valid: true},
	})
	require.NoError(t, err)

	row, err := testQueries.CancelLatestAthletePaymentV1(ctx, a2)
	require.NoError(t, err)
	require.Equal(t, int32(0), row.SessionsRemaining)

	for _, id := range []int64{a1, a2, a3} {
		billing, err := testQueries.GetAthleteBillingV1(ctx, id)
		require.NoError(t, err)
		require.Equal(t, int32(0), billing.SessionsRemaining)
		subs, err := testQueries.ListActiveAthleteSubscriptionsV1(ctx, id)
		require.NoError(t, err)
		require.Empty(t, subs)
	}
}
