-- TASK-FAMILY-001-B002: type for resolve_family_member_ids_v1 (DBs that applied 15 before this type existed).

DO $$
BEGIN
	CREATE TYPE root.family_resolve_row_v1 AS (
		member_ids                   BIGINT[],
		member_count                 INTEGER,
		pricing_group_id_for_family  BIGINT,
		monthly_default_cents        BIGINT,
		family_discount_cents        BIGINT,
		sessions_per_month           INTEGER
	);
EXCEPTION
	WHEN duplicate_object THEN NULL;
END
$$;