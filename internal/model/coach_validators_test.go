package model

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestRegisterCoachBindingValidators(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterCoachBindingValidators(v))
}

func TestValidateCoachSpecializationIDsUnique(t *testing.T) {
	require.NoError(t, validateCoachSpecializationIDsUnique([]int64{1, 2}))
	require.Error(t, validateCoachSpecializationIDsUnique([]int64{1, 1}))
}

func TestCoachValidators_SearchAndLimit(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterCoachBindingValidators(v))

	longQ := strings.Repeat("а", CoachesSearchQMaxLen+1)
	require.Error(t, v.Var(longQ, "coaches_search_q_max"))

	require.NoError(t, v.Var(0, "coaches_page_limit"))
	require.Error(t, v.Var(CoachesListMaxLimit+1, "coaches_page_limit"))
	require.Error(t, v.Var(-1, "coaches_page_limit"))

	tooMany := make([]int64, CoachSpecializationIDsMaxLen+1)
	for i := range tooMany {
		tooMany[i] = int64(i + 1)
	}
	require.Error(t, v.Var(tooMany, "coach_specialization_ids_max"))
}
