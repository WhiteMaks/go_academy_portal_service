-- name: CreateGroupV1 :one
SELECT *
FROM root.create_group_v1(
    sqlc.arg('p_name'),
    sqlc.arg('p_coach_ids')::bigint[],
    sqlc.arg('p_hall_id'),
    sqlc.arg('p_specialization_id'),
    sqlc.narg('p_age_label'),
    sqlc.narg('p_note')
);

-- name: GetGroupsV1 :many
SELECT
    (row).id::bigint AS id,
    (row).name::varchar AS name,
    (row).hall_id::bigint AS hall_id,
    (row).specialization_id::bigint AS specialization_id,
    (row).specialization_name AS specialization_name,
    (row).specialization_archived::boolean AS specialization_archived,
    (row).age_label AS age_label,
    (row).note AS note,
    (row).activity_status::root.group_activity_status AS activity_status,
    (row).archived_at AS archived_at,
    (row).created_at::timestamptz AS created_at,
    (row).updated_at::timestamptz AS updated_at,
    (row).members_count::bigint AS members_count,
    (row).schedule_summary AS schedule_summary,
    (row).coach_ids::bigint[] AS coach_ids,
    (row).coach_last_names::text[] AS coach_last_names,
    (row).coach_first_names::text[] AS coach_first_names,
    (row).coach_patronymics::text[] AS coach_patronymics,
    (row).coach_activity_statuses::root.coach_activity_status[] AS coach_activity_statuses,
    (row).hall_name::varchar AS hall_name,
    (row).hall_activity_status::root.hall_activity_status AS hall_activity_status,
    (row).branch_id AS branch_id,
    (row).branch_name AS branch_name
FROM (
    SELECT
        unnest
    FROM root.get_groups_v1(
        sqlc.narg('p_q'),
        sqlc.narg('p_coach_id'),
        sqlc.narg('p_hall_id'),
        sqlc.narg('p_specialization_id'),
        sqlc.narg('p_activity_status'),
        sqlc.narg('p_sort'),
        sqlc.narg('p_limit'),
        sqlc.narg('p_offset')
    ) AS unnest
) AS source(row);

-- name: CountGroupsV1 :one
SELECT root.count_groups_v1(
    sqlc.narg('p_q'),
    sqlc.narg('p_coach_id'),
    sqlc.narg('p_hall_id'),
    sqlc.narg('p_specialization_id'),
    sqlc.narg('p_activity_status')
);

-- name: GetGroupV1 :one
SELECT
    (row).id::bigint AS id,
    (row).name::varchar AS name,
    (row).hall_id::bigint AS hall_id,
    (row).specialization_id::bigint AS specialization_id,
    (row).specialization_name AS specialization_name,
    (row).specialization_archived::boolean AS specialization_archived,
    (row).age_label AS age_label,
    (row).note AS note,
    (row).activity_status::root.group_activity_status AS activity_status,
    (row).archived_at AS archived_at,
    (row).created_at::timestamptz AS created_at,
    (row).updated_at::timestamptz AS updated_at,
    (row).members_count::bigint AS members_count,
    (row).schedule_summary AS schedule_summary,
    (row).coach_ids::bigint[] AS coach_ids,
    (row).coach_last_names::text[] AS coach_last_names,
    (row).coach_first_names::text[] AS coach_first_names,
    (row).coach_patronymics::text[] AS coach_patronymics,
    (row).coach_activity_statuses::root.coach_activity_status[] AS coach_activity_statuses,
    (row).hall_name::varchar AS hall_name,
    (row).hall_activity_status::root.hall_activity_status AS hall_activity_status,
    (row).branch_id AS branch_id,
    (row).branch_name AS branch_name
FROM (
    SELECT root.get_group_v1(sqlc.arg('p_id')) AS row
) AS source;

-- name: UpdateGroupV1 :one
SELECT *
FROM root.update_group_v1(
    sqlc.arg('p_id'),
    sqlc.arg('p_name'),
    sqlc.arg('p_coach_ids')::bigint[],
    sqlc.arg('p_specialization_id'),
    sqlc.narg('p_age_label'),
    sqlc.narg('p_note'),
    sqlc.arg('p_activity_status')
);

-- name: GetGroupMembersV1 :many
SELECT
    (row).athlete_id::bigint AS athlete_id,
    (row).last_name::varchar AS last_name,
    (row).first_name::varchar AS first_name,
    (row).patronymic AS patronymic,
    COALESCE((row).phone::varchar, '')::varchar AS phone,
    (row).activity_status::root.athlete_activity_status AS activity_status,
    (row).birth_date::date AS birth_date,
    (row).member_created_at::timestamptz AS member_created_at
FROM (
    SELECT
        unnest
    FROM root.get_group_members_v1(sqlc.arg('p_group_id')) AS unnest
) AS source(row);

-- name: AddGroupMemberV1 :one
SELECT *
FROM root.add_group_member_v1(
    sqlc.arg('p_group_id'),
    sqlc.arg('p_athlete_id')
);

-- name: RemoveGroupMemberV1 :exec
SELECT root.remove_group_member_v1(
    sqlc.arg('p_group_id'),
    sqlc.arg('p_athlete_id')
);

-- name: GetGroupMemberCandidatesV1 :many
SELECT *
FROM root.get_group_member_candidates_v1(
    sqlc.arg('p_group_id'),
    sqlc.narg('p_q'),
    sqlc.narg('p_limit'),
    sqlc.narg('p_offset')
);

-- name: CountGroupMemberCandidatesV1 :one
SELECT root.count_group_member_candidates_v1(
    sqlc.arg('p_group_id'),
    sqlc.narg('p_q')
);

-- name: CreateGroupScheduleRuleV1 :one
SELECT *
FROM root.create_group_schedule_rule_v1(
    sqlc.arg('p_group_id'),
    sqlc.arg('p_recurrence'),
    sqlc.narg('p_once_date'),
    sqlc.narg('p_days_of_week')::integer[],
    sqlc.arg('p_start_time'),
    sqlc.arg('p_end_time'),
    sqlc.narg('p_until_date'),
    sqlc.narg('p_note')
);

-- name: GetGroupScheduleRulesV1 :many
SELECT *
FROM root.get_group_schedule_rules_v1(sqlc.arg('p_group_id'));

-- name: UpdateGroupScheduleRuleV1 :one
SELECT *
FROM root.update_group_schedule_rule_v1(
    sqlc.arg('p_group_id'),
    sqlc.arg('p_rule_id'),
    sqlc.arg('p_recurrence'),
    sqlc.narg('p_once_date'),
    sqlc.narg('p_days_of_week')::integer[],
    sqlc.arg('p_start_time'),
    sqlc.arg('p_end_time'),
    sqlc.narg('p_until_date'),
    sqlc.narg('p_note')
);

-- name: DeleteGroupScheduleRuleV1 :exec
SELECT root.delete_group_schedule_rule_v1(
    sqlc.arg('p_group_id'),
    sqlc.arg('p_rule_id')
);