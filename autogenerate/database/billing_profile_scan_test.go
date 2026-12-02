package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetAthleteBillingProfileV1_Scan(t *testing.T) {
	ctx := context.Background()
	_, err := testQueries.GetAthleteBillingProfileV1(ctx, 11)
	require.NoError(t, err)
}
