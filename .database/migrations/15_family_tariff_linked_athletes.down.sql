-- EPIC-FAMILY-001 (TASK-FAMILY-001-B001) down: drop links, pricing column, attendance correlation; remove enum value family.

DROP INDEX IF EXISTS root.attendance_charges_family_attendance_event_id_idx;

ALTER TABLE root.attendance_charges
	DROP COLUMN IF EXISTS family_attendance_event_id;

DROP TYPE IF EXISTS root.family_resolve_row_v1 CASCADE;

DROP TABLE IF EXISTS root.athlete_linked_peers;

ALTER TABLE root.group_pricing
	DROP COLUMN IF EXISTS family_discount_cents;

UPDATE root.athlete_billing_profiles
SET tariff_override = 'inherit_group'::root.tariff_override
WHERE tariff_override = 'family'::root.tariff_override;

CREATE TYPE root.tariff_override_prev AS ENUM ('inherit_group', 'exempt', 'custom', 'multiplier');

ALTER TABLE root.athlete_billing_profiles
	ALTER COLUMN tariff_override DROP DEFAULT;

ALTER TABLE root.athlete_billing_profiles
	ALTER COLUMN tariff_override TYPE root.tariff_override_prev
	USING tariff_override::text::root.tariff_override_prev;

ALTER TABLE root.athlete_billing_profiles
	ALTER COLUMN tariff_override SET DEFAULT 'inherit_group';

DROP TYPE root.tariff_override CASCADE;

ALTER TYPE root.tariff_override_prev RENAME TO tariff_override;