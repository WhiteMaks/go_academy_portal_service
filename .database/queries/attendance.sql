-- name: GetGroupAttendanceV1 :many
SELECT
    (row).athlete_id::bigint AS athlete_id,
    (row).status::root.attendance_status AS status,
    (row).updated_at::timestamptz AS updated_at
FROM (
    SELECT
        unnest
    FROM root.get_group_attendance_v1(
        sqlc.arg('p_group_id'),
        sqlc.arg('p_session_id')
    ) AS unnest
) AS source(row);

-- name: UpsertGroupAttendanceV1 :many
SELECT
    (row).item_type::text AS item_type,
    (row).athlete_id::bigint AS athlete_id,
    CASE WHEN (row).status IS NULL THEN '' ELSE (row).status::text END AS status,
    (row).updated_at::timestamptz AS updated_at,
    COALESCE((row).warning_code, '')::text AS warning_code,
    COALESCE((row).warning_message, '')::text AS warning_message,
    COALESCE((row).projected_remaining, 0)::integer AS projected_remaining
FROM (
    SELECT
        unnest
    FROM root.upsert_group_attendance_v1(
        sqlc.arg('p_group_id'),
        sqlc.arg('p_session_id'),
        sqlc.arg('p_marks')::root.group_attendance_mark_input_v1[]
    ) AS unnest
) AS source(row);

-- name: GetTrainingSessionV1 :one
SELECT
    (row).id::bigint AS id,
    (row).group_id::bigint AS group_id,
    (row).rule_id::bigint AS rule_id,
    (row).occurrence_date::date AS occurrence_date,
    (row).start_time::time AS start_time,
    (row).end_time::time AS end_time
FROM (
    SELECT
        root.get_training_session_v1(sqlc.arg('p_session_id')) AS row
) AS source;

-- name: EnsureTrainingSessionV1 :one
SELECT root.ensure_training_session_v1(
    sqlc.arg('p_group_id'),
    sqlc.arg('p_rule_id'),
    sqlc.arg('p_occurrence_date'),
    sqlc.arg('p_start_time')
) AS session_id;

-- name: GetAttendanceSessionsSummaryV1 :many
SELECT
    (row).session_id::bigint AS session_id,
    (row).group_id::bigint AS group_id,
    (row).title::varchar AS title,
    (row).hall_name::varchar AS hall_name,
    (row).rule_id::bigint AS rule_id,
    (row).occurrence_date::date AS occurrence_date,
    (row).start_time::time AS start_time,
    (row).end_time::time AS end_time,
    (row).present::bigint AS present,
    (row).absent::bigint AS absent,
    (row).sick::bigint AS sick,
    (row).unmarked::bigint AS unmarked,
    (row).session_phase::text AS session_phase,
    COALESCE((row).cancelled::boolean, FALSE) AS cancelled
FROM (
    SELECT
        unnest
    FROM root.get_attendance_sessions_summary_v1(
        sqlc.arg('p_occurrence_date')
    ) AS unnest
) AS source(row);