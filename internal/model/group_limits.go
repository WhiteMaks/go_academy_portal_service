package model

// Лимиты полей группы и правил расписания — см. .docs/field-limits.md, migration 8.
const (
	GroupNameMaxLen      = 120
	GroupAgeLabelMaxLen  = 100
	GroupNoteMaxLen      = 2000
	ScheduleRuleNoteMax  = 500
	ScheduleDayOfWeekMin = 1
	ScheduleDayOfWeekMax = 7

	GroupsListDefaultLimit = ListQueryDefaultLimit

	// GroupMemberCandidatesRecentDefaultLimit — подсказка «недавние» при пустом q (EPIC-GMAR-001).
	GroupMemberCandidatesRecentDefaultLimit = 5
	GroupsListMaxLimit                      = ListQueryMaxLimit
	GroupsSearchQMaxLen                     = 200
)
