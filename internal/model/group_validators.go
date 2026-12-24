package model

import (
	"errors"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func RegisterGroupBindingValidatorsFromGin() error {
	engine, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return errors.New("binding validator engine is not *validator.Validate")
	}
	return RegisterGroupBindingValidators(engine)
}

func RegisterGroupBindingValidators(v *validator.Validate) error {
	tags := map[string]validator.Func{
		"group_name_max":            validateGroupNameMax,
		"group_age_label_max":       validateGroupAgeLabelMax,
		"group_note_max":            validateGroupNoteMax,
		"groups_search_q_max":       validateGroupsSearchQMax,
		"groups_page_limit":         validateGroupsPageLimit,
		"schedule_rule_note_max":    validateScheduleRuleNoteMax,
		"group_schedule_recurrence": validateGroupScheduleRecurrence,
	}
	for name, fn := range tags {
		if err := v.RegisterValidation(name, fn); err != nil {
			return err
		}
	}
	return nil
}

func validateGroupsSearchQMax(fl validator.FieldLevel) bool {
	s, ok := validatorStringField(fl)
	if !ok {
		return false
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	return utf8.RuneCountInString(s) <= GroupsSearchQMaxLen
}

func validateGroupsPageLimit(fl validator.FieldLevel) bool {
	if fl.Field().Kind() != reflect.Int {
		return false
	}
	v := fl.Field().Int()
	if v == 0 {
		return true
	}
	if v < 0 {
		return false
	}
	return v <= int64(GroupsListMaxLimit)
}

func validateGroupNameMax(fl validator.FieldLevel) bool {
	s, ok := validatorStringField(fl)
	if !ok || strings.TrimSpace(s) == "" {
		return true
	}
	return utf8.RuneCountInString(strings.TrimSpace(s)) <= GroupNameMaxLen
}

func validateGroupAgeLabelMax(fl validator.FieldLevel) bool {
	return optionalStringMax(fl, GroupAgeLabelMaxLen)
}

func validateGroupNoteMax(fl validator.FieldLevel) bool {
	return optionalStringMax(fl, GroupNoteMaxLen)
}

func validateScheduleRuleNoteMax(fl validator.FieldLevel) bool {
	return optionalStringMax(fl, ScheduleRuleNoteMax)
}

func optionalStringMax(fl validator.FieldLevel, max int) bool {
	s, ok := validatorStringField(fl)
	if !ok {
		return false
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	return utf8.RuneCountInString(s) <= max
}

func validateGroupScheduleRecurrence(fl validator.FieldLevel) bool {
	s, ok := validatorStringField(fl)
	if !ok {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "once", "daily", "weekly":
		return true
	default:
		return false
	}
}

func ValidateGroupCreateFieldLengths(req PostGroupV1Request) error {
	if runeLen(strings.TrimSpace(req.Name)) > GroupNameMaxLen {
		return errors.New("group field too long")
	}
	if err := ValidateGroupCoachIDsUnique(req.CoachIDs); err != nil {
		return err
	}
	if req.SpecializationID <= 0 {
		return errors.New("specialization_id required")
	}
	if req.AgeLabel != nil && runeLen(strings.TrimSpace(*req.AgeLabel)) > GroupAgeLabelMaxLen {
		return errors.New("group field too long")
	}
	if req.Note != nil && runeLen(strings.TrimSpace(*req.Note)) > GroupNoteMaxLen {
		return errors.New("group field too long")
	}
	return nil
}

func ValidateGroupCoachIDsUnique(ids []int64) error {
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return errors.New("invalid coach_ids")
		}
		if _, ok := seen[id]; ok {
			return errors.New("coach_ids must be unique")
		}
		seen[id] = struct{}{}
	}
	if len(ids) < 1 {
		return errors.New("coach_ids is required")
	}
	return nil
}

// ValidateGetGroupMemberCandidatesV1Query — те же ограничения, что у списка athletes (limit/offset/q).
func ValidateGetGroupMemberCandidatesV1Query(query GetGroupMemberCandidatesV1Query) error {
	return validateAthletesListPaginationQuery(query.Q, query.Limit, query.Offset)
}

// ValidateGetAthleteLinkedPeerCandidatesV1Query — как у кандидатов в группу.
func ValidateGetAthleteLinkedPeerCandidatesV1Query(query GetAthleteLinkedPeerCandidatesV1Query) error {
	return validateAthletesListPaginationQuery(query.Q, query.Limit, query.Offset)
}

func validateAthletesListPaginationQuery(q string, limit, offset int) error {
	query := GetGroupMemberCandidatesV1Query{Q: q, Limit: limit, Offset: offset}
	if runeLen(strings.TrimSpace(query.Q)) > AthletesSearchQMaxLen {
		return errors.New("search query too long")
	}
	if query.Limit < 0 || query.Limit > AthletesListMaxLimit {
		return errors.New("invalid limit")
	}
	if query.Offset < 0 {
		return errors.New("invalid offset")
	}
	return nil
}

func ValidateGetGroupsV1Query(query GetGroupsV1Query) error {
	if runeLen(strings.TrimSpace(query.Q)) > GroupsSearchQMaxLen {
		return errors.New("search query too long")
	}
	if query.Limit < 0 || query.Limit > GroupsListMaxLimit {
		return errors.New("invalid limit")
	}
	if query.Offset < 0 {
		return errors.New("invalid offset")
	}
	if query.ActivityStatus != nil {
		status := strings.ToLower(strings.TrimSpace(*query.ActivityStatus))
		if status != "active" && status != "inactive" {
			return errors.New("invalid activity_status")
		}
	}
	if query.Sort != nil {
		sort := strings.ToLower(strings.TrimSpace(*query.Sort))
		if sort != "name" && sort != "members_desc" {
			return errors.New("invalid sort")
		}
	}
	return nil
}

func ValidateScheduleRuleDays(days []int) error {
	if len(days) == 0 {
		return errors.New("days_of_week required for weekly recurrence")
	}
	for _, d := range days {
		if d < ScheduleDayOfWeekMin || d > ScheduleDayOfWeekMax {
			return errors.New("invalid day of week")
		}
	}
	return nil
}
