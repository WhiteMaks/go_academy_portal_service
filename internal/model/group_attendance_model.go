package model

import "time"

type AttendanceMarkV1 struct {
	AthleteID int64  `json:"athlete_id" binding:"required,gt=0"`
	Status    string `json:"status" binding:"required,oneof=present absent sick"`
}

type AttendanceMarkResponseV1 struct {
	AthleteID int64     `json:"athlete_id"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GetGroupAttendanceV1Query struct {
	SessionID int64 `form:"session_id" binding:"required,gt=0"`
}

type AthletePaymentAlertV1 struct {
	AthleteID int64  `json:"athlete_id"`
	Code      string `json:"code"`
	Label     string `json:"label"`
	Detail    string `json:"detail,omitempty"`
}

type GetGroupAttendanceV1Response struct {
	GroupID        int64                      `json:"group_id"`
	SessionID      int64                      `json:"session_id"`
	RuleID         int64                      `json:"rule_id"`
	OccurrenceDate DateOnly                   `json:"occurrence_date"`
	StartTime      TimeOnly                   `json:"start_time"`
	EndTime        TimeOnly                   `json:"end_time"`
	Marks          []AttendanceMarkResponseV1 `json:"marks"`
	PaymentAlerts  []AthletePaymentAlertV1    `json:"payment_alerts,omitempty"`
	Warnings       []AttendanceWarningV1      `json:"warnings,omitempty"`
}

type PutGroupAttendanceV1Request struct {
	SessionID int64              `json:"session_id" binding:"required,gt=0"`
	Marks     []AttendanceMarkV1 `json:"marks" binding:"dive"`
}

type GetAttendanceSessionsSummaryV1Query struct {
	OccurrenceDate DateOnly `form:"occurrence_date" binding:"required"`
}

type AttendanceSessionSummaryV1 struct {
	SessionID      int64    `json:"session_id"`
	GroupID        int64    `json:"group_id"`
	Title          string   `json:"title"`
	HallName       string   `json:"hall_name"`
	RuleID         int64    `json:"rule_id"`
	OccurrenceDate DateOnly `json:"occurrence_date"`
	StartTime      TimeOnly `json:"start_time"`
	EndTime        TimeOnly `json:"end_time"`
	Present        int64    `json:"present"`
	Absent         int64    `json:"absent"`
	Sick           int64    `json:"sick"`
	Unmarked       int64    `json:"unmarked"`
	SessionPhase   string   `json:"session_phase"`
	Cancelled      bool     `json:"cancelled"`
}
