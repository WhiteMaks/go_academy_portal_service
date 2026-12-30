DROP FUNCTION IF EXISTS root.list_athlete_billing_timeline_v1(BIGINT, INTEGER);
DROP TYPE IF EXISTS root.athlete_billing_timeline_row_v1 CASCADE;

CREATE TYPE root.athlete_billing_timeline_row_v1 AS (
	occurred_at                    TIMESTAMPTZ,
	entry_type                     TEXT,
	payment_id                     BIGINT,
	payment_kind                   TEXT,
	amount_cents                   BIGINT,
	paid_at                        DATE,
	method                         TEXT,
	months_count                   INTEGER,
	sessions_count                 INTEGER,
	note                           TEXT,
	charge_id                      BIGINT,
	group_id                       BIGINT,
	group_name                     VARCHAR,
	session_date                   DATE,
	sessions_delta                 INTEGER,
	charge_athlete_id              BIGINT,
	charge_athlete_full_name       TEXT,
	attendance_mark_athlete_id     BIGINT,
	attendance_mark_athlete_full_name TEXT,
	is_debt_charge                 BOOLEAN,
	sessions_balance_after         INTEGER
);

CREATE OR REPLACE FUNCTION root.list_athlete_billing_timeline_v1(
	p_athlete_id BIGINT,
	p_limit      INTEGER
)
RETURNS SETOF root.athlete_billing_timeline_row_v1 AS $$
DECLARE
	v_limit INTEGER;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	v_limit := COALESCE(p_limit, 20);
	IF v_limit < 1 OR v_limit > 100 THEN
		RAISE EXCEPTION 'payment limit must be between 1 and 100' USING ERRCODE = '22023';
	END IF;

	RETURN QUERY
	WITH raw AS (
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
			COALESCE(pr.sessions_count, 0)::integer AS sessions_delta,
			NULL::bigint AS charge_athlete_id,
			NULL::text AS charge_athlete_full_name,
			NULL::bigint AS attendance_mark_athlete_id,
			NULL::text AS attendance_mark_athlete_full_name,
			false AS is_debt_charge,
			0::bigint AS sort_payment_id,
			0::bigint AS sort_charge_id
		FROM root.payment_records pr
		WHERE pr.athlete_id = p_athlete_id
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
			mark_subj.full_name,
			ac.coverage = 'session_debt'::root.attendance_charge_coverage,
			0::bigint,
			ac.id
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
		WHERE ac.coverage IN (
			'session_pool'::root.attendance_charge_coverage,
			'session_debt'::root.attendance_charge_coverage
		)
			AND ac.athlete_id = p_athlete_id
	),
	balanced AS (
		SELECT
			r.*,
			SUM(r.sessions_delta) OVER (
				ORDER BY r.occurred_at ASC, r.sort_payment_id ASC, r.sort_charge_id ASC
				ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
			)::integer AS sessions_balance_after
		FROM raw r
	)
	SELECT
		b.occurred_at,
		b.entry_type,
		b.payment_id,
		b.payment_kind,
		b.amount_cents,
		b.paid_at,
		b.method,
		b.months_count,
		b.sessions_count,
		b.note,
		b.charge_id,
		b.group_id,
		b.group_name,
		b.session_date,
		b.sessions_delta,
		b.charge_athlete_id,
		b.charge_athlete_full_name,
		b.attendance_mark_athlete_id,
		b.attendance_mark_athlete_full_name,
		b.is_debt_charge,
		b.sessions_balance_after
	FROM balanced b
	ORDER BY
		CASE
			WHEN b.entry_type = 'session_debit'::text THEN b.session_date
			ELSE b.paid_at
		END DESC NULLS LAST,
		b.occurred_at DESC,
		b.sort_payment_id DESC,
		b.sort_charge_id DESC
	LIMIT v_limit;
END;
$$ LANGUAGE plpgsql STABLE;