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
