package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestGetGroupMemberCandidatesV1_FiltersAndSort(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()
	group := testCreateGroupForMemberBilling(t, ctx, suffix)

	member, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "InGroup" + suffix, PFirstName: "One", PBirthDate: time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7940"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	_, err = testQueries.AddGroupMemberV1(ctx, AddGroupMemberV1Params{PGroupID: group.ID, PAthleteID: member.ID})
	require.NoError(t, err)

	older, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Zzz" + suffix, PFirstName: "Older", PBirthDate: time.Date(2013, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7941"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	newer, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Aaa" + suffix, PFirstName: "Newer", PBirthDate: time.Date(2014, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7942"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	inactive, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Inactive" + suffix, PFirstName: "X", PBirthDate: time.Date(2011, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7943"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	_, err = testQueries.UpdateAthleteV1(ctx, UpdateAthleteV1Params{
		PID: inactive.ID, PLastName: inactive.LastName, PFirstName: inactive.FirstName,
		PBirthDate: inactive.BirthDate, PPhone: inactive.Phone, PActivityStatus: "inactive",
	})
	require.NoError(t, err)

	archived, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Archived" + suffix, PFirstName: "Y", PBirthDate: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7944"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	_, err = testDatabase.ExecContext(ctx, `UPDATE root.athletes SET archived_at = now() WHERE id = $1`, archived.ID)
	require.NoError(t, err)

	firstPage, err := testQueries.GetGroupMemberCandidatesV1(ctx, GetGroupMemberCandidatesV1Params{
		PGroupID: group.ID,
		PLimit:   sql.NullInt32{Int32: groupMemberCandidatesPageSize, Valid: true},
		POffset:  sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	for _, row := range firstPage {
		require.NotEqual(t, member.ID, row.ID)
		require.NotEqual(t, inactive.ID, row.ID)
		require.NotEqual(t, archived.ID, row.ID)
	}

	indices := testIndexGroupMemberCandidates(t, ctx, group.ID, newer.ID, older.ID)
	idxNewer, okNewer := indices[newer.ID]
	idxOlder, okOlder := indices[older.ID]
	require.True(t, okNewer, "newer athlete must be in recent candidates")
	require.True(t, okOlder, "older athlete must be in recent candidates")
	require.Less(t, idxNewer, idxOlder, "recent sort: newer created_at must appear before older")

	total, err := testQueries.CountGroupMemberCandidatesV1(ctx, CountGroupMemberCandidatesV1Params{PGroupID: group.ID})
	require.NoError(t, err)
	require.GreaterOrEqual(t, total, int64(2))

	searchPhone := newer.Phone.String
	found, err := testQueries.GetGroupMemberCandidatesV1(ctx, GetGroupMemberCandidatesV1Params{
		PGroupID: group.ID,
		PQ:       sql.NullString{String: searchPhone, Valid: true},
		PLimit:   sql.NullInt32{Int32: 20, Valid: true},
		POffset:  sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.Len(t, found, 1)
	require.Equal(t, newer.ID, found[0].ID)

	_, err = testQueries.GetGroupMemberCandidatesV1(ctx, GetGroupMemberCandidatesV1Params{
		PGroupID: 999999999,
		PLimit:   sql.NullInt32{Int32: 5, Valid: true},
		POffset:  sql.NullInt32{Valid: true},
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.ErrorAs(t, err, &pqErr)
	require.Equal(t, PgErrNoDataFound, pqErr.Code)

	_, err = testQueries.GetGroupMemberCandidatesV1(ctx, GetGroupMemberCandidatesV1Params{
		PGroupID: group.ID,
		PLimit:   sql.NullInt32{Int32: 21, Valid: true},
		POffset:  sql.NullInt32{Valid: true},
	})
	require.Error(t, err)
	require.ErrorAs(t, err, &pqErr)
	require.Equal(t, PgErrInvalidParameterValue, pqErr.Code)
}
