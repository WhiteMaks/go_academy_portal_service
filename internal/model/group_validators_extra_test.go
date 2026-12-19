package model

import (
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

func TestGroupBindingValidators_AllTags(t *testing.T) {
	v := validator.New()
	require.NoError(t, RegisterGroupBindingValidators(v))

	longQ := strings.Repeat("а", GroupsSearchQMaxLen+1)
	require.Error(t, v.Var(longQ, "groups_search_q_max"))
	require.NoError(t, v.Var("", "groups_search_q_max"))

	require.NoError(t, v.Var(0, "groups_page_limit"))
	require.Error(t, v.Var(-1, "groups_page_limit"))
	require.Error(t, v.Var(GroupsListMaxLimit+1, "groups_page_limit"))
	require.Error(t, v.Var("x", "groups_page_limit"))

	require.NoError(t, v.Var("", "group_name_max"))
	longName := strings.Repeat("а", GroupNameMaxLen+1)
	require.Error(t, v.Var(longName, "group_name_max"))

	longAge := strings.Repeat("а", GroupAgeLabelMaxLen+1)
	require.Error(t, v.Var(longAge, "group_age_label_max"))
	require.NoError(t, v.Var("", "group_age_label_max"))

	note := strings.Repeat("а", GroupNoteMaxLen+1)
	require.Error(t, v.Var(note, "group_note_max"))

	ruleNote := strings.Repeat("а", ScheduleRuleNoteMax+1)
	require.Error(t, v.Var(ruleNote, "schedule_rule_note_max"))

	require.NoError(t, v.Var("daily", "group_schedule_recurrence"))
	require.Error(t, v.Var(1, "group_schedule_recurrence"))
}

func TestValidateGetGroupsV1Query_AllBranches(t *testing.T) {
	require.NoError(t, ValidateGetGroupsV1Query(GetGroupsV1Query{}))

	active := "active"
	require.NoError(t, ValidateGetGroupsV1Query(GetGroupsV1Query{ActivityStatus: &active}))

	badStatus := "paused"
	require.Error(t, ValidateGetGroupsV1Query(GetGroupsV1Query{ActivityStatus: &badStatus}))
	badSort := "popular"
	require.Error(t, ValidateGetGroupsV1Query(GetGroupsV1Query{Sort: &badSort}))
	membersDesc := "members_desc"
	require.NoError(t, ValidateGetGroupsV1Query(GetGroupsV1Query{Sort: &membersDesc}))
	require.Error(t, ValidateGetGroupsV1Query(GetGroupsV1Query{Q: strings.Repeat("а", GroupsSearchQMaxLen+1)}))
	require.Error(t, ValidateGetGroupsV1Query(GetGroupsV1Query{Limit: -1}))
	require.Error(t, ValidateGetGroupsV1Query(GetGroupsV1Query{Offset: -1}))
}

func TestValidateGroupCoachIDsUnique(t *testing.T) {
	require.Error(t, ValidateGroupCoachIDsUnique([]int64{1, 1}))
	require.Error(t, ValidateGroupCoachIDsUnique(nil))
	require.NoError(t, ValidateGroupCoachIDsUnique([]int64{1, 2}))
}

func TestValidateGroupCreateFieldLengths_Note(t *testing.T) {
	long := strings.Repeat("а", GroupNoteMaxLen+1)
	note := long
	require.Error(t, ValidateGroupCreateFieldLengths(PostGroupV1Request{
		Name: "G", SpecializationID: 1, Note: &note,
	}))
}
