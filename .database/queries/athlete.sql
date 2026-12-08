-- name: CreateAthleteV1 :one
SELECT *
FROM root.create_athlete_v1(
    sqlc.arg('p_last_name'),
    sqlc.arg('p_first_name'),
    sqlc.narg('p_patronymic'),
    sqlc.arg('p_birth_date'),
    sqlc.narg('p_phone'),
    sqlc.narg('p_parent_last_name'),
    sqlc.narg('p_parent_first_name'),
    sqlc.narg('p_parent_patronymic'),
    sqlc.narg('p_parent_birth_date'),
    sqlc.narg('p_parent_phone'),
    sqlc.narg('p_parent2_last_name'),
    sqlc.narg('p_parent2_first_name'),
    sqlc.narg('p_parent2_patronymic'),
    sqlc.narg('p_parent2_birth_date'),
    sqlc.narg('p_parent2_phone'),
    sqlc.narg('p_note'),
    sqlc.narg('p_identity_document_kind'),
    sqlc.narg('p_identity_series'),
    sqlc.narg('p_identity_number'),
    sqlc.narg('p_identity_issued_on'),
    sqlc.narg('p_identity_issued_by'),
    sqlc.narg('p_identity_unit_code'),
    sqlc.narg('p_kyokushin_qualification_code')
);

-- name: GetAthletesV1 :many
SELECT *
FROM root.get_athletes_v1(
    sqlc.narg('p_q'),
    sqlc.narg('p_limit'),
    sqlc.narg('p_offset')
);

-- name: CountAthletesV1 :one
SELECT root.count_athletes_v1(sqlc.narg('p_q'));

-- name: GetAthleteV1 :one
SELECT *
FROM root.get_athlete_v1(sqlc.arg('p_id'));

-- name: UpdateAthleteV1 :one
SELECT *
FROM root.update_athlete_v1(
    sqlc.arg('p_id'),
    sqlc.arg('p_last_name'),
    sqlc.arg('p_first_name'),
    sqlc.narg('p_patronymic'),
    sqlc.arg('p_birth_date'),
    sqlc.narg('p_phone'),
    sqlc.narg('p_parent_last_name'),
    sqlc.narg('p_parent_first_name'),
    sqlc.narg('p_parent_patronymic'),
    sqlc.narg('p_parent_birth_date'),
    sqlc.narg('p_parent_phone'),
    sqlc.narg('p_parent2_last_name'),
    sqlc.narg('p_parent2_first_name'),
    sqlc.narg('p_parent2_patronymic'),
    sqlc.narg('p_parent2_birth_date'),
    sqlc.narg('p_parent2_phone'),
    sqlc.narg('p_note'),
    sqlc.arg('p_activity_status'),
    sqlc.narg('p_identity_document_kind'),
    sqlc.narg('p_identity_series'),
    sqlc.narg('p_identity_number'),
    sqlc.narg('p_identity_issued_on'),
    sqlc.narg('p_identity_issued_by'),
    sqlc.narg('p_identity_unit_code'),
    sqlc.narg('p_kyokushin_qualification_code')
);

-- name: ListAthleteMemberGroupsV1 :many
SELECT
    g.id::bigint AS id,
    g.name::varchar AS name
FROM root.group_members gm
INNER JOIN root.groups g ON g.id = gm.group_id
WHERE gm.athlete_id = sqlc.arg('p_athlete_id')
    AND g.archived_at IS NULL
    AND g.activity_status = 'active'
ORDER BY g.name ASC, g.id ASC;