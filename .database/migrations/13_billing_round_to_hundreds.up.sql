-- EPIC-BRH-001: округление тарифа со скидкой/надбавкой до сотен рублей.

ALTER TABLE root.athlete_billing_profiles
	ADD COLUMN IF NOT EXISTS round_tariff_to_hundreds BOOLEAN NOT NULL DEFAULT false;

-- Composite: pg_attribute.attrelid → pg_class (relkind 'c'), не pg_type.oid.
DO $migrate$
BEGIN
	IF NOT EXISTS (
		SELECT 1
		FROM pg_attribute a
		INNER JOIN pg_class c ON c.oid = a.attrelid AND c.relkind = 'c'
		INNER JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'root'
		  AND c.relname = 'athlete_billing_profile_row_v1'
		  AND a.attname = 'round_tariff_to_hundreds'
		  AND a.attnum > 0
		  AND NOT a.attisdropped
	) THEN
		BEGIN
			ALTER TYPE root.athlete_billing_profile_row_v1
				ADD ATTRIBUTE round_tariff_to_hundreds BOOLEAN;
		EXCEPTION
			WHEN duplicate_column THEN
				NULL;
		END;
	END IF;
END;
$migrate$;