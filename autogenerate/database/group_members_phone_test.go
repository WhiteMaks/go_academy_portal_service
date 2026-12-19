package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGetGroupMembersV1_AthleteWithoutPhone(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	specID := testCreateSpecialization(t, ctx, "GmPhSpec "+suffix)
	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName: "GmPh", PFirstName: suffix, PBirthDate: time.Date(1985, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestPhoneE164("+7940"), PSpecializationIds: []int64{specID},
	})
	require.NoError(t, err)
	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "GmPhBr " + suffix, PAddress: "Addr", PNote: sql.NullString{},
	})
	require.NoError(t, err)
	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "GmPhHall " + suffix, PSubtitle: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)
	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "GmPhGroup " + suffix, PCoachIds: []int64{coach.ID}, PHallID: hall.ID,
		PSpecializationID: specID, PAgeLabel: sql.NullString{}, PNote: sql.NullString{},
	})
	require.NoError(t, err)

	athlete, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "NoPh", PFirstName: suffix, PBirthDate: time.Date(2012, 3, 1, 0, 0, 0, 0, time.UTC),
		PPhone: sql.NullString{}, PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	require.False(t, athlete.Phone.Valid)

	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: athlete.ID})
	require.NoError(t, err)

	members, err := testQueries.GetGroupMembersV1(ctx, group.ID)
	require.NoError(t, err)
	require.Len(t, members, 1)
	require.Equal(t, athlete.ID, members[0].AthleteID)
	require.Equal(t, "", members[0].Phone)
}
