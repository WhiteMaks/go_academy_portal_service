-- name: GetAthleteWalletV1 :one
SELECT
    (row).athlete_id::bigint AS athlete_id,
    (row).balance_cents::bigint AS balance_cents
FROM (
    SELECT root.get_athlete_wallet_v1(
        sqlc.arg('p_athlete_id'),
        sqlc.arg('p_ledger_limit')
    ) AS row
) AS source;

-- name: GetWalletLedgerTailV1 :many
SELECT
    wl.id::bigint AS id,
    wl.entry_kind::text AS entry_kind,
    wl.amount_cents::bigint AS amount_cents,
    wl.balance_after_cents::bigint AS balance_after_cents,
    COALESCE(wl.payment_record_id, 0)::bigint AS payment_record_id,
    COALESCE(wl.note, '')::text AS note,
    wl.created_at::timestamptz AS created_at,
    COALESCE(pr.method::text, '')::text AS payment_method,
    COALESCE(pr.kind::text, '')::text AS payment_record_kind
FROM root.wallet_ledger wl
LEFT JOIN root.payment_records pr ON pr.id = wl.payment_record_id
WHERE wl.athlete_id = sqlc.arg('p_athlete_id')
ORDER BY wl.created_at DESC, wl.id DESC
LIMIT sqlc.arg('p_limit');

-- name: CountWalletLedgerEntriesV1 :one
SELECT COUNT(*)::bigint AS count
FROM root.wallet_ledger wl
WHERE wl.athlete_id = sqlc.arg('p_athlete_id');

-- name: ListActiveAthleteSubscriptionsV1 :many
SELECT
    (row).id::bigint AS id,
    (row).subscription_type::root.athlete_subscription_type AS subscription_type,
    (row).status::root.athlete_subscription_status AS status,
    (row).valid_from::date AS valid_from,
    (row).valid_until::date AS valid_until,
    COALESCE((row).sessions_total, 0)::integer AS sessions_total,
    COALESCE((row).sessions_remaining, 0)::integer AS sessions_remaining,
    COALESCE((row).payment_record_id, 0)::bigint AS payment_record_id,
    (row).created_at::timestamptz AS created_at,
    (row).updated_at::timestamptz AS updated_at
FROM (
    SELECT unnest
    FROM root.list_active_athlete_subscriptions_v1(sqlc.arg('p_athlete_id')) AS unnest
) AS source(row);