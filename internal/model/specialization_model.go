package model

import "time"

type PostSpecializationV1Request struct {
	Name string `json:"name" binding:"required,min=1,specialization_name_max"`
}

type PutSpecializationV1Request struct {
	Name           string `json:"name" binding:"required,min=1,specialization_name_max"`
	ActivityStatus string `json:"activity_status" binding:"required,oneof=active inactive"`
	Archive        bool   `json:"archive"`
}

func (r PutSpecializationV1Request) AsCreateShape() PostSpecializationV1Request {
	return PostSpecializationV1Request{Name: r.Name}
}

type SpecializationV1Response struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	ActivityStatus string     `json:"activity_status"`
	ArchivedAt     *time.Time `json:"archived_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	GroupsCount    *int64     `json:"groups_count,omitempty"`
	CoachesCount   *int64     `json:"coaches_count,omitempty"`
}

type GetSpecializationsV1Query struct {
	Q               string  `form:"q" binding:"omitempty,specializations_search_q_max"`
	ActivityStatus  *string `form:"activity_status" binding:"omitempty,oneof=active inactive"`
	IncludeArchived *bool   `form:"include_archived"`
	Limit           int     `form:"limit" binding:"omitempty,specializations_page_limit"`
	Offset          int     `form:"offset" binding:"omitempty,gte=0"`
}

type GetSpecializationsV1Response struct {
	Specializations []SpecializationV1Response `json:"specializations"`
	Total           int64                      `json:"total"`
	Limit           int                        `json:"limit"`
	Offset          int                        `json:"offset"`
}
