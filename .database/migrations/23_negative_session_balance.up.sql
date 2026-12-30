-- EPIC-NSB-001: session_debt coverage, negative athletes.sessions_remaining aggregate, drop training_access_when_in_debt.

ALTER TYPE root.attendance_charge_coverage ADD VALUE IF NOT EXISTS 'session_debt';

COMMENT ON COLUMN root.athletes.sessions_remaining IS
	'Session balance aggregate (model 2): may be negative (debt); packs stay >= 0; debt charges use coverage session_debt.';

ALTER TABLE root.athletes
	DROP CONSTRAINT IF EXISTS athletes_sessions_remaining_check;

ALTER TABLE root.athlete_billing_profiles
	DROP COLUMN IF EXISTS training_access_when_in_debt;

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
	active_batches_count         INTEGER,
	activity_status              root.athlete_activity_status,
	head_subscription_type       root.athlete_subscription_type,
	head_sessions_remaining      INTEGER,
	head_sessions_total          INTEGER
);

DROP TYPE IF EXISTS root.athlete_billing_profile_row_v1 CASCADE;

CREATE TYPE root.athlete_billing_profile_row_v1 AS (
	athlete_id               BIGINT,
	billing_mode             root.billing_mode,
	pricing_group_id         BIGINT,
	tariff_override          root.tariff_override,
	monthly_amount_cents     BIGINT,
	session_amount_cents     BIGINT,
	is_exempt                BOOLEAN,
	group_price_multiplier   NUMERIC(8, 4),
	updated_at               TIMESTAMPTZ,
	round_tariff_to_hundreds BOOLEAN
);

DROP TYPE IF EXISTS root.group_attendance_upsert_item_v1 CASCADE;

CREATE TYPE root.group_attendance_upsert_item_v1 AS (
	item_type           TEXT,
	athlete_id          BIGINT,
	status              root.attendance_status,
	updated_at          TIMESTAMPTZ,
	warning_code        TEXT,
	warning_message     TEXT,
	projected_remaining INTEGER
);

DROP TYPE IF EXISTS root.training_access_when_in_debt;