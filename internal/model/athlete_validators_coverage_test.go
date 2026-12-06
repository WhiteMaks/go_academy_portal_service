package model

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestAthleteValidators_PageLimitAndSearchQ(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterAthleteBindingValidators(v))

	require.NoError(t, v.Var("", "athletes_search_q_max"))
	require.NoError(t, v.Var(0, "athletes_page_limit"))
	require.NoError(t, v.Var(AthletesListMaxLimit, "athletes_page_limit"))
	require.Error(t, v.Var(-1, "athletes_page_limit"))
	require.Error(t, v.Var(AthletesListMaxLimit+1, "athletes_page_limit"))
	require.Error(t, v.Var("not-int", "athletes_page_limit"))

	longQ := strings.Repeat("а", AthletesSearchQMaxLen+1)
	require.Error(t, v.Var(longQ, "athletes_search_q_max"))
}

func TestAthleteValidators_NameAndKyokushinEdges(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterAthleteBindingValidators(v))

	require.NoError(t, v.Var("", "athlete_name_max"))
	require.NoError(t, v.Var("  ", "kyokushin_qualification_code"))
	require.Error(t, v.Var(strings.Repeat("а", AthleteNameMaxLen+1), "athlete_name_max"))
	require.Error(t, v.Var(42, "athlete_name_max"))
}

func TestValidateAthleteCreateFieldLengths_MainAndParentNames(t *testing.T) {
	long := strings.Repeat("а", AthleteNameMaxLen+1)
	pat := long
	req := PostAthleteV1Request{LastName: "A", FirstName: "B", Patronymic: &pat}
	require.Error(t, ValidateAthleteCreateFieldLengths(req))

	pf := long
	req = PostAthleteV1Request{LastName: "A", FirstName: "B", ParentFirstName: &pf}
	require.Error(t, ValidateAthleteCreateFieldLengths(req))

	pp := long
	req = PostAthleteV1Request{LastName: "A", FirstName: "B", ParentPatronymic: &pp}
	require.Error(t, ValidateAthleteCreateFieldLengths(req))

	p2l := long
	req = PostAthleteV1Request{LastName: "A", FirstName: "B", Parent2LastName: &p2l}
	require.Error(t, ValidateAthleteCreateFieldLengths(req))

	p2p := long
	req = PostAthleteV1Request{LastName: "A", FirstName: "B", Parent2Patronymic: &p2p}
	require.Error(t, ValidateAthleteCreateFieldLengths(req))

	longLast := strings.Repeat("а", AthleteNameMaxLen+1)
	require.Error(t, ValidateAthleteCreateFieldLengths(PostAthleteV1Request{LastName: longLast, FirstName: "B"}))

	require.NoError(t, ValidateAthleteCreateFieldLengths(PostAthleteV1Request{
		LastName: "Иванов", FirstName: "Иван",
	}))
}

func TestValidateGetAthletesV1Query(t *testing.T) {
	require.NoError(t, ValidateGetAthletesV1Query(GetAthletesV1Query{}))
	require.Error(t, ValidateGetAthletesV1Query(GetAthletesV1Query{Q: strings.Repeat("а", AthletesSearchQMaxLen+1)}))
	require.Error(t, ValidateGetAthletesV1Query(GetAthletesV1Query{Limit: -1}))
	require.Error(t, ValidateGetAthletesV1Query(GetAthletesV1Query{Limit: AthletesListMaxLimit + 1}))
	require.Error(t, ValidateGetAthletesV1Query(GetAthletesV1Query{Offset: -1}))
}
