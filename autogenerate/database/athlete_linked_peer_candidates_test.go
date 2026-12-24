package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func testIndexAthleteLinkedPeerCandidates(
	t *testing.T,
	ctx context.Context,
	anchorID int64,
	targetIDs ...int64,
) map[int64]int {
	t.Helper()
	want := make(map[int64]struct{}, len(targetIDs))
	for _, id := range targetIDs {
		want[id] = struct{}{}
	}
	found := make(map[int64]int)
	for offset := int32(0); ; offset += groupMemberCandidatesPageSize {
		page, err := testQueries.GetAthleteLinkedPeerCandidatesV1(ctx, GetAthleteLinkedPeerCandidatesV1Params{
			PAthleteID: anchorID,
			PLimit:     sql.NullInt32{Int32: groupMemberCandidatesPageSize, Valid: true},
			POffset:    sql.NullInt32{Int32: offset, Valid: true},
		})
		require.NoError(t, err)
		for i, row := range page {
			if _, ok := want[row.ID]; ok {
				found[row.ID] = int(offset) + i
			}
		}
		if len(page) < int(groupMemberCandidatesPageSize) {
			break
		}
	}
	return found
}

func TestGetAthleteLinkedPeerCandidatesV1_FiltersAndSort(t *testing.T) {
	ctx := context.Background()
	suffix := randomTestSuffix()

	anchor, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Anchor" + suffix, PFirstName: "A", PBirthDate: time.Date(2012, 2, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7950"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	linked, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Linked" + suffix, PFirstName: "B", PBirthDate: time.Date(2012, 3, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7951"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	require.NoError(t, testQueries.LinkAthletePeerV1(ctx, LinkAthletePeerV1Params{
		PAthleteID: anchor.ID, PLinkedAthleteID: linked.ID,
	}))

	older, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Zzz" + suffix, PFirstName: "Older", PBirthDate: time.Date(2013, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7952"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	newer, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Aaa" + suffix, PFirstName: "Newer", PBirthDate: time.Date(2014, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7953"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)

	inactive, err := testQueries.CreateAthleteV1(ctx, CreateAthleteV1Params{
		PLastName: "Inactive" + suffix, PFirstName: "X", PBirthDate: time.Date(2011, 1, 1, 0, 0, 0, 0, time.UTC),
		PPhone: uniqueTestAthletePhoneE164("+7954"), PPatronymic: sql.NullString{},
	})
	require.NoError(t, err)
	_, err = testQueries.UpdateAthleteV1(ctx, UpdateAthleteV1Params{
		PID: inactive.ID, PLastName: inactive.LastName, PFirstName: inactive.FirstName,
		PBirthDate: inactive.BirthDate, PPhone: inactive.Phone, PActivityStatus: "inactive",
	})
	require.NoError(t, err)

	firstPage, err := testQueries.GetAthleteLinkedPeerCandidatesV1(ctx, GetAthleteLinkedPeerCandidatesV1Params{
		PAthleteID: anchor.ID,
		PLimit:     sql.NullInt32{Int32: groupMemberCandidatesPageSize, Valid: true},
		POffset:    sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	for _, row := range firstPage {
		require.NotEqual(t, anchor.ID, row.ID)
		require.NotEqual(t, linked.ID, row.ID)
		require.NotEqual(t, inactive.ID, row.ID)
	}

	indices := testIndexAthleteLinkedPeerCandidates(t, ctx, anchor.ID, newer.ID, older.ID)
	idxNewer, okNewer := indices[newer.ID]
	idxOlder, okOlder := indices[older.ID]
	require.True(t, okNewer)
	require.True(t, okOlder)
	require.Less(t, idxNewer, idxOlder)

	total, err := testQueries.CountAthleteLinkedPeerCandidatesV1(ctx, CountAthleteLinkedPeerCandidatesV1Params{
		PAthleteID: anchor.ID,
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, total, int64(2))

	found, err := testQueries.GetAthleteLinkedPeerCandidatesV1(ctx, GetAthleteLinkedPeerCandidatesV1Params{
		PAthleteID: anchor.ID,
		PQ:         sql.NullString{String: newer.Phone.String, Valid: true},
		PLimit:     sql.NullInt32{Int32: 20, Valid: true},
		POffset:    sql.NullInt32{Valid: true},
	})
	require.NoError(t, err)
	require.Len(t, found, 1)
	require.Equal(t, newer.ID, found[0].ID)

	_, err = testQueries.GetAthleteLinkedPeerCandidatesV1(ctx, GetAthleteLinkedPeerCandidatesV1Params{
		PAthleteID: 999999999,
		PLimit:     sql.NullInt32{Int32: 5, Valid: true},
		POffset:    sql.NullInt32{Valid: true},
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.ErrorAs(t, err, &pqErr)
	require.Equal(t, PgErrNoDataFound, pqErr.Code)
}
