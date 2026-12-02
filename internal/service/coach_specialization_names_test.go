package service

import (
	"testing"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestStringSliceFromDB_StringArray(t *testing.T) {
	got := stringSliceFromDB(pq.StringArray{"ММА"})
	require.Equal(t, []string{"ММА"}, got)
}
