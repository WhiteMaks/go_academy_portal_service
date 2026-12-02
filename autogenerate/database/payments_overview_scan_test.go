package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetPaymentsOverviewV1_Scan(t *testing.T) {
	ctx := context.Background()
	_, err := testQueries.GetPaymentsOverviewV1(ctx, GetPaymentsOverviewV1Params{PIncludeInactive: false})
	require.NoError(t, err)
}
