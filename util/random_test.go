package util

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRandomInt_InRange(t *testing.T) {
	const n = 100
	for i := 0; i < 50; i++ {
		v := RandomInt(0, n)
		require.GreaterOrEqual(t, v, int64(0))
		require.Less(t, v, int64(n))
	}
}
