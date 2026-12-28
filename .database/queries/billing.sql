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
    COALESCE(a.sessions_remaining, 0)::integer AS sessions_remaining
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
WITH viewer_family AS (
    SELECT
        (vf).member_ids AS member_ids,
        (vf).member_count AS member_count
    FROM (
        SELECT root.resolve_family_member_ids_v1(sqlc.arg('p_athlete_id')) AS vf
    ) AS src
),
family_attendance_events AS (
    SELECT DISTINCT ac_ev.family_attendance_event_id AS event_id
    FROM root.attendance_charges ac_ev
    CROSS JOIN viewer_family vf
    WHERE ac_ev.family_attendance_event_id IS NOT NULL
        AND ac_ev.athlete_id = ANY(vf.member_ids)
        AND vf.member_count >= 2
)
SELECT
    t.occurred_at::timestamptz AS occurred_at,
    t.entry_type::text AS entry_type,
    COALESCE(t.payment_id, 0)::bigint AS payment_id,
    COALESCE(t.payment_kind, '')::text AS payment_kind,
    COALESCE(t.amount_cents, 0)::bigint AS amount_cents,
    COALESCE(t.paid_at, DATE '1970-01-01')::date AS paid_at,
    COALESCE(t.method, '')::text AS method,
    COALESCE(t.months_count, 0)::integer AS months_count,
    COALESCE(t.sessions_count, 0)::integer AS sessions_count,
    COALESCE(t.note, '')::text AS note,
    COALESCE(t.charge_id, 0)::bigint AS charge_id,
    COALESCE(t.group_id, 0)::bigint AS group_id,
    COALESCE(t.group_name, '')::varchar AS group_name,
    COALESCE(t.session_date, DATE '1970-01-01')::date AS session_date,
    COALESCE(t.sessions_delta, 0)::integer AS sessions_delta,
    COALESCE(t.charge_athlete_id, 0)::bigint AS charge_athlete_id,
    COALESCE(t.charge_athlete_full_name, '')::text AS charge_athlete_full_name
FROM (
    SELECT
        pr.created_at AS occurred_at,
        'payment'::text AS entry_type,
        pr.id AS payment_id,
        pr.kind::text AS payment_kind,
        pr.amount_cents AS amount_cents,
        pr.paid_at AS paid_at,
        pr.method::text AS method,
        pr.months_count AS months_count,
        pr.sessions_count AS sessions_count,
        pr.note AS note,
        NULL::bigint AS charge_id,
        NULL::bigint AS group_id,
        NULL::varchar AS group_name,
        NULL::date AS session_date,
        NULL::integer AS sessions_delta,
        NULL::bigint AS charge_athlete_id,
        NULL::text AS charge_athlete_full_name
    FROM root.payment_records pr
    WHERE pr.athlete_id = sqlc.arg('p_athlete_id')
    UNION ALL
    SELECT
        ac.created_at,
        'session_debit'::text,
        NULL::bigint,
        NULL::text,
        NULL::bigint,
        NULL::date,
        NULL::text,
        NULL::integer,
        NULL::integer,
        NULL::text,
        ac.id,
        ac.group_id,
        g.name,
        ac.session_date,
        -1::integer,
        deb.id,
        NULLIF(
            btrim(
                concat_ws(
                    ' ',
                    deb.last_name,
                    deb.first_name,
                    NULLIF(btrim(COALESCE(deb.patronymic, '')), '')
                )
            ),
            ''
        )
    FROM root.attendance_charges ac
    INNER JOIN root.groups g ON g.id = ac.group_id
    INNER JOIN root.athletes deb ON deb.id = ac.athlete_id
    WHERE ac.coverage = 'session_pool'::root.attendance_charge_coverage
        AND (
            (ac.family_attendance_event_id IS NULL AND ac.athlete_id = sqlc.arg('p_athlete_id'))
            OR (
                ac.family_attendance_event_id IS NOT NULL
                AND ac.family_attendance_event_id IN (SELECT fae.event_id FROM family_attendance_events fae)
            )
        )
) AS t
ORDER BY t.occurred_at DESC, t.payment_id DESC NULLS LAST, t.charge_id DESC NULLS LAST
LIMIT sqlc.arg('p_limit');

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