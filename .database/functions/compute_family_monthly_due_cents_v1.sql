DROP FUNCTION IF EXISTS root.compute_family_monthly_due_cents_v1(BIGINT, INTEGER);

-- EPIC-FAMILY-001: family monthly due — 1st member full max_g monthly, each next −1×family_discount (floor 0 per slot); × months_count; no BRH.
CREATE OR REPLACE FUNCTION root.compute_family_monthly_due_cents_v1(
	p_athlete_id BIGINT,
	p_months     INTEGER
)
RETURNS BIGINT AS $$
DECLARE
	v_profile root.athlete_billing_profiles%ROWTYPE;
	v_res     root.family_resolve_row_v1;
	v_n       INTEGER;
	v_monthly BIGINT;
	v_discount BIGINT;
	v_per_month BIGINT;
	v_i       INTEGER;
	v_slot    BIGINT;
BEGIN
	IF p_months IS NULL OR p_months <= 0 THEN
		RAISE EXCEPTION 'months_count must be positive' USING ERRCODE = '22023';
	END IF;

	SELECT * INTO v_profile
	FROM root.athlete_billing_profiles abp
	WHERE abp.athlete_id = p_athlete_id;

	IF NOT FOUND OR v_profile.tariff_override IS DISTINCT FROM 'family'::root.tariff_override THEN
		RAISE EXCEPTION 'family tariff is required for family monthly due' USING ERRCODE = '22023';
	END IF;

	IF v_profile.billing_mode IS DISTINCT FROM 'monthly'::root.billing_mode THEN
		RAISE EXCEPTION 'family tariff requires billing_mode monthly' USING ERRCODE = '22023';
	END IF;

	IF v_profile.is_exempt OR v_profile.tariff_override = 'exempt' THEN
		RETURN 0;
	END IF;

	v_res := root.resolve_family_member_ids_v1(p_athlete_id);
	v_n := v_res.member_count;

	-- N<2: family monthly blocked (same rule in record_payment_v1 / billing-profile family set).
	IF v_n < 2 THEN
		RAISE EXCEPTION 'family monthly payment requires at least two linked athletes' USING ERRCODE = '22023';
	END IF;

	v_monthly := COALESCE(v_res.monthly_default_cents, 0);
	v_discount := COALESCE(v_res.family_discount_cents, 0);

	v_per_month := 0;
	FOR v_i IN 0..(v_n - 1) LOOP
		v_slot := v_monthly - (v_i::BIGINT * v_discount);
		IF v_slot < 0 THEN
			v_slot := 0;
		END IF;
		v_per_month := v_per_month + v_slot;
	END LOOP;

	RETURN (v_per_month * p_months)::BIGINT;
END;
$$ LANGUAGE plpgsql STABLE;