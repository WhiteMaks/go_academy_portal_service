package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGroupCoachesV1_CreateWithTwoCoachesAndFilters(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	specID := testCreateSpecialization(t, ctx, "GC "+suffix)
	coachA, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName: "Lead", PFirstName: suffix + "A", PBirthDate: time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestPhoneE164("+7940"), PSpecializationIds: []int64{specID},
	})
	require.NoError(t, err)
	coachB, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName: "Assist", PFirstName: suffix + "B", PBirthDate: time.Date(1986, 2, 2, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestPhoneE164("+7941"), PSpecializationIds: []int64{specID},
	})
	require.NoError(t, err)

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "GC Br " + suffix, PAddress: "Addr", PNote: sql.NullString{},
	})
	require.NoError(t, err)
	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "GC Hall " + suffix, PSubtitle: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName:             "GC Group " + suffix,
		PCoachIds:         []int64{coachA.ID, coachB.ID},
		PHallID:           hall.ID,
		PSpecializationID: specID,
		PAgeLabel:         sql.NullString{},
		PNote:             sql.NullString{},
	})
	require.NoError(t, err)

	got, err := testQueries.GetGroupV1(ctx, group.ID)
	require.NoError(t, err)
	require.Equal(t, []int64{coachA.ID, coachB.ID}, got.CoachIds)
	require.Len(t, got.CoachLastNames, 2)

	coachID := coachB.ID
	list, err := testQueries.GetGroupsV1(ctx, GetGroupsV1Params{
		PCoachID: sql.NullInt64{Int64: coachID, Valid: true},
		PLimit:   sql.NullInt32{Int32: 20, Valid: true},
		POffset:  sql.NullInt32{},
	})
	require.NoError(t, err)
	require.NotEmpty(t, list)
	require.Equal(t, group.ID, list[0].ID)

	coaches, err := testQueries.GetCoachesV1(ctx, GetCoachesV1Params{
		PLimit: sql.NullInt32{Int32: 20, Valid: true},
	})
	require.NoError(t, err)
	var groupsCountB int64
	for _, c := range coaches {
		if c.ID == coachB.ID {
			groupsCountB = c.GroupsCount
			break
		}
	}
	require.GreaterOrEqual(t, groupsCountB, int64(1))

	count, err := testQueries.CountGroupsV1(ctx, CountGroupsV1Params{
		PQ: sql.NullString{String: coachB.LastName, Valid: true},
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, count, int64(1))
}

func TestGroupCoachesV1_UpdateReplaceAll(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	specID := testCreateSpecialization(t, ctx, "GC2 "+suffix)
	coachA, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName: "UpdA", PFirstName: suffix, PBirthDate: time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestPhoneE164("+7942"), PSpecializationIds: []int64{specID},
	})
	require.NoError(t, err)
	coachB, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName: "UpdB", PFirstName: suffix, PBirthDate: time.Date(1986, 2, 2, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestPhoneE164("+7943"), PSpecializationIds: []int64{specID},
	})
	require.NoError(t, err)

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "Br " + suffix, PAddress: "Addr", PNote: sql.NullString{},
	})
	require.NoError(t, err)
	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "Hall " + suffix, PSubtitle: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "Upd G " + suffix, PCoachIds: []int64{coachA.ID}, PHallID: hall.ID,
		PSpecializationID: specID, PAgeLabel: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	_, err = testQueries.UpdateGroupV1(ctx, UpdateGroupV1Params{
		PID: group.ID, PName: group.Name, PCoachIds: []int64{coachB.ID},
		PSpecializationID: specID, PActivityStatus: "active",
		PAgeLabel: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	got, err := testQueries.GetGroupV1(ctx, group.ID)
	require.NoError(t, err)
	require.Equal(t, []int64{coachB.ID}, got.CoachIds)
}
