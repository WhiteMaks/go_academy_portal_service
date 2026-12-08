package model

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestValidateAthleteCreateFieldLengths_ParentFields(t *testing.T) {
	long := strings.Repeat("а", AthleteNameMaxLen+1)
	parent := long
	req := PostAthleteV1Request{
		LastName: "A", FirstName: "B", Phone: AthletePhone("+79001234567"),
		ParentLastName: &parent,
	}
	require.Error(t, ValidateAthleteCreateFieldLengths(req))
}

func TestAthleteIdentityFieldValidators(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterAthleteBindingValidators(v))

	longSeries := strings.Repeat("1", AthleteIdentitySeriesMaxLen+1)
	require.Error(t, v.Var(longSeries, "athlete_identity_series_max"))

	longNumber := strings.Repeat("1", AthleteIdentityNumberMaxLen+1)
	require.Error(t, v.Var(longNumber, "athlete_identity_number_max"))

	longIssued := strings.Repeat("а", AthleteIdentityIssuedByMaxLen+1)
	require.Error(t, v.Var(longIssued, "athlete_identity_issued_by_max"))

	longNote := strings.Repeat("а", AthleteNoteMaxLen+1)
	require.Error(t, v.Var(longNote, "athlete_note_max"))

	require.Error(t, v.Var("bad", "athlete_identity_unit_code"))
	require.NoError(t, v.Var("123-456", "athlete_identity_unit_code"))
}

func TestValidateAthleteCreateFieldLengths_AllParent2AndNote(t *testing.T) {
	long := strings.Repeat("а", AthleteNameMaxLen+1)
	p2 := long
	req := PostAthleteV1Request{LastName: "A", FirstName: "B", Parent2FirstName: &p2}
	require.Error(t, ValidateAthleteCreateFieldLengths(req))

	note := strings.Repeat("а", AthleteNoteMaxLen+1)
	req = PostAthleteV1Request{LastName: "A", FirstName: "B", Note: &note}
	require.Error(t, ValidateAthleteCreateFieldLengths(req))
}

func TestRegisterAthleteBindingValidatorsFromGin(t *testing.T) {
	require.NoError(t, RegisterAthleteBindingValidatorsFromGin())
}

func TestValidateKyokushinQualificationCodeValidator(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterAthleteBindingValidators(v))
	require.NoError(t, v.Var("dan_1", "kyokushin_qualification_code"))
	require.Error(t, v.Var("invalid_rank", "kyokushin_qualification_code"))
}
