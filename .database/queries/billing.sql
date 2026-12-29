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
    COALESCE(t.charge_athlete_full_name, '')::text AS charge_athlete_full_name,
    COALESCE(t.attendance_mark_athlete_id, 0)::bigint AS attendance_mark_athlete_id,
    COALESCE(t.attendance_mark_athlete_full_name, '')::text AS attendance_mark_athlete_full_name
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
        NULL::text AS charge_athlete_full_name,
        NULL::bigint AS attendance_mark_athlete_id,
        NULL::text AS attendance_mark_athlete_full_name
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
        ),
        mark_subj.athlete_id,
        mark_subj.full_name
    FROM root.attendance_charges ac
    INNER JOIN root.groups g ON g.id = ac.group_id
    INNER JOIN root.athletes deb ON deb.id = ac.athlete_id
    LEFT JOIN LATERAL (
        SELECT
            subj.id AS athlete_id,
            NULLIF(
                btrim(
                    concat_ws(
                        ' ',
                        subj.last_name,
                        subj.first_name,
                        NULLIF(btrim(COALESCE(subj.patronymic, '')), '')
                    )
                ),
                ''
            ) AS full_name
        FROM root.training_sessions ts
        INNER JOIN root.group_attendance_marks m ON m.session_id = ts.id
        INNER JOIN root.athletes subj ON subj.id = m.athlete_id
        WHERE ts.group_id = ac.group_id
            AND ts.occurrence_date = ac.session_date
            AND (ac.session_id IS NULL OR ts.id = ac.session_id)
            AND m.athlete_id = COALESCE(ac.attendance_mark_athlete_id, ac.athlete_id)
            AND m.status IN (
                'present'::root.attendance_status,
                'absent'::root.attendance_status
            )
        ORDER BY m.updated_at DESC
        LIMIT 1
    ) mark_subj ON ac.family_attendance_event_id IS NOT NULL
    WHERE ac.coverage = 'session_pool'::root.attendance_charge_coverage
        AND ac.athlete_id = sqlc.arg('p_athlete_id')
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