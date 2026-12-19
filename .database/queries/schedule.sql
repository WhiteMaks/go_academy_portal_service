-- name: GetScheduleFilterOptionsV1 :one
SELECT
	COALESCE(
		(SELECT json_agg(row_to_json(branch_row)) FROM unnest((source.result).branches) AS branch_row),
		'[]'::json
	) AS branches,
	COALESCE(
		(SELECT json_agg(row_to_json(hall_row)) FROM unnest((source.result).halls) AS hall_row),
		'[]'::json
	) AS halls,
	COALESCE(
		(SELECT json_agg(row_to_json(coach_row)) FROM unnest((source.result).coaches) AS coach_row),
		'[]'::json
	) AS coaches,
	COALESCE(
		(SELECT json_agg(row_to_json(group_row)) FROM unnest((source.result).groups) AS group_row),
		'[]'::json
	) AS groups
FROM (
	SELECT root.get_schedule_filter_options_v1(sqlc.arg('p_include_inactive_groups')) AS result
) AS source;

-- name: GetScheduleEventsV1 :many
SELECT
	(row).occurrence_date::date AS occurrence_date,
	(row).start_time::time AS start_time,
	(row).end_time::time AS end_time,
	(row).group_id::bigint AS group_id,
	(row).group_name::varchar AS group_name,
	(row).rule_id::bigint AS rule_id,
	(row).recurrence::root.group_schedule_recurrence AS recurrence,
	(row).coach_ids::bigint[] AS coach_ids,
	(row).coach_last_names::text[] AS coach_last_names,
	(row).coach_first_names::text[] AS coach_first_names,
	(row).coach_patronymics::text[] AS coach_patronymics,
	(row).hall_id::bigint AS hall_id,
	(row).hall_name::varchar AS hall_name,
	(row).branch_id::bigint AS branch_id,
	(row).branch_name::varchar AS branch_name,
	(row).note AS note,
	COALESCE((row).cancelled::boolean, FALSE) AS cancelled
FROM (
	SELECT
		unnest
	FROM root.get_schedule_events_v1(
		sqlc.arg('p_from'),
		sqlc.arg('p_to'),
		sqlc.narg('p_branch_id'),
		sqlc.narg('p_hall_id'),
		sqlc.narg('p_coach_id'),
		sqlc.narg('p_activity_status')
	) AS unnest
) AS source(row);