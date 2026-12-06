package model

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateBranchCreateFieldLengths_AddressAndNote(t *testing.T) {
	longAddr := strings.Repeat("б", BranchAddressMaxLen+1)
	require.Error(t, ValidateBranchCreateFieldLengths(PostBranchV1Request{Name: "N", Address: longAddr}))

	longNote := strings.Repeat("а", BranchNoteMaxLen+1)
	note := longNote
	require.Error(t, ValidateBranchCreateFieldLengths(PostBranchV1Request{Name: "N", Address: "A", Note: &note}))
}

func TestValidateGetBranchesV1Query_OffsetAndLimit(t *testing.T) {
	require.Error(t, ValidateGetBranchesV1Query(GetBranchesV1Query{Offset: -1}))
	require.Error(t, ValidateGetBranchesV1Query(GetBranchesV1Query{Limit: BranchesListMaxLimit + 1}))
	require.Error(t, ValidateGetBranchesV1Query(GetBranchesV1Query{Q: strings.Repeat("а", BranchesSearchQMaxLen+1)}))
}
