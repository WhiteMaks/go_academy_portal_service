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

func TestGroupAttendanceV1_GetPutUpsertAndMembership(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	specID := testCreateSpecialization(t, ctx, "Karate "+suffix)
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "Att",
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
		PName:             "Group " + suffix,
		PCoachID:          coach.ID,
		PHallID:           hall.ID,
		PSpecializationID: specID,
		PAgeLabel:         sql.NullString{},
		PNote:             sql.NullString{},
	})
	require.NoError(t, err)

	_, err = testQueries.SetGroupPricingV1(ctx, SetGroupPricingV1Params{
		PGroupID: group.ID, PMonthlyDefaultCents: 300000, PSessionDefaultCents: 50000,
		PEffectiveFrom: sql.NullTime{Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Valid: true},
	})
	require.NoError(t, err)

	start := time.Date(2000, 1, 1, 10, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 11, 0, 0, 0, time.UTC)
	rule, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID:    group.ID,
		PRecurrence: "weekly",
		POnceDate:   sql.NullTime{},
		PDaysOfWeek: []int32{2},
		PStartTime:  start,
		PEndTime:    end,
		PUntilDate:  sql.NullTime{},
		PNote:       sql.NullString{},
	})
	require.NoError(t, err)

	occurrenceDate := time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC) // Tuesday ISO 2

	sessionID, err := testQueries.EnsureTrainingSessionV1(ctx, EnsureTrainingSessionV1Params{
		PGroupID:        group.ID,
		PRuleID:         rule.ID,
		POccurrenceDate: occurrenceDate,
		PStartTime:      start,
	})
	require.NoError(t, err)
	require.Greater(t, sessionID, int64(0))

	athleteA, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:  "One",
		PFirstName: suffix,
		PBirthDate: time.Date(2012, 5, 5, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestPhoneE164("+7902"),
	})
	require.NoError(t, err)

	athleteB, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:  "Two",
		PFirstName: suffix,
		PBirthDate: time.Date(2013, 6, 6, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestPhoneE164("+7903"),
	})
	require.NoError(t, err)

	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{
		PGroupID:   group.ID,
		PAthleteID: athleteA.ID,
	})
	require.NoError(t, err)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{
		PGroupID:   group.ID,
		PAthleteID: athleteB.ID,
	})
	require.NoError(t, err)

	athleteC, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName:  "Three",
		PFirstName: suffix,
		PBirthDate: time.Date(2014, 7, 7, 0, 0, 0, 0, time.UTC),
		PPhone:     uniqueTestPhoneE164("+7904"),
	})
	require.NoError(t, err)

	empty, err := testQueries.GetGroupAttendanceV1(ctx, GetGroupAttendanceV1Params{
		PGroupID:   group.ID,
		PSessionID: sessionID,
	})
	require.NoError(t, err)
	require.Empty(t, empty)

	saved, err := testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
		PGroupID:   group.ID,
		PSessionID: sessionID,
		PMarks: []string{
			formatAttendanceMarkComposite(athleteA.ID, "present"),
		},
	})
	require.NoError(t, err)
	require.NotEmpty(t, saved)
	require.Equal(t, "mark", saved[0].ItemType)
	require.Equal(t, string(RootAttendanceStatusPresent), saved[0].Status)

	updated, err := testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
		PGroupID:   group.ID,
		PSessionID: sessionID,
		PMarks: []string{
			formatAttendanceMarkComposite(athleteA.ID, "present"),
			formatAttendanceMarkComposite(athleteB.ID, "absent"),
		},
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(updated), 2)

	loaded, err := testQueries.GetGroupAttendanceV1(ctx, GetGroupAttendanceV1Params{
		PGroupID:   group.ID,
		PSessionID: sessionID,
	})
	require.NoError(t, err)
	require.Len(t, loaded, 2)

	_, err = testQueries.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{
		PGroupID:   group.ID,
		PSessionID: sessionID,
		PMarks:     []string{formatAttendanceMarkComposite(athleteC.ID, "present")},
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.True(t, errors.As(err, &pqErr))
	require.Equal(t, pq.ErrorCode("22023"), pqErr.Code)
}

func formatAttendanceMarkComposite(athleteID int64, status string) string {
	return fmt.Sprintf("(%d,%s)", athleteID, status)
}

func uniqueTestPhoneE164(prefix string) string {
	return fmt.Sprintf("%s%09d", prefix, time.Now().UnixNano()%1_000_000_000)
}
