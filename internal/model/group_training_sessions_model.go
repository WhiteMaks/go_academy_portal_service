package model

const (
	GroupTrainingSessionsMaxSpanDays = 93
	GroupTrainingSessionsMaxSlots    = 100
)

type GroupTrainingSessionSlotV1 struct {
	RuleID         int64    `json:"rule_id" binding:"required,gt=0"`
	OccurrenceDate DateOnly `json:"occurrence_date" binding:"required"`
	StartTime      TimeOnly `json:"start_time" binding:"required"`
}

type GetGroupTrainingSessionsV1Query struct {
	From DateOnly `form:"from" binding:"required"`
	To   DateOnly `form:"to" binding:"required"`
}

type GroupTrainingSessionCoachEmbedV1 struct {
	ID         int64   `json:"id"`
	LastName   string  `json:"last_name"`
	FirstName  string  `json:"first_name"`
	Patronymic *string `json:"patronymic,omitempty"`
}

type GroupTrainingSessionHallEmbedV1 struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	BranchID   int64  `json:"branch_id"`
	BranchName string `json:"branch_name"`
}

type GroupTrainingSessionV1Response struct {
	RuleID         int64                              `json:"rule_id"`
	OccurrenceDate DateOnly                           `json:"occurrence_date"`
	StartTime      TimeOnly                           `json:"start_time"`
	EndTime        TimeOnly                           `json:"end_time"`
	Status         string                             `json:"status"`
	SessionID      *int64                             `json:"session_id,omitempty"`
	Hall           GroupTrainingSessionHallEmbedV1    `json:"hall"`
	Coaches        []GroupTrainingSessionCoachEmbedV1 `json:"coaches"`
}

type GetGroupTrainingSessionsV1Response struct {
	Sessions []GroupTrainingSessionV1Response `json:"sessions"`
	From     DateOnly                         `json:"from"`
	To       DateOnly                         `json:"to"`
	Total    int                              `json:"total"`
}

type PostGroupTrainingSessionsCancelV1Request struct {
	Slots  []GroupTrainingSessionSlotV1 `json:"slots" binding:"required,min=1,max=100,dive"`
	Reason *string                      `json:"reason,omitempty" binding:"omitempty,max=500"`
}

type PostGroupTrainingSessionsRestoreV1Request struct {
	Slots []GroupTrainingSessionSlotV1 `json:"slots" binding:"required,min=1,max=100,dive"`
}
