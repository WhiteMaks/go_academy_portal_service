-- name: GetScheduleEventsV1 :many
SELECT
	(row).occurrence_date::date AS occurrence_date,
	(row).start_time::time AS start_time,
	(row).end_time::time AS end_time,
	(row).group_id::bigint AS group_id,
	(row).group_name::varchar AS group_name,
	(row).rule_id::bigint AS rule_id,
	(row).recurrence::root.group_schedule_recurrence AS recurrence,
	(row).coach_id::bigint AS coach_id,
	(row).coach_last_name::varchar AS coach_last_name,
	(row).coach_first_name::varchar AS coach_first_name,
	(row).coach_patronymic AS coach_patronymic,
	(row).hall_id::bigint AS hall_id,
	(row).hall_name::varchar AS hall_name,
	(row).branch_id::bigint AS branch_id,
	(row).branch_name::varchar AS branch_name,
	(row).note AS note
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