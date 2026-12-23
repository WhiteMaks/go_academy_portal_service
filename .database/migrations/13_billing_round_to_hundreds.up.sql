-- EPIC-BRH-001: округление тарифа со скидкой/надбавкой до сотен рублей.

ALTER TABLE root.athlete_billing_profiles
	ADD COLUMN IF NOT EXISTS round_tariff_to_hundreds BOOLEAN NOT NULL DEFAULT false;

DO $migrate$
BEGIN
	IF NOT EXISTS (
		SELECT 1
		FROM pg_attribute a
		INNER JOIN pg_type t ON t.oid = a.attrelid
		INNER JOIN pg_namespace n ON n.oid = t.typnamespace
		WHERE n.nspname = 'root'
		  AND t.typname = 'athlete_billing_profile_row_v1'
		  AND a.attname = 'round_tariff_to_hundreds'
		  AND a.attnum > 0
		  AND NOT a.attisdropped
	) THEN
		ALTER TYPE root.athlete_billing_profile_row_v1
			ADD ATTRIBUTE round_tariff_to_hundreds BOOLEAN;
	END IF;
END;
$migrate$;