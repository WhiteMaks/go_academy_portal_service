-- Rolling calendar month: same-day rule (31 Jan + 1 month -> last day of February).
CREATE OR REPLACE FUNCTION root.add_calendar_months_v1(p_start DATE, p_months INTEGER)
RETURNS DATE AS $$
DECLARE
	v_year  INTEGER;
	v_month INTEGER;
	v_day   INTEGER;
	v_last  INTEGER;
BEGIN
	IF p_start IS NULL THEN
		RAISE EXCEPTION 'start date is required' USING ERRCODE = '22023';
	END IF;
	IF p_months IS NULL OR p_months <= 0 THEN
		RAISE EXCEPTION 'months must be positive' USING ERRCODE = '22023';
	END IF;

	v_year := EXTRACT(YEAR FROM p_start)::INTEGER;
	v_month := EXTRACT(MONTH FROM p_start)::INTEGER;
	v_day := EXTRACT(DAY FROM p_start)::INTEGER;

	v_month := v_month + p_months;
	v_year := v_year + (v_month - 1) / 12;
	v_month := ((v_month - 1) % 12) + 1;

	v_last := EXTRACT(DAY FROM (DATE_TRUNC('month', make_date(v_year, v_month, 1)) + INTERVAL '1 month - 1 day'))::INTEGER;
	IF v_day > v_last THEN
		v_day := v_last;
	END IF;

	RETURN make_date(v_year, v_month, v_day);
END;
$$ LANGUAGE plpgsql IMMUTABLE;

CREATE OR REPLACE FUNCTION root.resolve_athlete_pricing_group_id_v1(p_athlete_id BIGINT)
RETURNS BIGINT AS $$
DECLARE
	v_profile root.athlete_billing_profiles%ROWTYPE;
	v_gid     BIGINT;
BEGIN
	SELECT * INTO v_profile
	FROM root.athlete_billing_profiles abp
	WHERE abp.athlete_id = p_athlete_id;

	IF FOUND AND v_profile.pricing_group_id IS NOT NULL THEN
		PERFORM 1
		FROM root.groups g
		WHERE g.id = v_profile.pricing_group_id AND g.archived_at IS NULL;
		IF FOUND THEN
			RETURN v_profile.pricing_group_id;
		END IF;
	END IF;

	SELECT gm.group_id
	INTO v_gid
	FROM root.group_members gm
	INNER JOIN root.groups g ON g.id = gm.group_id AND g.archived_at IS NULL AND g.activity_status = 'active'
	WHERE gm.athlete_id = p_athlete_id
	ORDER BY gm.created_at ASC, gm.group_id ASC
	LIMIT 1;

	RETURN v_gid;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.round_scaled_tariff_unit_cents_v1(
	p_unit_cents         BIGINT,
	p_round_to_hundreds  BOOLEAN
)
RETURNS BIGINT AS $$
DECLARE
	v_unit BIGINT;
	v_step BIGINT := 10000;
	v_rem  BIGINT;
BEGIN
	IF NOT COALESCE(p_round_to_hundreds, false) THEN
		RETURN COALESCE(p_unit_cents, 0);
	END IF;
	IF p_unit_cents IS NULL OR p_unit_cents <= 0 THEN
		RETURN 0;
	END IF;

	v_unit := p_unit_cents;
	v_rem := v_unit % v_step;
	IF v_rem <= 5000 THEN
		v_unit := v_unit - v_rem;
	ELSE
		v_unit := v_unit + (v_step - v_rem);
	END IF;

	IF v_unit < v_step THEN
		RETURN v_step;
	END IF;

	RETURN v_unit;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

CREATE OR REPLACE FUNCTION root.compute_monthly_due_cents_v1(
	p_athlete_id BIGINT,
	p_months     INTEGER
)
RETURNS BIGINT AS $$
DECLARE
	v_profile     root.athlete_billing_profiles%ROWTYPE;
	v_has_profile BOOLEAN;
	v_group_id    BIGINT;
	v_pricing     root.group_pricing%ROWTYPE;
	v_base        BIGINT;
	v_mult        NUMERIC(8, 4);
	v_unit        BIGINT;
BEGIN
	IF p_months IS NULL OR p_months <= 0 THEN
		RAISE EXCEPTION 'months_count must be positive' USING ERRCODE = '22023';
	END IF;

	SELECT * INTO v_profile
	FROM root.athlete_billing_profiles abp
	WHERE abp.athlete_id = p_athlete_id;
	v_has_profile := FOUND;

	IF v_has_profile THEN
		IF v_profile.is_exempt OR v_profile.tariff_override = 'exempt' THEN
			RETURN 0;
		END IF;
		-- Family due uses resolve_family_member_ids_v1 (max_g), not payer pricing_group_id / group membership.
		IF v_profile.tariff_override = 'family' THEN
			RETURN root.compute_family_monthly_due_cents_v1(p_athlete_id, p_months);
		END IF;
		IF v_profile.tariff_override = 'custom' AND v_profile.monthly_amount_cents IS NOT NULL THEN
			RETURN v_profile.monthly_amount_cents * p_months;
		END IF;
	END IF;

	v_group_id := root.resolve_athlete_pricing_group_id_v1(p_athlete_id);
	IF v_group_id IS NULL THEN
		RETURN 0;
	END IF;

	SELECT * INTO v_pricing FROM root.group_pricing gp WHERE gp.group_id = v_group_id;
	IF NOT FOUND THEN
		v_pricing.monthly_default_cents := 0;
	END IF;

	IF v_has_profile THEN
		v_mult := COALESCE(v_profile.group_price_multiplier, 1);
		IF v_profile.tariff_override = 'multiplier' AND v_profile.group_price_multiplier IS NOT NULL THEN
			v_mult := v_profile.group_price_multiplier;
		END IF;
	ELSE
		v_mult := 1;
	END IF;

	v_base := COALESCE(v_pricing.monthly_default_cents, 0);
	v_unit := (ROUND(v_base * v_mult))::BIGINT;
	IF v_has_profile
		AND v_profile.tariff_override = 'multiplier'
		AND v_profile.group_price_multiplier IS NOT NULL
		AND v_profile.round_tariff_to_hundreds
	THEN
		v_unit := root.round_scaled_tariff_unit_cents_v1(v_unit, true);
	END IF;
	RETURN (v_unit * p_months)::BIGINT;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.compute_session_unit_cents_v1(
	p_athlete_id BIGINT,
	p_group_id   BIGINT
)
RETURNS BIGINT AS $$
DECLARE
	v_profile     root.athlete_billing_profiles%ROWTYPE;
	v_has_profile BOOLEAN;
	v_group_id    BIGINT;
	v_pricing     root.group_pricing%ROWTYPE;
	v_base        BIGINT;
	v_mult        NUMERIC(8, 4);
	v_unit        BIGINT;
BEGIN
	SELECT * INTO v_profile
	FROM root.athlete_billing_profiles abp
	WHERE abp.athlete_id = p_athlete_id;
	v_has_profile := FOUND;

	IF v_has_profile AND (v_profile.is_exempt OR v_profile.tariff_override = 'exempt') THEN
		RETURN 0;
	END IF;

	v_group_id := COALESCE(NULLIF(p_group_id, 0), root.resolve_athlete_pricing_group_id_v1(p_athlete_id));
	IF v_group_id IS NULL THEN
		RETURN 0;
	END IF;

	SELECT * INTO v_pricing FROM root.group_pricing gp WHERE gp.group_id = v_group_id;
	IF NOT FOUND THEN
		RETURN 0;
	END IF;

	IF FOUND THEN
		IF v_profile.tariff_override = 'custom' AND v_profile.session_amount_cents IS NOT NULL THEN
			RETURN v_profile.session_amount_cents;
		END IF;
		v_mult := COALESCE(v_profile.group_price_multiplier, 1);
		IF v_profile.tariff_override = 'multiplier' AND v_profile.group_price_multiplier IS NOT NULL THEN
			v_mult := v_profile.group_price_multiplier;
		END IF;
	ELSE
		v_mult := 1;
	END IF;

	v_base := COALESCE(v_pricing.session_default_cents, 0);
	v_unit := (ROUND(v_base * v_mult))::BIGINT;
	IF v_has_profile
		AND v_profile.tariff_override = 'multiplier'
		AND v_profile.group_price_multiplier IS NOT NULL
		AND v_profile.round_tariff_to_hundreds
	THEN
		v_unit := root.round_scaled_tariff_unit_cents_v1(v_unit, true);
	END IF;
	RETURN v_unit;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.compute_sessions_due_cents_v1(
	p_athlete_id     BIGINT,
	p_sessions_count INTEGER
)
RETURNS BIGINT AS $$
DECLARE
	v_unit BIGINT;
BEGIN
	IF p_sessions_count IS NULL OR p_sessions_count <= 0 THEN
		RAISE EXCEPTION 'sessions_count must be positive' USING ERRCODE = '22023';
	END IF;

	v_unit := root.compute_session_unit_cents_v1(p_athlete_id, NULL);
	IF v_unit <= 0 THEN
		RETURN 0;
	END IF;

	RETURN v_unit * p_sessions_count;
END;
$$ LANGUAGE plpgsql STABLE;