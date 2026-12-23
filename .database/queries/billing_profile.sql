-- name: GetAthleteBillingProfileV1 :one
SELECT
    (row).athlete_id::bigint AS athlete_id,
    (row).billing_mode::root.billing_mode AS billing_mode,
    COALESCE((row).pricing_group_id, 0)::bigint AS pricing_group_id,
    (row).tariff_override::root.tariff_override AS tariff_override,
    COALESCE((row).monthly_amount_cents, 0)::bigint AS monthly_amount_cents,
    COALESCE((row).session_amount_cents, 0)::bigint AS session_amount_cents,
    (row).is_exempt::boolean AS is_exempt,
    COALESCE((row).group_price_multiplier::text, '')::text AS group_price_multiplier,
    (row).training_access_when_in_debt::root.training_access_when_in_debt AS training_access_when_in_debt,
    (row).round_tariff_to_hundreds::boolean AS round_tariff_to_hundreds,
    (row).updated_at::timestamptz AS updated_at
FROM (
    SELECT
        root.get_athlete_billing_profile_v1(sqlc.arg('p_athlete_id')) AS row
) AS source;

-- name: UpsertAthleteBillingProfileV1 :one
SELECT
    (row).athlete_id::bigint AS athlete_id,
    (row).billing_mode::root.billing_mode AS billing_mode,
    COALESCE((row).pricing_group_id, 0)::bigint AS pricing_group_id,
    (row).tariff_override::root.tariff_override AS tariff_override,
    COALESCE((row).monthly_amount_cents, 0)::bigint AS monthly_amount_cents,
    COALESCE((row).session_amount_cents, 0)::bigint AS session_amount_cents,
    (row).is_exempt::boolean AS is_exempt,
    COALESCE((row).group_price_multiplier::text, '')::text AS group_price_multiplier,
    (row).training_access_when_in_debt::root.training_access_when_in_debt AS training_access_when_in_debt,
    (row).round_tariff_to_hundreds::boolean AS round_tariff_to_hundreds,
    (row).updated_at::timestamptz AS updated_at
FROM (
    SELECT
        root.upsert_athlete_billing_profile_v1(
            sqlc.arg('p_athlete_id'),
            sqlc.arg('p_billing_mode'),
            sqlc.narg('p_pricing_group_id'),
            sqlc.arg('p_tariff_override'),
            sqlc.narg('p_monthly_amount_cents'),
            sqlc.narg('p_session_amount_cents'),
            sqlc.arg('p_is_exempt'),
            sqlc.narg('p_group_price_multiplier'),
            sqlc.arg('p_training_access_when_in_debt'),
            sqlc.arg('p_round_tariff_to_hundreds')
        ) AS row
) AS source;