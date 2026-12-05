package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetGroupPricingV1_Scan(t *testing.T) {
	ctx := context.Background()
	_, err := testQueries.GetGroupPricingV1(ctx, 2)
	require.NoError(t, err)
}
