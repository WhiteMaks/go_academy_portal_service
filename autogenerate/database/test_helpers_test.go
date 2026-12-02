package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func testCreateSpecialization(t *testing.T, ctx context.Context, name string) int64 {
	t.Helper()
	spec, err := testQueries.CreateSpecializationV1(ctx, name)
	require.NoError(t, err)
	return spec.ID
}
