package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestInterfaceConverters(t *testing.T) {
	require.Equal(t, "txt", interfaceToString([]byte("txt")))
	require.Equal(t, "42", interfaceToString(42))

	opt := interfaceToOptionalString([]byte("  hall  "))
	require.NotNil(t, opt)
	require.Equal(t, "hall", *opt)
	require.Nil(t, interfaceToOptionalString("   "))

	archived := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	gotTime := interfaceToOptionalTime(archived)
	require.NotNil(t, gotTime)
	require.Equal(t, archived, *gotTime)
	ptr := archived
	require.Equal(t, &archived, interfaceToOptionalTime(&ptr))
	require.Nil(t, interfaceToOptionalTime("not-time"))
	require.Nil(t, interfaceToOptionalTime(nil))

	gotBranch := interfaceToOptionalInt64("12")
	require.NotNil(t, gotBranch)
	require.Equal(t, int64(12), *gotBranch)
	require.Nil(t, interfaceToOptionalInt64("not-a-number"))
}
