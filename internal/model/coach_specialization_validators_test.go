package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateGetCoachesV1Query(t *testing.T) {
	require.NoError(t, ValidateGetCoachesV1Query(GetCoachesV1Query{}))
	require.Error(t, ValidateGetCoachesV1Query(GetCoachesV1Query{Limit: CoachesListMaxLimit + 1}))
	require.Error(t, ValidateGetCoachesV1Query(GetCoachesV1Query{Offset: -1}))
}

func TestValidateGetSpecializationsV1Query(t *testing.T) {
	require.NoError(t, ValidateGetSpecializationsV1Query(GetSpecializationsV1Query{}))
	require.Error(t, ValidateGetSpecializationsV1Query(GetSpecializationsV1Query{Limit: SpecializationsListMaxLimit + 1}))
}
