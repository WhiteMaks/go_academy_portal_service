-- name: CreateCoachV1 :one
SELECT *
FROM root.create_coach_v1(
    sqlc.arg('p_last_name'),
    sqlc.arg('p_first_name'),
    sqlc.narg('p_patronymic'),
    sqlc.arg('p_phone'),
    sqlc.arg('p_specialization_ids')::bigint[],
    sqlc.narg('p_note'),
    sqlc.arg('p_birth_date')
);

-- name: GetCoachesV1 :many
SELECT
    (row).id::bigint AS id,
    (row).last_name::varchar AS last_name,
    (row).first_name::varchar AS first_name,
    (row).patronymic AS patronymic,
    (row).phone::varchar AS phone,
    (row).note AS note,
    (row).birth_date::date AS birth_date,
    (row).activity_status::root.coach_activity_status AS activity_status,
    (row).archived_at AS archived_at,
    (row).created_at::timestamptz AS created_at,
    (row).updated_at::timestamptz AS updated_at,
    (row).specialization_ids::bigint[] AS specialization_ids,
    (row).specialization_names::text[] AS specialization_names,
    (row).groups_count::bigint AS groups_count
FROM (
    SELECT
        unnest
    FROM root.get_coaches_v1(
        sqlc.narg('p_q'),
        sqlc.narg('p_limit'),
        sqlc.narg('p_offset')
    ) AS unnest
) AS source(row);

-- name: CountCoachesV1 :one
SELECT root.count_coaches_v1(sqlc.narg('p_q'));

-- name: GetCoachV1 :one
SELECT
    (row).id::bigint AS id,
    (row).last_name::varchar AS last_name,
    (row).first_name::varchar AS first_name,
    (row).patronymic AS patronymic,
    (row).phone::varchar AS phone,
    (row).note AS note,
    (row).birth_date::date AS birth_date,
    (row).activity_status::root.coach_activity_status AS activity_status,
    (row).archived_at AS archived_at,
    (row).created_at::timestamptz AS created_at,
    (row).updated_at::timestamptz AS updated_at,
    (row).specialization_ids::bigint[] AS specialization_ids,
    (row).specialization_names::text[] AS specialization_names
FROM (
    SELECT root.get_coach_v1(sqlc.arg('p_id')) AS row
) AS source;

-- name: UpdateCoachV1 :one
SELECT *
FROM root.update_coach_v1(
    sqlc.arg('p_id'),
    sqlc.arg('p_last_name'),
    sqlc.arg('p_first_name'),
    sqlc.narg('p_patronymic'),
    sqlc.arg('p_phone'),
    sqlc.arg('p_specialization_ids')::bigint[],
    sqlc.narg('p_note'),
    sqlc.arg('p_activity_status'),
    sqlc.arg('p_birth_date')
);