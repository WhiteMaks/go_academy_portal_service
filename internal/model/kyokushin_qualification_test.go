package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsValidKyokushinQualificationCode(t *testing.T) {
	require.True(t, IsValidKyokushinQualificationCode("kyu_6"))
	require.True(t, IsValidKyokushinQualificationCode("dan_10"))
	require.False(t, IsValidKyokushinQualificationCode("invalid_code"))
	require.False(t, IsValidKyokushinQualificationCode(""))
}

func TestIsKyokushinQualificationCodeEmptyOrValid(t *testing.T) {
	require.True(t, IsKyokushinQualificationCodeEmptyOrValid(nil))
	empty := ""
	require.True(t, IsKyokushinQualificationCodeEmptyOrValid(&empty))
	space := "  "
	require.True(t, IsKyokushinQualificationCodeEmptyOrValid(&space))
	valid := "kyu_1"
	require.True(t, IsKyokushinQualificationCodeEmptyOrValid(&valid))
	bad := "kyu_0"
	require.False(t, IsKyokushinQualificationCodeEmptyOrValid(&bad))
}
