package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestSpecializationV1_CRUDAndDuplicate(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	name := "Каратэ " + suffix

	created, err := testQueries.CreateSpecializationV1(ctx, name)
	require.NoError(t, err)
	require.NotZero(t, created.ID)

	_, err = testQueries.CreateSpecializationV1(ctx, name)
	require.Error(t, err)
	var pqErr *pq.Error
	require.ErrorAs(t, err, &pqErr)
	require.Equal(t, PgErrUniqueViolation, pqErr.Code)

	got, err := testQueries.GetSpecializationV1(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, name, got.Name)

	updated, err := testQueries.UpdateSpecializationV1(ctx, UpdateSpecializationV1Params{
		PID:             created.ID,
		PName:           name + " updated",
		PActivityStatus: "inactive",
		PArchive:        sql.NullBool{Bool: true, Valid: true},
	})
	require.NoError(t, err)
	require.True(t, updated.ArchivedAt.Valid)

	restored, err := testQueries.UpdateSpecializationV1(ctx, UpdateSpecializationV1Params{
		PID:             created.ID,
		PName:           name + " updated",
		PActivityStatus: "inactive",
		PArchive:        sql.NullBool{Bool: false, Valid: true},
	})
	require.NoError(t, err)
	require.False(t, restored.ArchivedAt.Valid)

	gotAfterRestore, err := testQueries.GetSpecializationV1(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, name+" updated", gotAfterRestore.Name)
}

func TestSpecializationsV1_ListAndCount(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	name := "ListSpec " + suffix

	created, err := testQueries.CreateSpecializationV1(ctx, name)
	require.NoError(t, err)

	cnt, err := testQueries.CountSpecializationsV1(ctx, CountSpecializationsV1Params{
		PQ: sql.NullString{String: suffix, Valid: true},
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, int64(1))

	rows, err := testQueries.GetSpecializationsV1(ctx, GetSpecializationsV1Params{
		PQ:     sql.NullString{String: suffix, Valid: true},
		PLimit: sql.NullInt32{Int32: 20, Valid: true}, POffset: sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.NotEmpty(t, rows)
	var found bool
	for _, row := range rows {
		if row.ID == created.ID {
			found = true
			require.Equal(t, name, row.Name)
		}
	}
	require.True(t, found)
}

func TestGroupV1_RequiresSpecializationID(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	specID := testCreateSpecialization(t, ctx, "Kick "+suffix)

	coach, err := testQueries.CreateCoachV1(ctx, CreateCoachV1Params{
		PLastName:          "Coach",
		PFirstName:         suffix,
		PPhone:             uniqueTestPhoneE164("+7908"),
		PSpecializationIds: []int64{specID},
		PBirthDate:         time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	require.NoError(t, err)

	branch, err := testQueries.CreateBranchV1(ctx, CreateBranchV1Params{
		PName: "Br " + suffix, PAddress: "Addr",
	})
	require.NoError(t, err)
	hall, err := testQueries.CreateHallV1(ctx, CreateHallV1Params{
		PBranchID: branch.ID, PName: "Hall " + suffix,
	})
	require.NoError(t, err)

	group, err := testQueries.CreateGroupV1(ctx, CreateGroupV1Params{
		PName: "Group " + suffix, PCoachIds: []int64{coach.ID}, PHallID: hall.ID,
		PSpecializationID: specID,
	})
	require.NoError(t, err)
	require.Equal(t, specID, group.SpecializationID)
}
