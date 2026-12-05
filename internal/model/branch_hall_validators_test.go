package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateGetBranchesV1Query(t *testing.T) {
	require.NoError(t, ValidateGetBranchesV1Query(GetBranchesV1Query{}))
	require.Error(t, ValidateGetBranchesV1Query(GetBranchesV1Query{Limit: BranchesListMaxLimit + 1}))
	require.Error(t, ValidateGetBranchesV1Query(GetBranchesV1Query{Offset: -1}))
}

func TestValidateGetBranchHallsV1Query(t *testing.T) {
	require.NoError(t, ValidateGetBranchHallsV1Query(GetBranchHallsV1Query{}))
	require.Error(t, ValidateGetBranchHallsV1Query(GetBranchHallsV1Query{Limit: HallsListMaxLimit + 1}))
}

func TestValidateBranchCreateFieldLengths(t *testing.T) {
	require.NoError(t, ValidateBranchCreateFieldLengths(PostBranchV1Request{Name: "A", Address: "B"}))
	long := string(make([]byte, BranchNameMaxLen+1))
	require.Error(t, ValidateBranchCreateFieldLengths(PostBranchV1Request{Name: long, Address: "B"}))
}
