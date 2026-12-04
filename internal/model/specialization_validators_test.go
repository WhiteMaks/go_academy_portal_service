package model

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestRegisterSpecializationBindingValidators(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterSpecializationBindingValidators(v))
}

func TestRegisterSpecializationBindingValidatorsFromGin(t *testing.T) {
	require.NoError(t, RegisterSpecializationBindingValidatorsFromGin())
}

func TestSpecializationValidators_SearchAndLimit(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterSpecializationBindingValidators(v))

	longName := strings.Repeat("а", SpecializationNameMaxLen+1)
	require.Error(t, v.Var(longName, "specialization_name_max"))

	require.NoError(t, ValidateGetSpecializationsV1Query(GetSpecializationsV1Query{}))
	require.Error(t, ValidateGetSpecializationsV1Query(GetSpecializationsV1Query{Limit: SpecializationsListMaxLimit + 1}))
}
