DROP FUNCTION IF EXISTS root.resolve_family_member_ids_v1(BIGINT);

-- EPIC-FAMILY-001 (B002): transitive linked-athlete component and max_g group pricing.
-- max_g tie-break: highest monthly_default_cents; equal monthly → smallest group_id (ORDER BY … DESC, gid ASC).
CREATE OR REPLACE FUNCTION root.resolve_family_member_ids_v1(p_athlete_id BIGINT)
RETURNS root.family_resolve_row_v1 AS $$
DECLARE
	v_members  BIGINT[];
	v_count    INTEGER;
	v_max_gid  BIGINT;
	v_monthly  BIGINT;
	v_discount BIGINT;
	v_sessions INTEGER;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	PERFORM 1 FROM root.athletes a WHERE a.id = p_athlete_id AND a.archived_at IS NULL;
	IF NOT FOUND THEN
		RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
	END IF;

	WITH RECURSIVE comp AS (
		SELECT p_athlete_id AS aid
		UNION
		SELECT CASE
			WHEN alp.athlete_id_low = comp.aid THEN alp.athlete_id_high
			ELSE alp.athlete_id_low
		END
		FROM comp
		INNER JOIN root.athlete_linked_peers alp
			ON alp.athlete_id_low = comp.aid OR alp.athlete_id_high = comp.aid
	)
	SELECT
		COALESCE(array_agg(DISTINCT aid ORDER BY aid), ARRAY[p_athlete_id]::BIGINT[]),
		COUNT(DISTINCT aid)::INTEGER
	INTO v_members, v_count
	FROM comp;

	SELECT
		r.gid,
		COALESCE(gp.monthly_default_cents, 0),
		COALESCE(gp.family_discount_cents, 0),
		COALESCE(gp.sessions_per_month, 12)
	INTO v_max_gid, v_monthly, v_discount, v_sessions
	FROM unnest(v_members) AS m(aid)
	CROSS JOIN LATERAL (
		SELECT root.resolve_athlete_pricing_group_id_v1(m.aid) AS gid
	) r
	LEFT JOIN root.group_pricing gp ON gp.group_id = r.gid
	WHERE r.gid IS NOT NULL
	ORDER BY COALESCE(gp.monthly_default_cents, 0) DESC, r.gid ASC
	LIMIT 1;

	IF v_max_gid IS NULL THEN
		v_monthly := 0;
		v_discount := 0;
		v_sessions := 12;
	END IF;

	RETURN (
		v_members,
		v_count,
		v_max_gid,
		v_monthly,
		v_discount,
		v_sessions
	)::root.family_resolve_row_v1;
END;
$$ LANGUAGE plpgsql STABLE;