-- name: CreateHallV1 :one
SELECT *
FROM root.create_hall_v1(
    sqlc.arg('p_branch_id'),
    sqlc.arg('p_name'),
    sqlc.narg('p_subtitle'),
    sqlc.narg('p_note')
);

-- name: GetBranchHallsV1 :many
SELECT
    (row).id::bigint AS id,
    (row).branch_id::bigint AS branch_id,
    (row).name::varchar AS name,
    (row).subtitle AS subtitle,
    (row).note AS note,
    (row).activity_status::root.hall_activity_status AS activity_status,
    (row).archived_at AS archived_at,
    (row).created_at::timestamptz AS created_at,
    (row).updated_at::timestamptz AS updated_at,
    (row).groups_count::bigint AS groups_count
FROM (
    SELECT
        unnest
    FROM root.get_branch_halls_v1(
        sqlc.arg('p_branch_id'),
        sqlc.narg('p_q'),
        sqlc.narg('p_limit'),
        sqlc.narg('p_offset')
    ) AS unnest
) AS source(row);

-- name: CountBranchHallsV1 :one
SELECT root.count_branch_halls_v1(
    sqlc.arg('p_branch_id'),
    sqlc.narg('p_q')
);

-- name: GetHallV1 :one
SELECT *
FROM root.get_hall_v1(sqlc.arg('p_id'));

-- name: UpdateHallV1 :one
SELECT *
FROM root.update_hall_v1(
    sqlc.arg('p_id'),
    sqlc.arg('p_name'),
    sqlc.narg('p_subtitle'),
    sqlc.narg('p_note'),
    sqlc.arg('p_activity_status')
);