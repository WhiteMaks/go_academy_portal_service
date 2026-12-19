package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestScheduleEventsV1_WeeklyExpansion(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	specID := testCreateSpecialization(t, ctx, "MMA "+suffix)
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "SchedEv",
		PFirstName:         suffix,
		PBirthDate:         time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:             uniqueTestPhoneE164("+7900"),
		PPatronymic:        sql.NullString{},
		PSpecializationIds: []int64{specID},
		PNote:              sql.NullString{},
	})
	require.NoError(t, err)

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName:    "BrEv " + suffix,
		PAddress: "Addr",
		PNote:    sql.NullString{},
	})
	require.NoError(t, err)

	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID,
		PName:     "HallEv " + suffix,
		PSubtitle: sql.NullString{},
		PNote:     sql.NullString{},
	})
	require.NoError(t, err)

	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName:             "GroupEv " + suffix,
		PCoachIds:         []int64{coach.ID},
		PHallID:           hall.ID,
		PSpecializationID: specID,
		PAgeLabel:         sql.NullString{},
		PNote:             sql.NullString{},
	})
	require.NoError(t, err)

	start := time.Date(2000, 1, 1, 15, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 16, 0, 0, 0, time.UTC)

	_, err = testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID:    group.ID,
		PRecurrence: "weekly",
		POnceDate:   sql.NullTime{},
		PDaysOfWeek: []int32{1, 3},
		PStartTime:  start,
		PEndTime:    end,
		PUntilDate:  sql.NullTime{},
		PNote:       sql.NullString{},
	})
	require.NoError(t, err)

	from := time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)

	events, err := testQueries.GetScheduleEventsV1(ctx, GetScheduleEventsV1Params{
		PFrom:           from,
		PTo:             to,
		PCoachID:        sql.NullInt64{Int64: coach.ID, Valid: true},
		PActivityStatus: sql.NullString{String: "active", Valid: true},
	})
	require.NoError(t, err)
	require.Len(t, events, 2, "expected Mon and Wed in ISO week starting 2026-11-24")

	for _, ev := range events {
		require.Equal(t, group.ID, ev.GroupID)
		require.Equal(t, RootGroupScheduleRecurrenceWeekly, ev.Recurrence)
	}
}

func TestScheduleEventsV1_UntilDateExcludesFuture(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	specID2 := testCreateSpecialization(t, ctx, "MMA2 "+suffix)
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "Until",
		PFirstName:         suffix,
		PBirthDate:         time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:             uniqueTestPhoneE164("+7901"),
		PPatronymic:        sql.NullString{},
		PSpecializationIds: []int64{specID2},
		PNote:              sql.NullString{},
	})
	require.NoError(t, err)

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName:    "BrUntil " + suffix,
		PAddress: "Addr",
		PNote:    sql.NullString{},
	})
	require.NoError(t, err)

	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID,
		PName:     "HallUntil " + suffix,
		PSubtitle: sql.NullString{},
		PNote:     sql.NullString{},
	})
	require.NoError(t, err)

	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName:             "GroupUntil " + suffix,
		PCoachIds:         []int64{coach.ID},
		PHallID:           hall.ID,
		PSpecializationID: specID2,
		PAgeLabel:         sql.NullString{},
		PNote:             sql.NullString{},
	})
	require.NoError(t, err)

	start := time.Date(2000, 1, 1, 10, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 11, 0, 0, 0, time.UTC)

	today := time.Now().UTC()
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	from := todayDate.AddDate(0, 0, -1)
	until := todayDate
	to := todayDate.AddDate(0, 0, 5)

	_, err = testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID:    group.ID,
		PRecurrence: "daily",
		POnceDate:   sql.NullTime{},
		PDaysOfWeek: nil,
		PStartTime:  start,
		PEndTime:    end,
		PUntilDate:  sql.NullTime{Time: until, Valid: true},
		PNote:       sql.NullString{},
	})
	require.NoError(t, err)

	events, err := testQueries.GetScheduleEventsV1(ctx, GetScheduleEventsV1Params{
		PFrom:           from,
		PTo:             to,
		PCoachID:        sql.NullInt64{Int64: coach.ID, Valid: true},
		PActivityStatus: sql.NullString{String: "active", Valid: true},
	})
	require.NoError(t, err)
	require.Len(t, events, 2, "daily until today inclusive from yesterday")
	for _, ev := range events {
		require.Equal(t, group.ID, ev.GroupID)
	}
}
