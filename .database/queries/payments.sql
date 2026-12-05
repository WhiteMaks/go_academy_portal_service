-- name: GetPaymentsOverviewV1 :many
SELECT
    (row).segment::text AS segment,
    (row).athlete_id::bigint AS athlete_id,
    (row).last_name::varchar AS last_name,
    (row).first_name::varchar AS first_name,
    COALESCE((row).patronymic, '')::varchar AS patronymic,
    COALESCE((row).pricing_group_id, 0)::bigint AS pricing_group_id,
    COALESCE((row).pricing_group_name, '')::varchar AS pricing_group_name,
    (row).billing_mode::root.billing_mode AS billing_mode,
    (row).balance_cents::bigint AS balance_cents,
    COALESCE((row).monthly_valid_until, DATE '1970-01-01')::date AS monthly_valid_until,
    COALESCE((row).package_sessions_remaining, 0)::integer AS package_sessions_remaining,
    (row).training_access_when_in_debt::root.training_access_when_in_debt AS training_access_when_in_debt,
    COALESCE((row).days_until_monthly_end, 0)::integer AS days_until_monthly_end
FROM (
    SELECT
        unnest
    FROM root.get_payments_overview_v1(
        sqlc.narg('p_q'),
        sqlc.narg('p_billing_mode'),
        sqlc.arg('p_include_inactive')
    ) AS unnest
) AS source(row);

-- name: RecordPaymentV1 :one
SELECT
    (row).id::bigint AS id,
    (row).athlete_id::bigint AS athlete_id,
    (row).kind::root.payment_kind AS kind,
    (row).amount_cents::bigint AS amount_cents,
    (row).paid_at::date AS paid_at,
    (row).method::root.payment_method AS method,
    COALESCE((row).months_count, 0)::integer AS months_count,
    COALESCE((row).sessions_count, 0)::integer AS sessions_count,
    COALESCE((row).note, '')::text AS note,
    (row).created_at::timestamptz AS created_at,
    (row).balance_cents_after::bigint AS balance_cents_after,
    COALESCE((row).subscription_id, 0)::bigint AS subscription_id
FROM (
    SELECT
        root.record_payment_v1(
            sqlc.arg('p_athlete_id'),
            sqlc.arg('p_kind'),
            sqlc.arg('p_amount_cents'),
            sqlc.arg('p_paid_at'),
            sqlc.arg('p_method'),
            sqlc.narg('p_months_count'),
            sqlc.narg('p_sessions_count'),
            sqlc.narg('p_note')
        ) AS row
) AS source;

-- name: GetAthletePaymentAlertsV1 :many
SELECT
    (row).athlete_id::bigint AS athlete_id,
    (row).code::text AS code,
    (row).label::text AS label,
    (row).detail::text AS detail
FROM (
    SELECT unnest
    FROM root.get_athlete_payment_alerts_v1(
        sqlc.arg('p_athlete_ids')::bigint[]
    ) AS unnest
) AS source(row);