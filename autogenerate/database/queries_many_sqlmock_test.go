package database

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

type manyQueryCall func(context.Context, *Queries) error

func manyQueryCases() []struct {
	name string
	call manyQueryCall
} {
	return []struct {
		name string
		call manyQueryCall
	}{
		{"GetAthletesV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetAthletesV1(ctx, GetAthletesV1Params{})
			return err
		}},
		{"ListAthleteMemberGroupsV1", func(ctx context.Context, q *Queries) error {
			_, err := q.ListAthleteMemberGroupsV1(ctx, 1)
			return err
		}},
		{"GetAttendanceSessionsSummaryV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetAttendanceSessionsSummaryV1(ctx, time.Now().UTC())
			return err
		}},
		{"ListGroupTrainingSessionsV1", func(ctx context.Context, q *Queries) error {
			now := time.Now().UTC()
			_, err := q.ListGroupTrainingSessionsV1(ctx, ListGroupTrainingSessionsV1Params{PGroupID: 1, PFrom: now, PTo: now})
			return err
		}},
		{"GetGroupAttendanceV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetGroupAttendanceV1(ctx, GetGroupAttendanceV1Params{PGroupID: 1, PSessionID: 1})
			return err
		}},
		{"UpsertGroupAttendanceV1", func(ctx context.Context, q *Queries) error {
			_, err := q.UpsertGroupAttendanceV1(ctx, UpsertGroupAttendanceV1Params{PGroupID: 1, PSessionID: 1})
			return err
		}},
		{"ListActiveAthleteSubscriptionsV1", func(ctx context.Context, q *Queries) error {
			_, err := q.ListActiveAthleteSubscriptionsV1(ctx, 1)
			return err
		}},
		{"ListAthleteBillingTimelineV1", func(ctx context.Context, q *Queries) error {
			_, err := q.ListAthleteBillingTimelineV1(ctx, ListAthleteBillingTimelineV1Params{PAthleteID: 1, PLimit: 10})
			return err
		}},
		{"ListAthletePaymentRecordsTailV1", func(ctx context.Context, q *Queries) error {
			_, err := q.ListAthletePaymentRecordsTailV1(ctx, ListAthletePaymentRecordsTailV1Params{PAthleteID: 1})
			return err
		}},
		{"GetBranchesV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetBranchesV1(ctx, GetBranchesV1Params{})
			return err
		}},
		{"GetCoachesV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetCoachesV1(ctx, GetCoachesV1Params{})
			return err
		}},
		{"GetDashboardBirthdaysV1", func(ctx context.Context, q *Queries) error {
			now := time.Now().UTC()
			_, err := q.GetDashboardBirthdaysV1(ctx, GetDashboardBirthdaysV1Params{PAnchorDate: now, PWindowDays: 4})
			return err
		}},
		{"GetGroupMemberCandidatesV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetGroupMemberCandidatesV1(ctx, GetGroupMemberCandidatesV1Params{PGroupID: 1})
			return err
		}},
		{"GetAthleteLinkedPeerCandidatesV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetAthleteLinkedPeerCandidatesV1(ctx, GetAthleteLinkedPeerCandidatesV1Params{PAthleteID: 1})
			return err
		}},
		{"CountAthleteLinkedPeerCandidatesV1", func(ctx context.Context, q *Queries) error {
			_, err := q.CountAthleteLinkedPeerCandidatesV1(ctx, CountAthleteLinkedPeerCandidatesV1Params{PAthleteID: 1})
			return err
		}},
		{"GetGroupMembersV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetGroupMembersV1(ctx, 1)
			return err
		}},
		{"GetGroupScheduleRulesV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetGroupScheduleRulesV1(ctx, 1)
			return err
		}},
		{"GetGroupsV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetGroupsV1(ctx, GetGroupsV1Params{})
			return err
		}},
		{"GetBranchHallsV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetBranchHallsV1(ctx, GetBranchHallsV1Params{PBranchID: 1})
			return err
		}},
		{"GetAthletePaymentAlertsV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetAthletePaymentAlertsV1(ctx, []int64{1})
			return err
		}},
		{"GetPaymentsOverviewV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetPaymentsOverviewV1(ctx, GetPaymentsOverviewV1Params{})
			return err
		}},
		{"GetScheduleEventsV1", func(ctx context.Context, q *Queries) error {
			now := time.Now().UTC()
			_, err := q.GetScheduleEventsV1(ctx, GetScheduleEventsV1Params{PFrom: now, PTo: now})
			return err
		}},
		{"GetSpecializationsV1", func(ctx context.Context, q *Queries) error {
			_, err := q.GetSpecializationsV1(ctx, GetSpecializationsV1Params{})
			return err
		}},
	}
}

func newSQLMockQueries(t *testing.T) (*Queries, sqlmock.Sqlmock, *sql.DB) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return New(db), mock, db
}

func TestManyQueries_QueryError(t *testing.T) {
	ctx := context.Background()
	for _, tc := range manyQueryCases() {
		t.Run(tc.name, func(t *testing.T) {
			q, mock, _ := newSQLMockQueries(t)
			mock.ExpectQuery(".*").WillReturnError(errors.New("query failed"))
			require.Error(t, tc.call(ctx, q))
		})
	}
}

func TestManyQueries_ScanError(t *testing.T) {
	ctx := context.Background()
	for _, tc := range manyQueryCases() {
		t.Run(tc.name, func(t *testing.T) {
			q, mock, _ := newSQLMockQueries(t)
			rows := sqlmock.NewRows([]string{"only_one_column"}).AddRow("x")
			mock.ExpectQuery(".*").WillReturnRows(rows)
			require.Error(t, tc.call(ctx, q))
		})
	}
}

func TestManyQueries_CloseError(t *testing.T) {
	ctx := context.Background()
	for _, tc := range manyQueryCases() {
		t.Run(tc.name, func(t *testing.T) {
			q, mock, _ := newSQLMockQueries(t)
			rows := validRowsForManyQuery(tc.name).CloseError(errors.New("close err"))
			mock.ExpectQuery(".*").WillReturnRows(rows)
			require.Error(t, tc.call(ctx, q))
		})
	}
}

func TestCreateAdminV1_SQLMockPaths(t *testing.T) {
	ctx := context.Background()
	t.Run("query_error", func(t *testing.T) {
		q, mock, _ := newSQLMockQueries(t)
		mock.ExpectQuery(".*").WillReturnError(errors.New("fail"))
		_, err := q.CreateAdminV1(ctx, CreateAdminV1Params{PUsername: "u", PPassword: "p"})
		require.Error(t, err)
	})
	t.Run("scan_error", func(t *testing.T) {
		q, mock, _ := newSQLMockQueries(t)
		rows := sqlmock.NewRows([]string{"bad"}).AddRow("only")
		mock.ExpectQuery(".*").WillReturnRows(rows)
		_, err := q.CreateAdminV1(ctx, CreateAdminV1Params{PUsername: "u", PPassword: "p"})
		require.Error(t, err)
	})
}

func TestCreateAdminV1_OnTestDatabase(t *testing.T) {
	ctx := context.Background()
	allowed, err := testQueries.IsAdminCreationAllowedV1(ctx)
	require.NoError(t, err)
	require.True(t, allowed.Valid)

	params := CreateAdminV1Params{
		PUsername: "cov-" + randomTestSuffix(),
		PPassword: "cov-secret",
	}
	_, err = testQueries.CreateAdminV1(ctx, params)
	if allowed.Bool {
		require.NoError(t, err)
		return
	}
	require.Error(t, err)
	var pqErr *pq.Error
	require.True(t, errors.As(err, &pqErr))
	require.Equal(t, PgErrNoDataFound, pqErr.Code)
}
