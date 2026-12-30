-- name: CancelLatestAthletePaymentV1 :one
SELECT
    (row).athlete_id::bigint AS athlete_id,
    COALESCE((row).sessions_remaining, 0)::integer AS sessions_remaining,
    (row).cancelled_payment_id::bigint AS cancelled_payment_id,
    (row).cancelled_kind::root.payment_kind AS cancelled_kind,
    COALESCE((row).sessions_delta, 0)::integer AS sessions_delta,
    (row).occurred_at::timestamptz AS occurred_at
FROM (
    SELECT root.cancel_latest_athlete_payment_v1(sqlc.arg('p_athlete_id')) AS row
) AS source;

-- name: GetAthleteBillingV1 :one
SELECT
    a.id::bigint AS athlete_id,
    root.sync_athlete_sessions_remaining_v1(a.id)::integer AS sessions_remaining
FROM root.athletes a
WHERE a.id = sqlc.arg('p_athlete_id')
    AND a.archived_at IS NULL;

-- name: ListAthletePaymentRecordsTailV1 :many
SELECT
    pr.id::bigint AS id,
    pr.athlete_id::bigint AS athlete_id,
    pr.kind::root.payment_kind AS kind,
    pr.amount_cents::bigint AS amount_cents,
    pr.paid_at::date AS paid_at,
    pr.method::root.payment_method AS method,
    COALESCE(pr.months_count, 0)::integer AS months_count,
    COALESCE(pr.sessions_count, 0)::integer AS sessions_count,
    COALESCE(pr.note, '')::text AS note,
    pr.created_at::timestamptz AS created_at
FROM root.payment_records pr
WHERE pr.athlete_id = sqlc.arg('p_athlete_id')
ORDER BY pr.created_at DESC, pr.id DESC
LIMIT sqlc.arg('p_limit');

-- name: ListAthleteBillingTimelineV1 :many
SELECT
    (row).occurred_at::timestamptz AS occurred_at,
    (row).entry_type::text AS entry_type,
    COALESCE((row).payment_id, 0)::bigint AS payment_id,
    COALESCE((row).payment_kind, '')::text AS payment_kind,
    COALESCE((row).amount_cents, 0)::bigint AS amount_cents,
    COALESCE((row).paid_at, DATE '1970-01-01')::date AS paid_at,
    COALESCE((row).method, '')::text AS method,
    COALESCE((row).months_count, 0)::integer AS months_count,
    COALESCE((row).sessions_count, 0)::integer AS sessions_count,
    COALESCE((row).note, '')::text AS note,
    COALESCE((row).charge_id, 0)::bigint AS charge_id,
    COALESCE((row).group_id, 0)::bigint AS group_id,
    COALESCE((row).group_name, '')::varchar AS group_name,
    COALESCE((row).session_date, DATE '1970-01-01')::date AS session_date,
    COALESCE((row).sessions_delta, 0)::integer AS sessions_delta,
    COALESCE((row).charge_athlete_id, 0)::bigint AS charge_athlete_id,
    COALESCE((row).charge_athlete_full_name, '')::text AS charge_athlete_full_name,
    COALESCE((row).attendance_mark_athlete_id, 0)::bigint AS attendance_mark_athlete_id,
    COALESCE((row).attendance_mark_athlete_full_name, '')::text AS attendance_mark_athlete_full_name,
    COALESCE((row).is_debt_charge, false)::boolean AS is_debt_charge,
    COALESCE((row).sessions_balance_after, 0)::integer AS sessions_balance_after
FROM (
    SELECT unnest
    FROM root.list_athlete_billing_timeline_v1(
        sqlc.arg('p_athlete_id'),
        sqlc.arg('p_limit')
    ) AS unnest
) AS source(row);

-- name: ListActiveAthleteSubscriptionsV1 :many
SELECT
    (row).id::bigint AS id,
    (row).subscription_type::root.athlete_subscription_type AS subscription_type,
    (row).status::root.athlete_subscription_status AS status,
    COALESCE((row).valid_from, DATE '1970-01-01')::date AS valid_from,
    COALESCE((row).valid_until, DATE '1970-01-01')::date AS valid_until,
    COALESCE((row).sessions_total, 0)::integer AS sessions_total,
    COALESCE((row).sessions_remaining, 0)::integer AS sessions_remaining,
    COALESCE((row).payment_record_id, 0)::bigint AS payment_record_id,
    (row).created_at::timestamptz AS created_at,
    (row).updated_at::timestamptz AS updated_at
FROM (
    SELECT unnest
    FROM root.list_active_athlete_subscriptions_v1(sqlc.arg('p_athlete_id')) AS unnest
) AS source(row);