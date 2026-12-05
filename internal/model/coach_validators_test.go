package model

import (
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestRegisterCoachBindingValidators(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterCoachBindingValidators(v))
}

func TestRegisterCoachBindingValidatorsFromGin(t *testing.T) {
	require.NoError(t, RegisterCoachBindingValidatorsFromGin())
}

func TestValidateCoachSpecializationIDsUnique(t *testing.T) {
	require.NoError(t, validateCoachSpecializationIDsUnique([]int64{1, 2}))
	require.Error(t, validateCoachSpecializationIDsUnique([]int64{1, 1}))
	require.Error(t, validateCoachSpecializationIDsUnique([]int64{0}))
}

func TestValidateGetCoachesV1Query_Offset(t *testing.T) {
	require.Error(t, ValidateGetCoachesV1Query(GetCoachesV1Query{Offset: -1}))
	require.Error(t, ValidateGetCoachesV1Query(GetCoachesV1Query{Q: strings.Repeat("а", CoachesSearchQMaxLen+1)}))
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

	longName := strings.Repeat("а", CoachNameMaxLen+1)
	require.Error(t, v.Var(longName, "coach_name_max"))
	longNote := strings.Repeat("а", CoachNoteMaxLen+1)
	require.Error(t, v.Var(longNote, "coach_note_max"))
	require.Error(t, v.Var("text", "coaches_page_limit"))
}

func TestValidateCoachCreateFieldLengths_PatronymicAndNote(t *testing.T) {
	bd := DateOnly{Time: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)}
	long := strings.Repeat("а", CoachNameMaxLen+1)
	pat := long
	require.Error(t, ValidateCoachCreateFieldLengths(PostCoachV1Request{
		LastName: "A", FirstName: "B", Patronymic: &pat, BirthDate: bd, Phone: "+79001234567",
	}))
	note := strings.Repeat("а", CoachNoteMaxLen+1)
	require.Error(t, ValidateCoachCreateFieldLengths(PostCoachV1Request{
		LastName: "A", FirstName: "B", BirthDate: bd, Phone: "+79001234567", Note: &note,
	}))
}
