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
SELECT
    (row).id::bigint AS id,
    (row).last_name::varchar AS last_name,
    (row).first_name::varchar AS first_name,
    COALESCE((row).patronymic, '')::varchar AS patronymic,
    (row).birth_date::date AS birth_date,
    COALESCE((row).phone, '')::varchar AS phone,
    COALESCE((row).parent_last_name, '')::varchar AS parent_last_name,
    COALESCE((row).parent_first_name, '')::varchar AS parent_first_name,
    COALESCE((row).parent_patronymic, '')::varchar AS parent_patronymic,
    COALESCE((row).parent_birth_date, DATE '0001-01-01')::date AS parent_birth_date,
    COALESCE((row).parent_phone, '')::varchar AS parent_phone,
    COALESCE((row).note, '')::text AS note,
    (row).activity_status::root.athlete_activity_status AS activity_status,
    COALESCE((row).archived_at, TIMESTAMPTZ '0001-01-01')::timestamptz AS archived_at,
    (row).created_at::timestamptz AS created_at,
    (row).updated_at::timestamptz AS updated_at,
    COALESCE((row).identity_document_kind, '')::text AS identity_document_kind,
    COALESCE((row).identity_series, '')::varchar AS identity_series,
    COALESCE((row).identity_number, '')::varchar AS identity_number,
    COALESCE((row).identity_issued_on, DATE '0001-01-01')::date AS identity_issued_on,
    COALESCE((row).identity_issued_by, '')::varchar AS identity_issued_by,
    COALESCE((row).identity_unit_code, '')::varchar AS identity_unit_code,
    COALESCE((row).parent2_last_name, '')::varchar AS parent2_last_name,
    COALESCE((row).parent2_first_name, '')::varchar AS parent2_first_name,
    COALESCE((row).parent2_patronymic, '')::varchar AS parent2_patronymic,
    COALESCE((row).parent2_birth_date, DATE '0001-01-01')::date AS parent2_birth_date,
    COALESCE((row).parent2_phone, '')::varchar AS parent2_phone,
    COALESCE((row).kyokushin_qualification_code, '')::text AS kyokushin_qualification_code,
    (row).sessions_remaining::integer AS sessions_remaining,
    (row).billing_mode::root.billing_mode AS billing_mode,
    (row).billing_mode_normalized::root.billing_mode AS billing_mode_normalized,
    (row).tariff_override::root.tariff_override AS tariff_override,
    (row).pricing_group_id::bigint AS pricing_group_id,
    COALESCE((row).pricing_group_name, '')::varchar AS pricing_group_name,
    (row).unit_amount_cents::bigint AS unit_amount_cents,
    (row).amount_label::text AS amount_label
FROM (
    SELECT unnest
    FROM root.get_athletes_v1(
        sqlc.narg('p_q'),
        sqlc.narg('p_limit'),
        sqlc.narg('p_offset'),
        sqlc.narg('p_tariff_override')
    ) AS unnest
) AS source(row);

-- name: CountAthletesV1 :one
SELECT root.count_athletes_v1(
    sqlc.narg('p_q'),
    sqlc.narg('p_tariff_override')
);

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

-- name: GetAthleteLinkedPeerCandidatesV1 :many
SELECT *
FROM root.get_athlete_linked_peer_candidates_v1(
    sqlc.arg('p_athlete_id'),
    sqlc.narg('p_q'),
    sqlc.narg('p_limit'),
    sqlc.narg('p_offset')
);

-- name: CountAthleteLinkedPeerCandidatesV1 :one
SELECT root.count_athlete_linked_peer_candidates_v1(
    sqlc.arg('p_athlete_id'),
    sqlc.narg('p_q')
);