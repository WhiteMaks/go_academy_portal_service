package model

import (
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestBindingValidators_RejectWrongFieldKinds(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterAthleteBindingValidators(v))
	require.NoError(t, RegisterBranchBindingValidators(v))
	require.NoError(t, RegisterCoachBindingValidators(v))
	require.NoError(t, RegisterHallBindingValidators(v))
	require.NoError(t, RegisterSpecializationBindingValidators(v))
	require.NoError(t, RegisterGroupBindingValidators(v))

	stringTags := []string{
		"athlete_name_max", "athlete_note_max", "athletes_search_q_max",
		"athlete_identity_series_max", "athlete_identity_number_max", "athlete_identity_issued_by_max",
		"athlete_identity_unit_code", "kyokushin_qualification_code",
		"branch_name_max", "branch_address_max", "branch_note_max", "branches_search_q_max",
		"coach_name_max", "coach_specialization_ids_max", "coach_note_max", "coaches_search_q_max",
		"hall_name_max", "hall_subtitle_max", "hall_note_max", "halls_search_q_max",
		"specialization_name_max", "specializations_search_q_max",
	}
	for _, tag := range stringTags {
		require.Error(t, v.Var(42, tag), "tag %s", tag)
	}

	intTags := []string{
		"athletes_page_limit", "branches_page_limit", "coaches_page_limit",
		"halls_page_limit", "specializations_page_limit", "groups_page_limit",
	}
	for _, tag := range intTags {
		require.Error(t, v.Var("x", tag), "tag %s", tag)
	}
}
