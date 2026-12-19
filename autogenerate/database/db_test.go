package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestQueries_WithTx_UsesSameInterface(t *testing.T) {
	ctx := context.Background()
	tx, err := testDatabase.BeginTx(ctx, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })

	q := testQueries.WithTx(tx)
	require.NotNil(t, q)

	specCount, err := q.CountSpecializationsV1(ctx, CountSpecializationsV1Params{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, specCount, int64(0))
}
