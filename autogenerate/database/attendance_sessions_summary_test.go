package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAttendanceSessionsSummaryV1_GroupWithoutScheduleNotListed(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	_, _, _, group := createAttendanceTestGroupFixtures(t, ctx, suffix)
	occurrenceDate := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)

	rows, err := testQueries.GetAttendanceSessionsSummaryV1(ctx, occurrenceDate)
	require.NoError(t, err)

	for _, row := range rows {
		require.NotEqual(t, group.ID, row.GroupID, "group without schedule rule must not appear")
	}
}

func TestAttendanceSessionsSummaryV1_CountsAndUnmarked(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	specID := testCreateSpecialization(t, ctx, "Karate "+suffix)
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "Sum",
		PFirstName:         suffix,
		PBirthDate:         time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:             uniqueTestPhoneE164("+7901"),
		PPatronymic:        sql.NullString{},
		PSpecializationIds: []int64{specID},
		PNote:              sql.NullString{},
	})
	require.NoError(t, err)

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName:    "Br " + suffix,
		PAddress: "Addr",
		PNote:    sql.NullString{},
	})
	require.NoError(t, err)

	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID,
		PName:     "Hall " + suffix,
		PSubtitle: sql.NullString{},
		PNote:     sql.NullString{},
	})
	require.NoError(t, err)

	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName:             "Summary Group " + suffix,
		PCoachIds:         []int64{coach.ID},
		PHallID:           hall.ID,
		PSpecializationID: specID,
		PAgeLabel:         sql.NullString{},
		PNote:             sql.NullString{},
	})
	require.NoError(t, err)

	start := time.Date(2000, 1, 1, 17, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 18, 30, 0, 0, time.UTC)
	rule, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID:    group.ID,
		PRecurrence: "weekly",
		PDaysOfWeek: []int32{2},
		PStartTime:  start,
		PEndTime:    end,
	})
	require.NoError(t, err)

	occurrenceDate := time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)

	sessionID, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID:        group.ID,
		PRuleID:         rule.ID,
		POccurrenceDate: occurrenceDate,
		PStartTime:      start,
	})
	require.NoError(t, err)

	athleteA, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "One", PFirstName: suffix,
		PBirthDate: time.Date(2012, 5, 5, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestAthletePhoneE164("+7902"),
	})
	require.NoError(t, err)
	athleteB, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Two", PFirstName: suffix,
		PBirthDate: time.Date(2013, 6, 6, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestAthletePhoneE164("+7903"),
	})
	require.NoError(t, err)
	athleteC, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Three", PFirstName: suffix,
		PBirthDate: time.Date(2014, 7, 7, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestAthletePhoneE164("+7904"),
	})
	require.NoError(t, err)
	for _, athleteID := range []int64{athleteA.ID, athleteB.ID, athleteC.ID} {
		_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{
			PGroupID: group.ID, PAthleteID: athleteID,
		})
		require.NoError(t, err)
	}
	athletes := []int64{athleteA.ID, athleteB.ID, athleteC.ID}

	_, err = testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
		PGroupID:   group.ID,
		PSessionID: sessionID,
		PMarks: []string{
			formatAttendanceMarkComposite(athletes[0], "present"),
			formatAttendanceMarkComposite(athletes[1], "absent"),
			formatAttendanceMarkComposite(athletes[2], "sick"),
		},
	})
	require.NoError(t, err)

	rows, err := testQueries.GetAttendanceSessionsSummaryV1(ctx, occurrenceDate)
	require.NoError(t, err)

	var found *GetAttendanceSessionsSummaryV1Row
	for i := range rows {
		if rows[i].SessionID == sessionID {
			found = &rows[i]
			break
		}
	}
	require.NotNil(t, found)
	require.Equal(t, group.ID, found.GroupID)
	require.Equal(t, int64(1), found.Present)
	require.Equal(t, int64(1), found.Absent)
	require.Equal(t, int64(1), found.Sick)
	require.Equal(t, int64(0), found.Unmarked)
	require.Contains(t, []string{"completed", "in_progress", "upcoming"}, found.SessionPhase)
}

func TestAttendanceSessionsSummaryV1_TwoSessionsSameGroupIndependent(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	coach, branch, hall, group := createAttendanceTestGroupFixtures(t, ctx, suffix)

	morningStart := time.Date(2000, 1, 1, 9, 0, 0, 0, time.UTC)
	morningEnd := time.Date(2000, 1, 1, 10, 0, 0, 0, time.UTC)
	eveningStart := time.Date(2000, 1, 1, 18, 0, 0, 0, time.UTC)
	eveningEnd := time.Date(2000, 1, 1, 19, 30, 0, 0, time.UTC)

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

	occurrenceDate := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC) // Wednesday

	sessionAM, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID: group.ID, PRuleID: ruleAM.ID, POccurrenceDate: occurrenceDate, PStartTime: morningStart,
	})
	require.NoError(t, err)
	sessionPM, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID: group.ID, PRuleID: rulePM.ID, POccurrenceDate: occurrenceDate, PStartTime: eveningStart,
	})
	require.NoError(t, err)
	require.NotEqual(t, sessionAM, sessionPM)

	athlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Slot", PFirstName: suffix,
		PBirthDate: time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestAthletePhoneE164("+7915"),
	})
	require.NoError(t, err)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: athlete.ID})
	require.NoError(t, err)

	_, err = testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
		PGroupID: group.ID, PSessionID: sessionAM,
		PMarks: []string{formatAttendanceMarkComposite(athlete.ID, "present")},
	})
	require.NoError(t, err)

	pmMarks, err := testQueries.GetGroupAttendanceV1(ctx, GetGroupAttendanceV1Params{
		PGroupID: group.ID, PSessionID: sessionPM,
	})
	require.NoError(t, err)
	require.Empty(t, pmMarks)

	rows, err := testQueries.GetAttendanceSessionsSummaryV1(ctx, occurrenceDate)
	require.NoError(t, err)

	var amRow, pmRow *GetAttendanceSessionsSummaryV1Row
	for i := range rows {
		if rows[i].GroupID != group.ID {
			continue
		}
		switch rows[i].SessionID {
		case sessionAM:
			amRow = &rows[i]
		case sessionPM:
			pmRow = &rows[i]
		}
	}
	require.NotNil(t, amRow)
	require.NotNil(t, pmRow)
	require.Equal(t, int64(1), amRow.Present)
	require.Equal(t, int64(0), pmRow.Present)
	require.Equal(t, int64(1), pmRow.Unmarked)
	_ = coach
	_ = branch
	_ = hall
}

func createAttendanceTestGroupFixtures(t *testing.T, ctx context.Context, suffix string) (RootCoach, RootBranch, RootHall, RootGroup) {
	t.Helper()
	specID := testCreateSpecialization(t, ctx, "MMA "+suffix)
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName: "C", PFirstName: suffix, PBirthDate: time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestPhoneE164("+7900"), PPatronymic: sql.NullString{},
		PSpecializationIds: []int64{specID}, PNote: sql.NullString{},
	})
	require.NoError(t, err)
	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "Br " + suffix, PAddress: "A", PNote: sql.NullString{},
	})
	require.NoError(t, err)
	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "H " + suffix, PSubtitle: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)
	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "G " + suffix, PCoachIds: []int64{coach.ID}, PHallID: hall.ID,
		PSpecializationID: specID, PAgeLabel: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)
	return coach, branch, hall, group
}
