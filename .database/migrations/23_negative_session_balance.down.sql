-- EPIC-NSB-001 down (enum value session_debt cannot be removed; fresh reset uses full schema squash).

CREATE TYPE root.training_access_when_in_debt AS ENUM ('allow', 'deny');

ALTER TABLE root.athlete_billing_profiles
	ADD COLUMN IF NOT EXISTS training_access_when_in_debt root.training_access_when_in_debt NOT NULL DEFAULT 'allow';

UPDATE root.athletes
SET sessions_remaining = GREATEST(sessions_remaining, 0)
WHERE sessions_remaining < 0;

ALTER TABLE root.athletes
	ADD CONSTRAINT athletes_sessions_remaining_check CHECK (sessions_remaining >= 0);

DROP TYPE IF EXISTS root.group_attendance_upsert_item_v1 CASCADE;

CREATE TYPE root.group_attendance_upsert_item_v1 AS (
	item_type        TEXT,
	athlete_id       BIGINT,
	status           root.attendance_status,
	updated_at       TIMESTAMPTZ,
	warning_code     TEXT,
	warning_message  TEXT
);

DROP TYPE IF EXISTS root.athlete_billing_profile_row_v1 CASCADE;

CREATE TYPE root.athlete_billing_profile_row_v1 AS (
	athlete_id                   BIGINT,
	billing_mode                 root.billing_mode,
	pricing_group_id             BIGINT,
	tariff_override              root.tariff_override,
	monthly_amount_cents         BIGINT,
	session_amount_cents         BIGINT,
	is_exempt                    BOOLEAN,
	group_price_multiplier       NUMERIC(8, 4),
	training_access_when_in_debt root.training_access_when_in_debt,
	updated_at                   TIMESTAMPTZ,
	round_tariff_to_hundreds     BOOLEAN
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