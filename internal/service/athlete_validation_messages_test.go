package service

import (
	"testing"

	"github.com/WhiteMaks/go_academy_portal_service/internal/model"
	"github.com/stretchr/testify/require"
)

func TestMapAthleteValidationMessage(t *testing.T) {
	require.ErrorIs(t, mapAthleteValidationMessage("parent block incomplete"), ErrAthleteParentPartial)
	require.ErrorIs(t, mapAthleteValidationMessage("fill all identity fields"), ErrAthleteIdentityPartial)
	require.ErrorIs(t, mapAthleteValidationMessage("invalid passport"), ErrAthleteValidation)
	require.ErrorIs(t, mapAthleteValidationMessage("identity document invalid"), ErrAthleteValidation)
	require.ErrorIs(t, mapAthleteValidationMessage("bad phone"), ErrAthleteValidation)
	require.ErrorIs(t, mapAthleteValidationMessage("invalid birth certificate"), ErrAthleteValidation)
	require.ErrorIs(t, mapAthleteValidationMessage("something else"), ErrAthleteValidation)
}

func TestPtrToString(t *testing.T) {
	s := "x"
	require.Equal(t, "x", ptrToString(&s))
	require.Equal(t, "", ptrToString(nil))
}

func TestNormalizeAthletePhone_Invalid(t *testing.T) {
	_, err := normalizeAthletePhone(model.AthletePhone("not-a-phone"))
	require.ErrorIs(t, err, ErrAthleteValidation)
}
