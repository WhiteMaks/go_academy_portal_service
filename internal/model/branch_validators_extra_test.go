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
