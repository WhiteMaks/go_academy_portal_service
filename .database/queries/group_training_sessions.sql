-- name: ListGroupTrainingSessionsV1 :many
SELECT
	(row).rule_id::bigint AS rule_id,
	(row).occurrence_date::date AS occurrence_date,
	(row).start_time::time AS start_time,
	(row).end_time::time AS end_time,
	(row).status::text AS status,
	(row).session_id::bigint AS session_id,
	(row).hall_id::bigint AS hall_id,
	(row).hall_name::varchar AS hall_name,
	(row).branch_id::bigint AS branch_id,
	(row).branch_name::varchar AS branch_name,
	(row).coach_ids::bigint[] AS coach_ids,
	(row).coach_last_names::text[] AS coach_last_names,
	(row).coach_first_names::text[] AS coach_first_names,
	(row).coach_patronymics::text[] AS coach_patronymics
FROM (
	SELECT
		unnest
	FROM root.list_group_training_sessions_v1(
		sqlc.arg('p_group_id'),
		sqlc.arg('p_from'),
		sqlc.arg('p_to')
	) AS unnest
) AS source(row);

-- name: CancelTrainingSessionsV1 :exec
SELECT root.cancel_training_sessions_v1(
	sqlc.arg('p_group_id'),
	sqlc.arg('p_slots')::root.training_session_slot_v1[],
	sqlc.narg('p_cancelled_by_user_id'),
	sqlc.narg('p_reason')
);

-- name: RestoreTrainingSessionsV1 :exec
SELECT root.restore_training_sessions_v1(
	sqlc.arg('p_group_id'),
	sqlc.arg('p_slots')::root.training_session_slot_v1[]
);