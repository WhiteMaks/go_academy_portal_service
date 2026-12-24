DROP FUNCTION IF EXISTS root.get_athlete_family_context_v1(BIGINT);

-- EPIC-FAMILY-001 (B006): linked component + family tariff state + 1-month preview (no client fan-out).
CREATE OR REPLACE FUNCTION root.get_athlete_family_context_v1(p_athlete_id BIGINT)
RETURNS root.athlete_family_context_row_v1 AS $$
DECLARE
	v_athlete root.athletes%ROWTYPE;
	v_res     root.family_resolve_row_v1;
	v_active  BOOLEAN;
	v_preview BIGINT;
	v_compute BIGINT;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	SELECT * INTO v_athlete FROM root.athletes a WHERE a.id = p_athlete_id;
	IF NOT FOUND OR v_athlete.archived_at IS NOT NULL THEN
		RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
	END IF;

	v_res := root.resolve_family_member_ids_v1(p_athlete_id);

	v_active := v_res.member_count >= 2 AND EXISTS (
		SELECT 1
		FROM root.athlete_billing_profiles abp
		WHERE abp.athlete_id = ANY(v_res.member_ids)
			AND abp.tariff_override = 'family'::root.tariff_override
	);

	v_preview := NULL;
	IF v_active THEN
		SELECT abp.athlete_id
		INTO v_compute
		FROM root.athlete_billing_profiles abp
		WHERE abp.athlete_id = ANY(v_res.member_ids)
			AND abp.tariff_override = 'family'::root.tariff_override
		ORDER BY (abp.athlete_id = p_athlete_id) DESC, abp.athlete_id
		LIMIT 1;

		v_preview := root.compute_family_monthly_due_cents_v1(v_compute, 1);
	END IF;

	RETURN (
		v_res.member_ids,
		v_res.member_count,
		v_active,
		v_preview
	)::root.athlete_family_context_row_v1;
END;
$$ LANGUAGE plpgsql STABLE;