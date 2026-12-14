package model

type ScheduleEventCoachEmbedV1 struct {
	ID         int64   `json:"id"`
	LastName   string  `json:"last_name"`
	FirstName  string  `json:"first_name"`
	Patronymic *string `json:"patronymic,omitempty"`
}

type ScheduleEventHallEmbedV1 struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	BranchID   int64  `json:"branch_id"`
	BranchName string `json:"branch_name"`
}

type ScheduleEventV1Response struct {
	OccurrenceDate DateOnly                    `json:"occurrence_date"`
	StartTime      TimeOnly                    `json:"start_time"`
	EndTime        TimeOnly                    `json:"end_time"`
	GroupID        int64                       `json:"group_id"`
	GroupName      string                      `json:"group_name"`
	RuleID         int64                       `json:"rule_id"`
	Recurrence     string                      `json:"recurrence"`
	Coaches        []ScheduleEventCoachEmbedV1 `json:"coaches"`
	Hall           ScheduleEventHallEmbedV1    `json:"hall"`
	Note           *string                     `json:"note"`
	Cancelled      bool                        `json:"cancelled"`
}

type GetScheduleEventsV1Query struct {
	From           DateOnly `form:"from" binding:"required"`
	To             DateOnly `form:"to" binding:"required"`
	BranchID       *int64   `form:"branch_id" binding:"omitempty,gt=0"`
	HallID         *int64   `form:"hall_id" binding:"omitempty,gt=0"`
	CoachID        *int64   `form:"coach_id" binding:"omitempty,gt=0"`
	ActivityStatus *string  `form:"activity_status" binding:"omitempty,oneof=active inactive"`
}

type GetScheduleEventsV1Response struct {
	Events []ScheduleEventV1Response `json:"events"`
	From   DateOnly                  `json:"from"`
	To     DateOnly                  `json:"to"`
	Total  int                       `json:"total"`
}

type GetScheduleFilterOptionsV1Query struct {
	IncludeInactiveGroups bool `form:"include_inactive_groups"`
}

type ScheduleFilterBranchOptionV1 struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ScheduleFilterHallOptionV1 struct {
	ID         int64   `json:"id"`
	BranchID   int64   `json:"branch_id"`
	Name       string  `json:"name"`
	Subtitle   *string `json:"subtitle,omitempty"`
	BranchName string  `json:"branch_name"`
}

type ScheduleFilterCoachOptionV1 struct {
	ID         int64   `json:"id"`
	FirstName  string  `json:"first_name"`
	LastName   string  `json:"last_name"`
	Patronymic *string `json:"patronymic,omitempty"`
}

type ScheduleFilterGroupOptionV1 struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	ActivityStatus string `json:"activity_status"`
}

type GetScheduleFilterOptionsV1Response struct {
	Branches []ScheduleFilterBranchOptionV1 `json:"branches"`
	Halls    []ScheduleFilterHallOptionV1   `json:"halls"`
	Coaches  []ScheduleFilterCoachOptionV1  `json:"coaches"`
	Groups   []ScheduleFilterGroupOptionV1  `json:"groups"`
}
