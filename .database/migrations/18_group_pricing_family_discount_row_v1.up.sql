-- EPIC-FAMILY-001 (TASK-FAMILY-001-B005): expose family_discount_cents in group_pricing_row_v1.

DO $migrate$
BEGIN
	IF NOT EXISTS (
		SELECT 1
		FROM pg_attribute a
		INNER JOIN pg_class c ON c.oid = a.attrelid AND c.relkind = 'c'
		INNER JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'root'
		  AND c.relname = 'group_pricing_row_v1'
		  AND a.attname = 'family_discount_cents'
		  AND a.attnum > 0
		  AND NOT a.attisdropped
	) THEN
		DROP TYPE IF EXISTS root.group_pricing_row_v1 CASCADE;

		CREATE TYPE root.group_pricing_row_v1 AS (
			group_id                BIGINT,
			monthly_default_cents   BIGINT,
			session_default_cents   BIGINT,
			sessions_per_month      INTEGER,
			effective_from          DATE,
			updated_at              TIMESTAMPTZ,
			family_discount_cents   BIGINT
		);
	END IF;
END $migrate$;