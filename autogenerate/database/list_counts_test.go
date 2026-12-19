package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestListCountsV1_CoachesBranchesHalls(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	specID := testCreateSpecialization(t, ctx, "Counts "+suffix)

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "Br " + suffix, PAddress: "Addr " + suffix,
	})
	require.NoError(t, err)

	activeHall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "Active " + suffix,
	})
	require.NoError(t, err)
	inactiveHall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "Inactive " + suffix,
	})
	require.NoError(t, err)
	_, err = testQueries.UpdateHallV1(ctx, UpdateHallV1Params{
		PID: inactiveHall.ID, PName: inactiveHall.Name,
		PSubtitle: inactiveHall.Subtitle, PNote: inactiveHall.Note,
		PActivityStatus: "inactive",
	})
	require.NoError(t, err)

	archivedHall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "Archived " + suffix,
	})
	require.NoError(t, err)
	_, err = testDatabase.ExecContext(ctx,
		`UPDATE root.halls SET archived_at = now() WHERE id = $1`,
		archivedHall.ID,
	)
	require.NoError(t, err)

	phone := "+7900" + time.Now().UTC().Format("15040506")
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName: "Coach", PFirstName: suffix,
		PPhone: phone, PSpecializationIds: []int64{specID},
		PBirthDate: time.Date(1985, 6, 1, 0, 0, 0, 0, time.UTC),
	})
	require.NoError(t, err)

	activeGroup, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "G1 " + suffix, PCoachIds: []int64{coach.ID}, PHallID: activeHall.ID,
		PSpecializationID: specID,
	})
	require.NoError(t, err)
	inactiveGroup, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "G2 " + suffix, PCoachIds: []int64{coach.ID}, PHallID: activeHall.ID,
		PSpecializationID: specID,
	})
	require.NoError(t, err)
	_, err = testQueries.UpdateGroupV1(ctx, UpdateGroupV1Params{
		PID: inactiveGroup.ID, PName: inactiveGroup.Name,
		PCoachIds: []int64{coach.ID}, PSpecializationID: specID,
		PAgeLabel: inactiveGroup.AgeLabel, PNote: inactiveGroup.Note,
		PActivityStatus: "inactive",
	})
	require.NoError(t, err)
	archivedGroup, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "G3 " + suffix, PCoachIds: []int64{coach.ID}, PHallID: activeHall.ID,
		PSpecializationID: specID,
	})
	require.NoError(t, err)
	_ = activeGroup
	_, err = testDatabase.ExecContext(ctx,
		`UPDATE root.groups SET archived_at = now() WHERE id = $1`,
		archivedGroup.ID,
	)
	require.NoError(t, err)

	coaches, err := testQueries.GetCoachesV1(ctx, GetCoachesV1Params{
		PQ:      sql.NullString{String: phone, Valid: true},
		PLimit:  sql.NullInt32{Int32: 20, Valid: true},
		POffset: sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.Len(t, coaches, 1)
	require.Equal(t, int64(2), coaches[0].GroupsCount)

	branches, err := testQueries.GetBranchesV1(ctx, GetBranchesV1Params{
		PQ:      sql.NullString{String: suffix, Valid: true},
		PLimit:  sql.NullInt32{Int32: 20, Valid: true},
		POffset: sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.Len(t, branches, 1)
	require.Equal(t, int64(1), branches[0].HallsActive)
	require.Equal(t, int64(2), branches[0].HallsTotal)

	halls, err := testQueries.GetBranchHallsV1(ctx, GetBranchHallsV1Params{
		PBranchID: branch.ID,
		PLimit:    sql.NullInt32{Int32: 20, Valid: true},
		POffset:   sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.Len(t, halls, 2)

	var activeRow, inactiveRow GetBranchHallsV1Row
	for _, h := range halls {
		switch h.ID {
		case activeHall.ID:
			activeRow = h
		case inactiveHall.ID:
			inactiveRow = h
		}
	}
	require.Equal(t, int64(2), activeRow.GroupsCount)
	require.Equal(t, int64(0), inactiveRow.GroupsCount)
}
