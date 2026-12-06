package util

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseAllowOrigins(t *testing.T) {
	require.Nil(t, ParseAllowOrigins(""))
	require.Nil(t, ParseAllowOrigins("  ,  , "))

	require.Equal(t, []string{"http://localhost:3000"}, ParseAllowOrigins("http://localhost:3000"))
	require.Equal(t,
		[]string{"http://a.example", "http://b.example"},
		ParseAllowOrigins("http://a.example , http://b.example"),
	)
}
