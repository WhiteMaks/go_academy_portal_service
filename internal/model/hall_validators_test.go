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

func TestRegisterHallBindingValidatorsFromGin(t *testing.T) {
	require.NoError(t, RegisterHallBindingValidatorsFromGin())
}

func TestHallValidators_SearchAndName(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterHallBindingValidators(v))

	longQ := strings.Repeat("а", HallsSearchQMaxLen+1)
	require.Error(t, v.Var(longQ, "halls_search_q_max"))

	require.NoError(t, ValidateGetBranchHallsV1Query(GetBranchHallsV1Query{Limit: HallsListMaxLimit}))
	require.Error(t, ValidateGetBranchHallsV1Query(GetBranchHallsV1Query{Limit: HallsListMaxLimit + 1}))

	sub := strings.Repeat("а", HallSubtitleMaxLen+1)
	require.Error(t, ValidateHallCreateFieldLengths(PostHallV1Request{BranchID: 1, Name: "Z", Subtitle: &sub}))

	require.NoError(t, v.Var("Зал", "hall_name_max"))
	require.Error(t, v.Var(strings.Repeat("а", HallNameMaxLen+1), "hall_name_max"))
	note := strings.Repeat("а", HallNoteMaxLen+1)
	require.Error(t, v.Var(note, "hall_note_max"))

	require.NoError(t, v.Var(0, "halls_page_limit"))
	require.Error(t, v.Var(-1, "halls_page_limit"))
	require.Error(t, v.Var(HallsListMaxLimit+1, "halls_page_limit"))
	require.Error(t, v.Var("x", "halls_page_limit"))

	subtitle := strings.Repeat("а", HallSubtitleMaxLen+1)
	require.Error(t, v.Var(subtitle, "hall_subtitle_max"))
}

func TestValidateGetBranchHallsV1Query_Offset(t *testing.T) {
	require.Error(t, ValidateGetBranchHallsV1Query(GetBranchHallsV1Query{Offset: -1}))
	require.Error(t, ValidateGetBranchHallsV1Query(GetBranchHallsV1Query{Q: strings.Repeat("а", HallsSearchQMaxLen+1)}))
}
