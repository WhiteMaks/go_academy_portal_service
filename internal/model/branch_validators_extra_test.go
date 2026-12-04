package model

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestRegisterBranchBindingValidators(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterBranchBindingValidators(v))
}

func TestBranchValidators_SearchQ(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterBranchBindingValidators(v))
	longQ := strings.Repeat("а", BranchesSearchQMaxLen+1)
	require.Error(t, v.Var(longQ, "branches_search_q_max"))
}

func TestBranchFieldValidators(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterBranchBindingValidators(v))

	require.NoError(t, v.Var(0, "branches_page_limit"))
	require.Error(t, v.Var(BranchesListMaxLimit+1, "branches_page_limit"))

	longName := strings.Repeat("а", BranchNameMaxLen+1)
	require.Error(t, v.Var(longName, "branch_name_max"))
	longAddr := strings.Repeat("б", BranchAddressMaxLen+1)
	require.Error(t, v.Var(longAddr, "branch_address_max"))

	note := strings.Repeat("а", BranchNoteMaxLen+1)
	require.Error(t, v.Var(note, "branch_note_max"))
}

func TestRegisterBranchBindingValidatorsFromGin(t *testing.T) {
	require.NoError(t, RegisterBranchBindingValidatorsFromGin())
}
