-- Удаление пакетных абонементов: оплата N разовых — только через balance_top_up + sessions_count.

DELETE FROM root.attendance_charges WHERE coverage = 'package';

DELETE FROM root.athlete_subscriptions WHERE subscription_type = 'session_package';

UPDATE root.athlete_billing_profiles
SET billing_mode = 'single_session'::root.billing_mode
WHERE billing_mode = 'session_package'::root.billing_mode;

ALTER TABLE root.group_pricing DROP COLUMN IF EXISTS package_session_default_cents;

DROP FUNCTION IF EXISTS root.set_group_pricing_v1(BIGINT, BIGINT, BIGINT, BIGINT, DATE);
DROP FUNCTION IF EXISTS root.get_group_pricing_v1(BIGINT);
DROP TYPE IF EXISTS root.group_pricing_row_v1 CASCADE;

CREATE TYPE root.group_pricing_row_v1 AS (
	group_id              BIGINT,
	monthly_default_cents BIGINT,
	session_default_cents BIGINT,
	effective_from        DATE,
	updated_at            TIMESTAMPTZ
);