-- name: GetGroupPricingV1 :one
SELECT
    (row).group_id::bigint AS group_id,
    (row).monthly_default_cents::bigint AS monthly_default_cents,
    (row).session_default_cents::bigint AS session_default_cents,
    COALESCE((row).sessions_per_month, 12)::integer AS sessions_per_month,
    (row).effective_from::date AS effective_from,
    (row).updated_at::timestamptz AS updated_at,
    (row).family_discount_cents::bigint AS family_discount_cents
FROM (
    SELECT
        root.get_group_pricing_v1(sqlc.arg('p_group_id')) AS row
) AS source;

-- name: SetGroupPricingV1 :one
SELECT
    (row).group_id::bigint AS group_id,
    (row).monthly_default_cents::bigint AS monthly_default_cents,
    (row).session_default_cents::bigint AS session_default_cents,
    COALESCE((row).sessions_per_month, 12)::integer AS sessions_per_month,
    (row).effective_from::date AS effective_from,
    (row).updated_at::timestamptz AS updated_at,
    (row).family_discount_cents::bigint AS family_discount_cents
FROM (
    SELECT
        root.set_group_pricing_v1(
            sqlc.arg('p_group_id'),
            sqlc.arg('p_monthly_default_cents'),
            sqlc.arg('p_session_default_cents'),
            sqlc.arg('p_sessions_per_month'),
            sqlc.arg('p_family_discount_cents'),
            sqlc.narg('p_effective_from')
        ) AS row
) AS source;