-- EPIC-M12S-001 (part 1): колонки и enum-значения (отдельная миграция — PG требует commit перед использованием новых enum).

ALTER TABLE root.group_pricing
	ADD COLUMN IF NOT EXISTS sessions_per_month INTEGER NOT NULL DEFAULT 12 CHECK (sessions_per_month > 0);

ALTER TABLE root.athletes
	ADD COLUMN IF NOT EXISTS sessions_remaining INTEGER NOT NULL DEFAULT 0 CHECK (sessions_remaining >= 0);

ALTER TABLE root.payment_records
	DROP CONSTRAINT IF EXISTS payment_records_amount_cents_check;

ALTER TABLE root.payment_records
	ADD CONSTRAINT payment_records_amount_cents_check CHECK (amount_cents >= 0);

ALTER TABLE root.payment_records DROP CONSTRAINT IF EXISTS payment_records_sessions_count_check;
ALTER TABLE root.payment_records
	ADD CONSTRAINT payment_records_sessions_count_check CHECK (sessions_count IS NULL OR sessions_count <> 0);

ALTER TYPE root.payment_kind ADD VALUE IF NOT EXISTS 'sessions_purchase';
ALTER TYPE root.payment_kind ADD VALUE IF NOT EXISTS 'adjustment';

ALTER TYPE root.athlete_subscription_type ADD VALUE IF NOT EXISTS 'sessions_purchase';

ALTER TYPE root.attendance_charge_coverage ADD VALUE IF NOT EXISTS 'session_pool';