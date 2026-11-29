package model

// Лимиты полей группы и правил расписания — см. .docs/field-limits.md, migration 8.
const (
	GroupNameMaxLen      = 120
	GroupDirectionMaxLen = 100
	GroupAgeLabelMaxLen  = 100
	GroupNoteMaxLen      = 2000
	ScheduleRuleNoteMax  = 500
	ScheduleDayOfWeekMin = 1
	ScheduleDayOfWeekMax = 7

	GroupsListDefaultLimit = ListQueryDefaultLimit
	GroupsListMaxLimit     = ListQueryMaxLimit
	GroupsSearchQMaxLen    = 200
)
