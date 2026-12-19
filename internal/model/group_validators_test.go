package model

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestRegisterGroupBindingValidators(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterGroupBindingValidators(v))
}

func TestValidateGetGroupMemberCandidatesV1Query(t *testing.T) {
	require.NoError(t, ValidateGetGroupMemberCandidatesV1Query(GetGroupMemberCandidatesV1Query{}))
	require.NoError(t, ValidateGetGroupMemberCandidatesV1Query(GetGroupMemberCandidatesV1Query{Limit: AthletesListMaxLimit, Offset: 0}))
	require.Error(t, ValidateGetGroupMemberCandidatesV1Query(GetGroupMemberCandidatesV1Query{Limit: -1}))
	require.Error(t, ValidateGetGroupMemberCandidatesV1Query(GetGroupMemberCandidatesV1Query{Limit: AthletesListMaxLimit + 1}))
	require.Error(t, ValidateGetGroupMemberCandidatesV1Query(GetGroupMemberCandidatesV1Query{Offset: -1}))
}

func TestValidateGetGroupsV1Query(t *testing.T) {
	require.NoError(t, ValidateGetGroupsV1Query(GetGroupsV1Query{}))
	require.Error(t, ValidateGetGroupsV1Query(GetGroupsV1Query{Limit: GroupsListMaxLimit + 1}))
}

func TestValidateScheduleRuleDays(t *testing.T) {
	require.NoError(t, ValidateScheduleRuleDays([]int{1, 3}))
	require.Error(t, ValidateScheduleRuleDays(nil))
	require.Error(t, ValidateScheduleRuleDays([]int{0}))
}

func TestValidateGroupCreateFieldLengths(t *testing.T) {
	require.NoError(t, ValidateGroupCreateFieldLengths(PostGroupV1Request{Name: "G", CoachIDs: []int64{1}, SpecializationID: 1}))
	require.Error(t, ValidateGroupCreateFieldLengths(PostGroupV1Request{Name: "G", CoachIDs: []int64{1}, SpecializationID: 0}))

	long := strings.Repeat("а", GroupAgeLabelMaxLen+1)
	label := long
	require.Error(t, ValidateGroupCreateFieldLengths(PostGroupV1Request{Name: "G", CoachIDs: []int64{1}, SpecializationID: 1, AgeLabel: &label}))
}

func TestRegisterGroupBindingValidatorsFromGin(t *testing.T) {
	require.NoError(t, RegisterGroupBindingValidatorsFromGin())
}

func TestValidateGroupScheduleRecurrenceValidator(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterGroupBindingValidators(v))
	require.NoError(t, v.Var("weekly", "group_schedule_recurrence"))
	require.Error(t, v.Var("yearly", "group_schedule_recurrence"))
}
