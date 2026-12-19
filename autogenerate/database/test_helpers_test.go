package database

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/WhiteMaks/go_academy_portal_service/util"
	"github.com/stretchr/testify/require"
)

func testCreateSpecialization(t *testing.T, ctx context.Context, name string) int64 {
	t.Helper()
	spec, err := testQueries.CreateSpecializationV1(ctx, name)
	require.NoError(t, err)
	return spec.ID
}

func randomTestSuffix() string {
	return util.RandomString(8)
}

func uniqueTestPhoneE164(prefix string) string {
	return fmt.Sprintf("%s%09d", prefix, time.Now().UnixNano()%1_000_000_000)
}

// testGetCoachByPhone загружает ровно одного тренера по E.164 — не полагается на первую страницу общего list.
func testGetCoachByPhone(t *testing.T, ctx context.Context, phone string) GetCoachesV1Row {
	t.Helper()
	rows, err := testQueries.GetCoachesV1(ctx, GetCoachesV1Params{
		PQ:      sql.NullString{String: phone, Valid: true},
		PLimit:  sql.NullInt32{Int32: 20, Valid: true},
		POffset: sql.NullInt32{Int32: 0, Valid: true},
	})
	require.NoError(t, err)
	require.Len(t, rows, 1, "expected exactly one coach for phone %s", phone)
	return rows[0]
}

func testRequireGroupIDInList(t *testing.T, groups []GetGroupsV1Row, groupID int64) {
	t.Helper()
	for _, g := range groups {
		if g.ID == groupID {
			return
		}
	}
	require.Failf(t, "group not in list", "group id %d not among %d rows", groupID, len(groups))
}

const groupMemberCandidatesPageSize int32 = 20

// testIndexGroupMemberCandidates постранично ищет спортсменов в общем списке кандидатов (пустой q).
func testIndexGroupMemberCandidates(
	t *testing.T,
	ctx context.Context,
	groupID int64,
	athleteIDs ...int64,
) map[int64]int {
	t.Helper()
	indexByID := make(map[int64]int, len(athleteIDs))
	for offset := int32(0); ; offset += groupMemberCandidatesPageSize {
		page, err := testQueries.GetGroupMemberCandidatesV1(ctx, GetGroupMemberCandidatesV1Params{
			PGroupID: groupID,
			PLimit:   sql.NullInt32{Int32: groupMemberCandidatesPageSize, Valid: true},
			POffset:  sql.NullInt32{Int32: offset, Valid: true},
		})
		require.NoError(t, err)
		if len(page) == 0 {
			break
		}
		for i, row := range page {
			globalIndex := int(offset) + i
			for _, id := range athleteIDs {
				if row.ID == id {
					indexByID[id] = globalIndex
				}
			}
		}
		if len(indexByID) == len(athleteIDs) {
			return indexByID
		}
		if len(page) < int(groupMemberCandidatesPageSize) {
			break
		}
	}
	return indexByID
}

func testAthletePhone(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func uniqueTestAthletePhoneE164(prefix string) sql.NullString {
	return testAthletePhone(uniqueTestPhoneE164(prefix))
}

// testTodayUTC — календарный «сегодня» для платежей/подписок (valid_until >= CURRENT_DATE).
func testTodayUTC() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// testISOWeekday — как extract(isodow ...) в Postgres (пн=1 … вс=7).
func testISOWeekday(d time.Time) int32 {
	if d.Weekday() == time.Sunday {
		return 7
	}
	return int32(d.Weekday())
}
