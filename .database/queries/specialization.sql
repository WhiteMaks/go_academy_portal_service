-- name: CreateSpecializationV1 :one
SELECT *
FROM root.create_specialization_v1(sqlc.arg('p_name'));

-- name: GetSpecializationsV1 :many
SELECT
    (row).id::bigint AS id,
    (row).name::varchar AS name,
    (row).activity_status::root.specialization_activity_status AS activity_status,
    (row).archived_at AS archived_at,
    (row).created_at::timestamptz AS created_at,
    (row).updated_at::timestamptz AS updated_at,
    (row).groups_count::bigint AS groups_count,
    (row).coaches_count::bigint AS coaches_count
FROM (
    SELECT
        unnest
    FROM root.get_specializations_v1(
        sqlc.narg('p_q'),
        sqlc.narg('p_activity_status'),
        sqlc.narg('p_include_archived'),
        sqlc.narg('p_limit'),
        sqlc.narg('p_offset')
    ) AS unnest
) AS source(row);

-- name: CountSpecializationsV1 :one
SELECT root.count_specializations_v1(
    sqlc.narg('p_q'),
    sqlc.narg('p_activity_status'),
    sqlc.narg('p_include_archived')
);

-- name: GetSpecializationV1 :one
SELECT *
FROM root.get_specialization_v1(sqlc.arg('p_id'));

-- name: UpdateSpecializationV1 :one
SELECT *
FROM root.update_specialization_v1(
    sqlc.arg('p_id'),
    sqlc.arg('p_name'),
    sqlc.arg('p_activity_status'),
    sqlc.narg('p_archive')
);