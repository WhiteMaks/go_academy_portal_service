-- name: CreateBranchV1 :one
SELECT *
FROM root.create_branch_v1(
    sqlc.arg('p_name'),
    sqlc.arg('p_address'),
    sqlc.narg('p_note')
);

-- name: GetBranchesV1 :many
SELECT
    (row).id::bigint AS id,
    (row).name::varchar AS name,
    (row).address::varchar AS address,
    (row).note AS note,
    (row).activity_status::root.branch_activity_status AS activity_status,
    (row).archived_at AS archived_at,
    (row).created_at::timestamptz AS created_at,
    (row).updated_at::timestamptz AS updated_at,
    (row).halls_active::bigint AS halls_active,
    (row).halls_total::bigint AS halls_total
FROM (
    SELECT
        unnest
    FROM root.get_branches_v1(
        sqlc.narg('p_q'),
        sqlc.narg('p_limit'),
        sqlc.narg('p_offset')
    ) AS unnest
) AS source(row);

-- name: CountBranchesV1 :one
SELECT root.count_branches_v1(sqlc.narg('p_q'));

-- name: GetBranchV1 :one
SELECT *
FROM root.get_branch_v1(sqlc.arg('p_id'));

-- name: UpdateBranchV1 :one
SELECT *
FROM root.update_branch_v1(
    sqlc.arg('p_id'),
    sqlc.arg('p_name'),
    sqlc.arg('p_address'),
    sqlc.narg('p_note'),
    sqlc.arg('p_activity_status')
);