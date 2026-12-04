package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMapAthleteValidationMessage(t *testing.T) {
	require.ErrorIs(t, mapAthleteValidationMessage("parent block incomplete"), ErrAthleteParentPartial)
	require.ErrorIs(t, mapAthleteValidationMessage("fill all identity fields"), ErrAthleteIdentityPartial)
	require.ErrorIs(t, mapAthleteValidationMessage("invalid passport"), ErrAthleteValidation)
	require.ErrorIs(t, mapAthleteValidationMessage("bad phone"), ErrAthleteValidation)
}

func TestNormalizeAthletePhone_Invalid(t *testing.T) {
	_, err := normalizeAthletePhone("not-a-phone")
	require.ErrorIs(t, err, ErrAthleteValidation)
}
