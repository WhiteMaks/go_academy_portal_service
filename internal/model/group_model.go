package model

import "time"

type PostGroupV1Request struct {
	Name             string  `json:"name" binding:"required,min=1,group_name_max"`
	CoachIDs         []int64 `json:"coach_ids" binding:"required,min=1,dive,gt=0"`
	HallID           int64   `json:"hall_id" binding:"required,gt=0"`
	SpecializationID int64   `json:"specialization_id" binding:"required,gt=0"`
	AgeLabel         *string `json:"age_label,omitempty" binding:"omitempty,min=1,group_age_label_max"`
	Note             *string `json:"note,omitempty" binding:"omitempty,group_note_max"`
}

type PutGroupV1Request struct {
	Name             string  `json:"name" binding:"required,min=1,group_name_max"`
	CoachIDs         []int64 `json:"coach_ids" binding:"required,min=1,dive,gt=0"`
	SpecializationID int64   `json:"specialization_id" binding:"required,gt=0"`
	AgeLabel         *string `json:"age_label,omitempty" binding:"omitempty,min=1,group_age_label_max"`
	Note             *string `json:"note,omitempty" binding:"omitempty,group_note_max"`
	ActivityStatus   string  `json:"activity_status" binding:"required,oneof=active inactive"`
}

func (r PutGroupV1Request) AsCreateShape() PostGroupV1Request {
	return PostGroupV1Request{
		Name:             r.Name,
		CoachIDs:         append([]int64(nil), r.CoachIDs...),
		SpecializationID: r.SpecializationID,
		AgeLabel:         r.AgeLabel,
		Note:             r.Note,
	}
}

type GroupCoachEmbedV1 struct {
	ID             int64   `json:"id"`
	LastName       string  `json:"last_name"`
	FirstName      string  `json:"first_name"`
	Patronymic     *string `json:"patronymic,omitempty"`
	ActivityStatus string  `json:"activity_status"`
}

type GroupHallEmbedV1 struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	BranchID       *int64  `json:"branch_id,omitempty"`
	BranchName     *string `json:"branch_name,omitempty"`
	ActivityStatus string  `json:"activity_status"`
}

type GroupV1Response struct {
	ID                     int64               `json:"id"`
	Name                   string              `json:"name"`
	HallID                 int64               `json:"hall_id"`
	SpecializationID       int64               `json:"specialization_id"`
	SpecializationName     string              `json:"specialization_name"`
	SpecializationArchived bool                `json:"specialization_archived"`
	AgeLabel               *string             `json:"age_label,omitempty"`
	Note                   *string             `json:"note,omitempty"`
	ActivityStatus         string              `json:"activity_status"`
	MembersCount           int64               `json:"members_count"`
	ScheduleSummary        *string             `json:"schedule_summary,omitempty"`
	Coaches                []GroupCoachEmbedV1 `json:"coaches"`
	Hall                   GroupHallEmbedV1    `json:"hall"`
	ArchivedAt             *time.Time          `json:"archived_at,omitempty"`
	CreatedAt              time.Time           `json:"created_at"`
	UpdatedAt              time.Time           `json:"updated_at"`
}

type GetGroupsV1Query struct {
	Q                string  `form:"q" binding:"omitempty,groups_search_q_max"`
	CoachID          *int64  `form:"coach_id" binding:"omitempty,gt=0"`
	HallID           *int64  `form:"hall_id" binding:"omitempty,gt=0"`
	SpecializationID *int64  `form:"specialization_id" binding:"omitempty,gt=0"`
	ActivityStatus   *string `form:"activity_status" binding:"omitempty,oneof=active inactive"`
	Sort             *string `form:"sort" binding:"omitempty,oneof=name members_desc"`
	Limit            int     `form:"limit" binding:"omitempty,groups_page_limit"`
	Offset           int     `form:"offset" binding:"omitempty,gte=0"`
}

type GetGroupsV1Response struct {
	Groups []GroupV1Response `json:"groups"`
	Total  int64             `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
}

type PostGroupMemberV1Request struct {
	AthleteID int64 `json:"athlete_id" binding:"required,gt=0"`
}

type GroupMemberV1Response struct {
	AthleteID      int64     `json:"athlete_id"`
	LastName       string    `json:"last_name"`
	FirstName      string    `json:"first_name"`
	Patronymic     *string   `json:"patronymic,omitempty"`
	Phone          *string   `json:"phone,omitempty"`
	BirthDate      DateOnly  `json:"birth_date"`
	ActivityStatus string    `json:"activity_status"`
	CreatedAt      time.Time `json:"created_at"`
}

type GetGroupMembersV1Response struct {
	Members []GroupMemberV1Response `json:"members"`
}

type GetGroupMemberCandidatesV1Query struct {
	Q      string `form:"q" binding:"omitempty,athletes_search_q_max"`
	Limit  int    `form:"limit" binding:"omitempty,athletes_page_limit"`
	Offset int    `form:"offset" binding:"omitempty,gte=0"`
}

type PostGroupScheduleRuleV1Request struct {
	Recurrence string    `json:"recurrence" binding:"required,group_schedule_recurrence"`
	OnceDate   *DateOnly `json:"once_date,omitempty"`
	DaysOfWeek []int     `json:"days_of_week,omitempty"`
	StartTime  TimeOnly  `json:"start_time" binding:"required"`
	EndTime    TimeOnly  `json:"end_time" binding:"required"`
	UntilDate  *DateOnly `json:"until_date,omitempty"`
	Note       *string   `json:"note,omitempty" binding:"omitempty,schedule_rule_note_max"`
}

type PutGroupScheduleRuleV1Request struct {
	Recurrence string    `json:"recurrence" binding:"required,group_schedule_recurrence"`
	OnceDate   *DateOnly `json:"once_date,omitempty"`
	DaysOfWeek []int     `json:"days_of_week,omitempty"`
	StartTime  TimeOnly  `json:"start_time" binding:"required"`
	EndTime    TimeOnly  `json:"end_time" binding:"required"`
	UntilDate  *DateOnly `json:"until_date,omitempty"`
	Note       *string   `json:"note,omitempty" binding:"omitempty,schedule_rule_note_max"`
}

type GroupScheduleRuleV1Response struct {
	ID         int64     `json:"id"`
	GroupID    int64     `json:"group_id"`
	Recurrence string    `json:"recurrence"`
	OnceDate   *DateOnly `json:"once_date,omitempty"`
	DaysOfWeek []int     `json:"days_of_week,omitempty"`
	StartTime  TimeOnly  `json:"start_time"`
	EndTime    TimeOnly  `json:"end_time"`
	UntilDate  *DateOnly `json:"until_date,omitempty"`
	Note       *string   `json:"note,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type GetGroupScheduleRulesV1Response struct {
	Rules []GroupScheduleRuleV1Response `json:"rules"`
}
