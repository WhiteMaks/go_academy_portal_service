package model

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestValidateCoachCreateFieldLengths(t *testing.T) {
	bd := DateOnly{Time: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)}
	require.NoError(t, ValidateCoachCreateFieldLengths(PostCoachV1Request{
		LastName: "A", FirstName: "B", BirthDate: bd, Phone: "+79001234567",
	}))
	long := strings.Repeat("а", CoachNameMaxLen+1)
	require.Error(t, ValidateCoachCreateFieldLengths(PostCoachV1Request{
		LastName: long, FirstName: "B", BirthDate: bd, Phone: "+79001234567",
	}))
}

func TestValidateHallCreateFieldLengths(t *testing.T) {
	require.NoError(t, ValidateHallCreateFieldLengths(PostHallV1Request{BranchID: 1, Name: "Зал"}))
	long := strings.Repeat("а", HallNameMaxLen+1)
	require.Error(t, ValidateHallCreateFieldLengths(PostHallV1Request{BranchID: 1, Name: long}))
}

func TestValidateSpecializationCreateFieldLengths(t *testing.T) {
	require.NoError(t, ValidateSpecializationCreateFieldLengths(PostSpecializationV1Request{Name: "Дзюдо"}))
	long := strings.Repeat("а", SpecializationNameMaxLen+1)
	require.Error(t, ValidateSpecializationCreateFieldLengths(PostSpecializationV1Request{Name: long}))
}

func TestValidateAthleteIdentityBlock(t *testing.T) {
	kind := AthleteIdentityKindPassport
	series := "1234"
	require.Error(t, ValidateAthleteIdentityBlock(PostAthleteV1Request{
		LastName: "A", FirstName: "B", Phone: AthletePhone("+79001234567"),
		BirthDate:            DateOnly{Time: time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)},
		IdentityDocumentKind: &kind,
		IdentitySeries:       &series,
	}))
}
