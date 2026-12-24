DROP FUNCTION IF EXISTS root.get_group_pricing_v1(BIGINT);
DROP FUNCTION IF EXISTS root.set_group_pricing_v1(BIGINT, BIGINT, BIGINT, DATE);
DROP FUNCTION IF EXISTS root.set_group_pricing_v1(BIGINT, BIGINT, BIGINT, INTEGER, DATE);
DROP FUNCTION IF EXISTS root.set_group_pricing_v1(BIGINT, BIGINT, BIGINT, INTEGER, BIGINT, DATE);

CREATE OR REPLACE FUNCTION root.get_group_pricing_v1(p_group_id BIGINT)
RETURNS root.group_pricing_row_v1 AS $$
DECLARE
	v_group root.groups%ROWTYPE;
	v_row   root.group_pricing%ROWTYPE;
BEGIN
	IF p_group_id IS NULL OR p_group_id <= 0 THEN
		RAISE EXCEPTION 'invalid group_id' USING ERRCODE = '22023';
	END IF;

	SELECT * INTO v_group FROM root.groups g WHERE g.id = p_group_id;
	IF NOT FOUND OR v_group.archived_at IS NOT NULL THEN
		RAISE EXCEPTION 'group not found' USING ERRCODE = 'P0002';
	END IF;

	SELECT * INTO v_row FROM root.group_pricing gp WHERE gp.group_id = p_group_id;
	IF NOT FOUND THEN
		RETURN (
			p_group_id,
			0::BIGINT,
			0::BIGINT,
			12::INTEGER,
			CURRENT_DATE,
			now(),
			100000::BIGINT
		)::root.group_pricing_row_v1;
	END IF;

	RETURN (
		v_row.group_id,
		v_row.monthly_default_cents,
		v_row.session_default_cents,
		COALESCE(v_row.sessions_per_month, 12),
		v_row.effective_from,
		v_row.updated_at,
		v_row.family_discount_cents
	)::root.group_pricing_row_v1;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.set_group_pricing_v1(
	p_group_id              BIGINT,
	p_monthly_default_cents BIGINT,
	p_session_default_cents BIGINT,
	p_sessions_per_month    INTEGER,
	p_family_discount_cents BIGINT,
	p_effective_from        DATE
)
RETURNS root.group_pricing_row_v1 AS $$
DECLARE
	v_group root.groups%ROWTYPE;
	v_row   root.group_pricing%ROWTYPE;
	v_eff   DATE;
BEGIN
	IF p_group_id IS NULL OR p_group_id <= 0 THEN
		RAISE EXCEPTION 'invalid group_id' USING ERRCODE = '22023';
	END IF;
	IF p_monthly_default_cents IS NULL OR p_monthly_default_cents < 0
		OR p_session_default_cents IS NULL OR p_session_default_cents < 0 THEN
		RAISE EXCEPTION 'cents must be non-negative' USING ERRCODE = '22023';
	END IF;
	IF p_sessions_per_month IS NULL OR p_sessions_per_month <= 0 THEN
		RAISE EXCEPTION 'sessions_per_month must be positive' USING ERRCODE = '22023';
	END IF;
	IF p_family_discount_cents IS NULL OR p_family_discount_cents < 0 THEN
		RAISE EXCEPTION 'family_discount_cents must be non-negative' USING ERRCODE = '22023';
	END IF;

	SELECT * INTO v_group FROM root.groups g WHERE g.id = p_group_id;
	IF NOT FOUND OR v_group.archived_at IS NOT NULL THEN
		RAISE EXCEPTION 'group not found' USING ERRCODE = 'P0002';
	END IF;

	v_eff := COALESCE(p_effective_from, CURRENT_DATE);

	INSERT INTO root.group_pricing AS gp (
		group_id,
		monthly_default_cents,
		session_default_cents,
		sessions_per_month,
		family_discount_cents,
		effective_from,
		updated_at
	)
	VALUES (
		p_group_id,
		p_monthly_default_cents,
		p_session_default_cents,
		p_sessions_per_month,
		p_family_discount_cents,
		v_eff,
		now()
	)
	ON CONFLICT (group_id) DO UPDATE
	SET
		monthly_default_cents = EXCLUDED.monthly_default_cents,
		session_default_cents = EXCLUDED.session_default_cents,
		sessions_per_month = EXCLUDED.sessions_per_month,
		family_discount_cents = EXCLUDED.family_discount_cents,
		effective_from = EXCLUDED.effective_from,
		updated_at = now()
	RETURNING * INTO v_row;

	RETURN (
		v_row.group_id,
		v_row.monthly_default_cents,
		v_row.session_default_cents,
		v_row.sessions_per_month,
		v_row.effective_from,
		v_row.updated_at,
		v_row.family_discount_cents
	)::root.group_pricing_row_v1;
END;
$$ LANGUAGE plpgsql;