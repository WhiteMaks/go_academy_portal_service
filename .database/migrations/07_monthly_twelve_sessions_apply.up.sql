-- EPIC-M12S-001 (part 2): миграция данных, DROP wallet, типы API.

DO $$
DECLARE
	r               RECORD;
	v_group_id      BIGINT;
	v_spm           INTEGER;
	v_session_price BIGINT;
	v_visits        INTEGER;
BEGIN
	FOR r IN
		SELECT s.*
		FROM root.athlete_subscriptions s
		WHERE s.subscription_type = 'monthly'::root.athlete_subscription_type
			AND s.status = 'active'
			AND s.valid_until >= CURRENT_DATE
			AND (s.sessions_remaining IS NULL OR s.sessions_remaining = 0)
			AND (s.sessions_total IS NULL OR s.sessions_total = 0)
	FOR UPDATE
	LOOP
		v_group_id := root.resolve_athlete_pricing_group_id_v1(r.athlete_id);
		v_spm := 12;
		IF v_group_id IS NOT NULL THEN
			SELECT COALESCE(gp.sessions_per_month, 12) INTO v_spm
			FROM root.group_pricing gp
			WHERE gp.group_id = v_group_id;
		END IF;

		UPDATE root.athlete_subscriptions
		SET sessions_total = v_spm, sessions_remaining = v_spm, updated_at = now()
		WHERE id = r.id;
	END LOOP;

	IF EXISTS (
		SELECT 1 FROM information_schema.tables
		WHERE table_schema = 'root' AND table_name = 'athlete_wallets'
	) THEN
		FOR r IN SELECT w.athlete_id, w.balance_cents FROM root.athlete_wallets w
		LOOP
			v_session_price := root.compute_session_unit_cents_v1(r.athlete_id, NULL);
			v_visits := 0;
			IF v_session_price > 0 AND r.balance_cents > 0 THEN
				v_visits := (r.balance_cents / v_session_price)::INTEGER;
			END IF;

			IF v_visits > 0 THEN
				INSERT INTO root.athlete_subscriptions (
					athlete_id, subscription_type, status,
					valid_from, valid_until,
					sessions_total, sessions_remaining,
					payment_record_id
				)
				VALUES (
					r.athlete_id, 'sessions_purchase'::root.athlete_subscription_type, 'active',
					CURRENT_DATE, NULL,
					v_visits, v_visits,
					NULL
				);
			END IF;
		END LOOP;
	END IF;

	UPDATE root.athlete_subscriptions
	SET status = 'expired', updated_at = now()
	WHERE subscription_type = 'monthly'::root.athlete_subscription_type
		AND status = 'active'
		AND valid_until < CURRENT_DATE
		AND COALESCE(sessions_remaining, 0) = 0;

	UPDATE root.athletes a
	SET sessions_remaining = COALESCE(src.total, 0)
	FROM (
		SELECT s.athlete_id, SUM(s.sessions_remaining)::INTEGER AS total
		FROM root.athlete_subscriptions s
		WHERE s.status = 'active' AND s.sessions_remaining > 0
		GROUP BY s.athlete_id
	) src
	WHERE a.id = src.athlete_id;

	UPDATE root.athletes a
	SET sessions_remaining = 0
	WHERE NOT EXISTS (
		SELECT 1 FROM root.athlete_subscriptions s
		WHERE s.athlete_id = a.id AND s.status = 'active' AND s.sessions_remaining > 0
	);
END;
$$;

ALTER TABLE root.attendance_charges DROP COLUMN IF EXISTS ledger_entry_id;

UPDATE root.attendance_charges SET coverage = 'session_pool'::root.attendance_charge_coverage
WHERE coverage = 'balance'::root.attendance_charge_coverage;

UPDATE root.attendance_charges SET coverage = 'session_pool'::root.attendance_charge_coverage
WHERE coverage = 'monthly'::root.attendance_charge_coverage;

UPDATE root.payment_records SET kind = 'sessions_purchase'::root.payment_kind
WHERE kind = 'balance_top_up'::root.payment_kind;

DROP TABLE IF EXISTS root.wallet_ledger CASCADE;
DROP TABLE IF EXISTS root.athlete_wallets CASCADE;
DROP TYPE IF EXISTS root.wallet_ledger_entry_kind CASCADE;
DROP TYPE IF EXISTS root.wallet_ledger_row_v1 CASCADE;
DROP TYPE IF EXISTS root.athlete_wallet_row_v1 CASCADE;

UPDATE root.athlete_subscriptions
SET
	sessions_total = COALESCE(sessions_total, GREATEST(COALESCE(sessions_remaining, 0), 1)),
	sessions_remaining = COALESCE(sessions_remaining, 0)
WHERE sessions_total IS NULL OR sessions_remaining IS NULL;

ALTER TABLE root.athlete_subscriptions DROP CONSTRAINT IF EXISTS athlete_subscriptions_monthly_dates;
ALTER TABLE root.athlete_subscriptions DROP CONSTRAINT IF EXISTS athlete_subscriptions_package_sessions;

ALTER TABLE root.athlete_subscriptions
	ADD CONSTRAINT athlete_subscriptions_sessions CHECK (
		sessions_total IS NOT NULL
		AND sessions_remaining IS NOT NULL
		AND sessions_remaining >= 0
		AND sessions_remaining <= sessions_total
	);

DROP INDEX IF EXISTS root.athlete_subscriptions_athlete_status_idx;
CREATE INDEX athlete_subscriptions_fifo_idx
	ON root.athlete_subscriptions (athlete_id, status, created_at ASC)
	WHERE sessions_remaining > 0 AND status = 'active'::root.athlete_subscription_status;

DROP TYPE IF EXISTS root.group_pricing_row_v1 CASCADE;
CREATE TYPE root.group_pricing_row_v1 AS (
	group_id              BIGINT,
	monthly_default_cents BIGINT,
	session_default_cents BIGINT,
	sessions_per_month    INTEGER,
	effective_from        DATE,
	updated_at            TIMESTAMPTZ
);

DROP TYPE IF EXISTS root.payments_overview_row_v1 CASCADE;
CREATE TYPE root.payments_overview_row_v1 AS (
	segment                      TEXT,
	athlete_id                   BIGINT,
	last_name                    VARCHAR(100),
	first_name                   VARCHAR(100),
	patronymic                   VARCHAR(100),
	pricing_group_id             BIGINT,
	pricing_group_name           VARCHAR(120),
	billing_mode                 root.billing_mode,
	sessions_remaining           INTEGER,
	training_access_when_in_debt root.training_access_when_in_debt,
	active_batches_count         INTEGER,
	activity_status              root.athlete_activity_status,
	head_subscription_type       root.athlete_subscription_type,
	head_sessions_remaining      INTEGER,
	head_sessions_total          INTEGER
);

DROP TYPE IF EXISTS root.record_payment_result_v1 CASCADE;
CREATE TYPE root.record_payment_result_v1 AS (
	id                       BIGINT,
	athlete_id               BIGINT,
	kind                     root.payment_kind,
	amount_cents             BIGINT,
	paid_at                  DATE,
	method                   root.payment_method,
	months_count             INTEGER,
	sessions_count           INTEGER,
	note                     TEXT,
	created_at               TIMESTAMPTZ,
	sessions_remaining_after INTEGER,
	subscription_id          BIGINT
);

DROP TYPE IF EXISTS root.athlete_billing_row_v1 CASCADE;
CREATE TYPE root.athlete_billing_row_v1 AS (
	athlete_id         BIGINT,
	sessions_remaining INTEGER,
	subscriptions      root.athlete_subscription_row_v1[],
	payment_records    root.payment_record_row_v1[]
);