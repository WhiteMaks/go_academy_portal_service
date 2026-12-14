package database

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

// Пустой успешный ответ :many — ветки без итерации (столбцы не сканируются).
func TestManyQueries_EmptySuccessRows(t *testing.T) {
	ctx := context.Background()
	for _, tc := range manyQueryCases() {
		t.Run(tc.name, func(t *testing.T) {
			q, mock, _ := newSQLMockQueries(t)
			mock.ExpectQuery(".*").WillReturnRows(sqlmock.NewRows([]string{"noop"}))
			require.NoError(t, tc.call(ctx, q))
		})
	}
}

func TestManyQueries_OneRowSuccess_ListAthleteMemberGroupsV1(t *testing.T) {
	q, mock, _ := newSQLMockQueries(t)
	mock.ExpectQuery(".*").WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow(int64(1), "grp"))
	rows, err := q.ListAthleteMemberGroupsV1(context.Background(), 1)
	require.NoError(t, err)
	require.Len(t, rows, 1)
}
