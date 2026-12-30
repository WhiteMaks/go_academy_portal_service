package database

import (
	"database/sql"
	"database/sql/driver"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
)

// validRowsForManyQuery returns sqlmock rows with one scannable row for :many helpers.
func validRowsForManyQuery(name string) *sqlmock.Rows {
	now := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	date := time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)

	switch name {
	case "ListAthleteMemberGroupsV1":
		return sqlmock.NewRows([]string{"id", "name"}).AddRow(int64(1), "grp")
	case "GetGroupMembersV1":
		return sqlmock.NewRows([]string{"athlete_id", "status", "updated_at"}).
			AddRow(int64(1), "present", now)
	case "GetGroupAttendanceV1":
		return sqlmock.NewRows([]string{"athlete_id", "status", "updated_at"}).
			AddRow(int64(1), "present", now)
	case "UpsertGroupAttendanceV1":
		return sqlmock.NewRows([]string{"item_type", "athlete_id", "status", "updated_at", "warning_code", "warning_message", "projected_remaining"}).
			AddRow("mark", int64(1), "present", now, "", "", int32(0))
	case "GetDashboardBirthdaysV1":
		return sqlmock.NewRows([]string{
			"person_kind", "id", "last_name", "first_name", "patronymic", "birth_date",
			"occurrence_date", "day_offset", "relative_label", "turning_age",
		}).AddRow("athlete", int64(1), "L", "F", "", date, date, int32(0), "today", int32(10))
	case "GetAttendanceSessionsSummaryV1":
		return sqlmock.NewRows([]string{
			"session_id", "group_id", "title", "hall_name", "rule_id", "occurrence_date",
			"start_time", "end_time", "present", "absent", "sick", "unmarked", "session_phase", "cancelled",
		}).AddRow(int64(2), int64(1), "G", "H", int64(3), date, now, now, int64(0), int64(0), int64(0), int64(0), "upcoming", false)
	case "ListGroupTrainingSessionsV1":
		return sqlmock.NewRows([]string{
			"rule_id", "occurrence_date", "start_time", "end_time", "status", "session_id",
			"hall_id", "hall_name", "branch_id", "branch_name",
			"coach_ids", "coach_last_names", "coach_first_names", "coach_patronymics",
		}).AddRow(int64(1), date, now, now, "scheduled", int64(0), int64(2), "H", int64(3), "B",
			pq.Array([]int64{1}), pq.Array([]string{"c"}), pq.Array([]string{"C"}), pq.Array([]string{""}))
	case "ListActiveAthleteSubscriptionsV1":
		return sqlmock.NewRows([]string{"id", "subscription_type", "status", "valid_from", "valid_until", "sessions_total", "sessions_remaining", "payment_record_id", "created_at", "updated_at"}).
			AddRow(int64(1), "monthly", "active", sql.NullTime{}, sql.NullTime{}, sql.NullInt32{}, sql.NullInt32{}, sql.NullInt64{}, now, now)
	case "ListAthletePaymentRecordsTailV1":
		return sqlmock.NewRows([]string{"id", "kind", "amount_cents", "paid_at", "method", "months_count", "sessions_count", "note", "created_at", "sessions_remaining_after", "subscription_id"}).
			AddRow(int64(1), "monthly", int64(100), date, "cash", int32(1), int32(0), "", now, int32(5), int64(2))
	case "GetAthletePaymentAlertsV1":
		return sqlmock.NewRows([]string{"athlete_id", "code", "label", "detail"}).
			AddRow(int64(1), "low", "label", "detail")
	case "GetBranchesV1":
		return sqlmock.NewRows([]string{"id", "name", "address", "note", "activity_status", "archived_at", "created_at", "updated_at", "halls_count"}).
			AddRow(int64(1), "B", "addr", sql.NullString{}, "active", sql.NullTime{}, now, now, int32(1))
	case "GetBranchHallsV1":
		return sqlmock.NewRows([]string{"id", "name", "activity_status", "archived_at", "created_at", "updated_at"}).
			AddRow(int64(1), "H", "active", sql.NullTime{}, now, now)
	case "GetSpecializationsV1":
		return sqlmock.NewRows([]string{"id", "name", "activity_status", "archived_at", "created_at", "updated_at", "groups_count"}).
			AddRow(int64(1), "S", "active", sql.NullTime{}, now, now, int32(0))
	case "GetGroupScheduleRulesV1":
		return sqlmock.NewRows([]string{"id", "group_id", "recurrence", "once_date", "days_of_week", "start_time", "end_time", "until_date", "note", "created_at", "updated_at"}).
			AddRow(int64(1), int64(2), "weekly", sql.NullTime{}, pq.Array([]int32{1}), now, now, sql.NullTime{}, sql.NullString{}, now, now)
	case "GetAthletesV1":
		return sqlmock.NewRows(athleteListSelectCols()).AddRow(athleteListSelectDriverValues(now)...)
	case "GetGroupMemberCandidatesV1", "GetAthleteLinkedPeerCandidatesV1":
		return sqlmock.NewRows(athleteSelectCols()).AddRow(athleteSelectDriverValues(now)...)
	case "GetCoachesV1":
		return sqlmock.NewRows([]string{"id", "last_name", "first_name", "patronymic", "phone", "note", "birth_date", "activity_status", "archived_at", "created_at", "updated_at", "specialization_ids", "specialization_names", "groups_count", "kyokushin_qualification_code"}).
			AddRow(int64(1), "L", "F", sql.NullString{}, "+79001234567", sql.NullString{}, date, "active", sql.NullTime{}, now, now, pq.Array([]int64{1}), pq.Array([]string{"s"}), int32(0), sql.NullString{})
	case "GetGroupsV1":
		return sqlmock.NewRows([]string{"id", "name", "hall_id", "specialization_id", "specialization_name", "specialization_archived", "age_label", "note", "activity_status", "archived_at", "created_at", "updated_at", "members_count", "schedule_summary", "coach_ids", "coach_last_names", "coach_first_names", "coach_patronymics", "coach_activity_statuses", "hall_name", "hall_activity_status", "branch_id", "branch_name"}).
			AddRow(int64(1), "G", int64(1), int64(1), "spec", false, sql.NullString{}, sql.NullString{}, "active", sql.NullTime{}, now, now, int32(0), sql.NullString{}, pq.Array([]int64{1}), pq.Array([]string{"c"}), pq.Array([]string{"C"}), pq.Array([]string{""}), pq.Array([]string{"active"}), "hall", "active", nil, nil)
	case "GetPaymentsOverviewV1":
		return sqlmock.NewRows([]string{"segment", "athlete_id", "last_name", "first_name", "patronymic", "pricing_group_id", "pricing_group_name", "billing_mode", "sessions_remaining", "active_batches_count", "activity_status", "head_subscription_type", "head_sessions_remaining", "head_sessions_total"}).
			AddRow("ok", int64(1), "L", "F", "", int64(0), "", "monthly", int32(1), int32(0), "active", "monthly", int32(1), int32(12))
	case "GetScheduleEventsV1":
		return sqlmock.NewRows([]string{"occurrence_date", "start_time", "end_time", "group_id", "group_name", "rule_id", "recurrence", "coach_ids", "coach_last_names", "coach_first_names", "coach_patronymics", "hall_id", "hall_name", "branch_id", "branch_name", "note", "cancelled"}).
			AddRow(date, now, now, int64(1), "G", int64(2), "weekly", pq.Array([]int64{1}), pq.Array([]string{"c"}), pq.Array([]string{"C"}), pq.Array([]string{""}), int64(3), "H", int64(4), "B", nil, false)
	case "ListAthleteBillingTimelineV1":
		return sqlmock.NewRows([]string{"occurred_at", "entry_type", "payment_id", "payment_kind", "amount_cents", "paid_at", "method", "months_count", "sessions_count", "note", "charge_id", "group_id", "group_name", "session_date", "sessions_delta", "charge_athlete_id", "charge_athlete_full_name", "attendance_mark_athlete_id", "attendance_mark_athlete_full_name", "is_debt_charge", "sessions_balance_after"}).
			AddRow(now, "payment", int64(1), "monthly", int64(10), date, "cash", int32(0), int32(0), "", int64(0), int64(0), "", date, int32(0), int64(0), "", int64(0), "", false, int32(0))
	default:
		return sqlmock.NewRows([]string{"x"}).AddRow("x")
	}
}

func athleteSelectCols() []string {
	return []string{
		"id", "last_name", "first_name", "patronymic", "birth_date", "phone",
		"parent_last_name", "parent_first_name", "parent_patronymic", "parent_birth_date", "parent_phone", "note",
		"activity_status", "archived_at", "created_at", "updated_at",
		"identity_document_kind", "identity_series", "identity_number", "identity_issued_on", "identity_issued_by", "identity_unit_code",
		"parent2_last_name", "parent2_first_name", "parent2_patronymic", "parent2_birth_date", "parent2_phone",
		"kyokushin_qualification_code", "sessions_remaining",
	}
}

func athleteSelectDriverValues(now time.Time) []driver.Value {
	return []driver.Value{
		int64(1), "ln", "fn", sql.NullString{}, now, sql.NullString{},
		sql.NullString{}, sql.NullString{}, sql.NullString{}, sql.NullTime{}, sql.NullString{}, sql.NullString{},
		"active", sql.NullTime{}, now, now,
		sql.NullString{}, sql.NullString{}, sql.NullString{}, sql.NullTime{}, sql.NullString{}, sql.NullString{},
		sql.NullString{}, sql.NullString{}, sql.NullString{}, sql.NullTime{}, sql.NullString{},
		sql.NullString{}, int32(0),
	}
}

func athleteListSelectCols() []string {
	cols := athleteSelectCols()
	return append(cols,
		"billing_mode", "billing_mode_normalized", "tariff_override",
		"pricing_group_id", "pricing_group_name", "unit_amount_cents", "amount_label",
	)
}

func athleteListSelectDriverValues(now time.Time) []driver.Value {
	sentinelDate := time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	return []driver.Value{
		int64(1), "ln", "fn", "", now, "",
		"", "", "", sentinelDate, "",
		"", "active", sentinelDate, now, now,
		"", "", "", sentinelDate, "", "",
		"", "", "", sentinelDate, "",
		"", int32(0),
		"monthly", "monthly", "inherit_group",
		int64(1), "Kids", int64(450000), "per_month",
	}
}
