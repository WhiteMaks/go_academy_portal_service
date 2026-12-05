package model

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestAthleteValidators_WrongKindAndEmptyIdentityFields(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterAthleteBindingValidators(v))

	long := strings.Repeat("а", AthleteNoteMaxLen+1)
	require.Error(t, v.Var(long, "athlete_identity_series_max"))
	require.NoError(t, v.Var("", "athlete_identity_series_max"))
	require.Error(t, v.Var(1, "athlete_identity_number_max"))
}
