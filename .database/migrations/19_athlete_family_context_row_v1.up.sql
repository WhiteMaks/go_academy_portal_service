-- EPIC-FAMILY-001 (TASK-FAMILY-001-B006): read-model row for GET family-context.

DO $$
BEGIN
	CREATE TYPE root.athlete_family_context_row_v1 AS (
		member_ids              BIGINT[],
		member_count            INTEGER,
		family_tariff_active    BOOLEAN,
		monthly_preview_cents   BIGINT
	);
EXCEPTION
	WHEN duplicate_object THEN NULL;
END $$;