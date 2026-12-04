package model

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestRegisterHallBindingValidators(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterHallBindingValidators(v))
}

func TestHallValidators_SearchAndName(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterHallBindingValidators(v))

	longQ := strings.Repeat("а", HallsSearchQMaxLen+1)
	require.Error(t, v.Var(longQ, "halls_search_q_max"))

	require.NoError(t, ValidateGetBranchHallsV1Query(GetBranchHallsV1Query{Limit: HallsListMaxLimit}))
	require.Error(t, ValidateGetBranchHallsV1Query(GetBranchHallsV1Query{Limit: HallsListMaxLimit + 1}))
}
