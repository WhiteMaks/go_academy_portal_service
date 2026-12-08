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

func TestGroupScheduleRuleV1_CreateAndListWeekly(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	specID := testCreateSpecialization(t, ctx, "MMA "+suffix)
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "Sched",
		PFirstName:         suffix,
		PBirthDate:         time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone:             "+7900" + time.Now().UTC().Format("15040599"),
		PPatronymic:        sql.NullString{},
		PSpecializationIds: []int64{specID},
		PNote:              sql.NullString{},
	})
	require.NoError(t, err, "create coach")

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName:    "Br " + suffix,
		PAddress: "Addr",
		PNote:    sql.NullString{},
	})
	require.NoError(t, err, "create branch")

	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID,
		PName:     "Hall " + suffix,
		PSubtitle: sql.NullString{},
		PNote:     sql.NullString{},
	})
	require.NoError(t, err, "create hall")

	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName:             "Group " + suffix,
		PCoachIds:         []int64{coach.ID},
		PHallID:           hall.ID,
		PSpecializationID: specID,
		PAgeLabel:         sql.NullString{},
		PNote:             sql.NullString{},
	})
	require.NoError(t, err, "create group")

	start := time.Date(2000, 1, 1, 15, 0, 0, 0, time.UTC)
	end := time.Date(2000, 1, 1, 17, 0, 0, 0, time.UTC)

	created, err := testQueries.CreateGroupScheduleRuleV1(ctx, CreateGroupScheduleRuleV1Params{
		PGroupID:    group.ID,
		PRecurrence: "weekly",
		POnceDate:   sql.NullTime{},
		PDaysOfWeek: []int32{1, 3, 5},
		PStartTime:  start,
		PEndTime:    end,
		PUntilDate:  sql.NullTime{},
		PNote:       sql.NullString{},
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			t.Fatalf("create schedule rule: code=%s message=%s detail=%s", pqErr.Code, pqErr.Message, pqErr.Detail)
		}
		t.Fatalf("create schedule rule: %v", err)
	}
	require.Equal(t, RootGroupScheduleRecurrenceWeekly, created.Recurrence)
	require.Equal(t, []int32{1, 3, 5}, created.DaysOfWeek)

	list, err := testQueries.GetGroupScheduleRulesV1(ctx, group.ID)
	require.NoError(t, err, "list schedule rules")
	require.Len(t, list, 1)
	require.Equal(t, created.ID, list[0].ID)
}
