package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func formatTrainingSessionSlotComposite(ruleID int64, occurrenceDate time.Time, start time.Time) string {
	return fmt.Sprintf("(%d,%s,%s)", ruleID, occurrenceDate.Format("2006-01-02"), start.Format("15:04:05"))
}

func futureClubDate(t *testing.T, daysAhead int) time.Time {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Moscow")
	require.NoError(t, err)
	now := time.Now().In(loc)
	d := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, daysAhead)
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
}

func createCancellationTestGroupWithDailyRule(t *testing.T, ctx context.Context, suffix string) (RootGroup, RootGroupScheduleRule, time.Time, time.Time) {
	t.Helper()
	specID := testCreateSpecialization(t, ctx, "Cancel "+suffix)
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "C",
		PFirstName:         suffix,
		PBirthDate:         time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:             uniqueTestPhoneE164("+7910"),
		PPatronymic:        sql.NullString{},
		PSpecializationIds: []int64{specID},
		PNote:              sql.NullString{},
	})
	require.NoError(t, err)
	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "Br " + suffix, PAddress: "A", PNote: sql.NullString{},
	})
	require.NoError(t, err)
	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{PBranchID: branch.ID, PName: "H " + suffix})
	require.NoError(t, err)
	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName:             suffix,
		PCoachIds:         []int64{coach.ID},
		PHallID:           hall.ID,
		PSpecializationID: specID,
		PAgeLabel:         sql.NullString{},
		PNote:             sql.NullString{},
	})
	require.NoError(t, err)
	start := time.Date(2000, 1, 1, 10, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 11, 0, 0, 0, time.UTC)
	rule, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID:    group.ID,
		PRecurrence: "daily",
		POnceDate:   sql.NullTime{},
		PDaysOfWeek: nil,
		PStartTime:  start,
		PEndTime:    end,
		PUntilDate:  sql.NullTime{},
		PNote:       sql.NullString{},
	})
	require.NoError(t, err)
	return group, rule, start, end
}

func TestTrainingSessionCancellationsV1_CancelRestoreScheduleAndList(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	group, rule, start, _ := createCancellationTestGroupWithDailyRule(t, ctx, suffix)
	occurrence := futureClubDate(t, 10)

	err := testQueries.CancelTrainingSessionsV1(ctx, CancelTrainingSessionsV1Params{
		PGroupID: group.ID,
		PSlots:   []string{formatTrainingSessionSlotComposite(rule.ID, occurrence, start)},
	})
	require.NoError(t, err)

	events, err := testQueries.GetScheduleEventsV1(ctx, GetScheduleEventsV1Params{
		PFrom: occurrence, PTo: occurrence,
	})
	require.NoError(t, err)
	var cancelled bool
	for _, ev := range events {
		if ev.GroupID == group.ID && ev.RuleID == rule.ID {
			cancelled = interfaceToBoolTest(ev.Cancelled)
		}
	}
	require.True(t, cancelled)

	rows, err := testQueries.ListGroupTrainingSessionsV1(ctx, ListGroupTrainingSessionsV1Params{
		PGroupID: group.ID, PFrom: occurrence, PTo: occurrence,
	})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "cancelled", rows[0].Status)

	err = testQueries.CancelTrainingSessionsV1(ctx, CancelTrainingSessionsV1Params{
		PGroupID: group.ID,
		PSlots:   []string{formatTrainingSessionSlotComposite(rule.ID, occurrence, start)},
	})
	require.NoError(t, err)

	err = testQueries.RestoreTrainingSessionsV1(ctx, RestoreTrainingSessionsV1Params{
		PGroupID: group.ID,
		PSlots:   []string{formatTrainingSessionSlotComposite(rule.ID, occurrence, start)},
	})
	require.NoError(t, err)
	rows, err = testQueries.ListGroupTrainingSessionsV1(ctx, ListGroupTrainingSessionsV1Params{
		PGroupID: group.ID, PFrom: occurrence, PTo: occurrence,
	})
	require.NoError(t, err)
	require.Equal(t, "scheduled", rows[0].Status)
}

func TestTrainingSessionCancellationsV1_PastDateRejected(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	group, rule, start, _ := createCancellationTestGroupWithDailyRule(t, ctx, suffix)
	past := futureClubDate(t, -1)
	err := testQueries.CancelTrainingSessionsV1(ctx, CancelTrainingSessionsV1Params{
		PGroupID: group.ID,
		PSlots:   []string{formatTrainingSessionSlotComposite(rule.ID, past, start)},
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.True(t, errors.As(err, &pqErr))
}

func TestAttendanceSessionsSummaryV1_CancelledWithoutPriorSessionHasSessionID(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	group, rule, start, _ := createCancellationTestGroupWithDailyRule(t, ctx, suffix)
	occurrence := futureClubDate(t, 14)

	err := testQueries.CancelTrainingSessionsV1(ctx, CancelTrainingSessionsV1Params{
		PGroupID: group.ID,
		PSlots:   []string{formatTrainingSessionSlotComposite(rule.ID, occurrence, start)},
	})
	require.NoError(t, err)

	summary, err := testQueries.GetAttendanceSessionsSummaryV1(ctx, occurrence)
	require.NoError(t, err)
	var cancelledRow *GetAttendanceSessionsSummaryV1Row
	for i := range summary {
		if summary[i].GroupID == group.ID {
			cancelledRow = &summary[i]
			break
		}
	}
	require.NotNil(t, cancelledRow, "cancelled slot must appear in sessions summary")
	require.True(t, interfaceToBoolTest(cancelledRow.Cancelled))
	require.Greater(t, cancelledRow.SessionID, int64(0))
}

func TestTrainingSessionCancellationsV1_AttendanceBlockedAndSummary(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	group, rule, start, _ := createCancellationTestGroupWithDailyRule(t, ctx, suffix)
	occurrence := futureClubDate(t, 12)

	sessionID, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID: group.ID, PRuleID: rule.ID, POccurrenceDate: occurrence, PStartTime: start,
	})
	require.NoError(t, err)

	athlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "A", PFirstName: suffix,
		PBirthDate: time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestAthletePhoneE164("+7920"),
	})
	require.NoError(t, err)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: athlete.ID})
	require.NoError(t, err)

	_, err = testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
		PGroupID: group.ID, PSessionID: sessionID,
		PMarks: []string{formatAttendanceMarkComposite(athlete.ID, "present")},
	})
	require.NoError(t, err)

	err = testQueries.CancelTrainingSessionsV1(ctx, CancelTrainingSessionsV1Params{
		PGroupID: group.ID,
		PSlots:   []string{formatTrainingSessionSlotComposite(rule.ID, occurrence, start)},
	})
	require.NoError(t, err)

	_, err = testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
		PGroupID: group.ID, PSessionID: sessionID,
		PMarks: []string{formatAttendanceMarkComposite(athlete.ID, "absent")},
	})
	require.Error(t, err)

	summary, err := testQueries.GetAttendanceSessionsSummaryV1(ctx, occurrence)
	require.NoError(t, err)
	var foundCancelled bool
	for _, row := range summary {
		if row.GroupID == group.ID {
			require.True(t, interfaceToBoolTest(row.Cancelled))
			require.Equal(t, "cancelled", row.SessionPhase)
			require.Equal(t, int64(0), row.Unmarked)
			foundCancelled = true
		}
	}
	require.True(t, foundCancelled)
}

func interfaceToBoolTest(value interface{}) bool {
	switch v := value.(type) {
	case bool:
		return v
	default:
		return false
	}
}
