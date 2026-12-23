DROP FUNCTION IF EXISTS root.get_athlete_billing_profile_v1(BIGINT);
DROP FUNCTION IF EXISTS root.upsert_athlete_billing_profile_v1(
	BIGINT, root.billing_mode, BIGINT, root.tariff_override, BIGINT, BIGINT, BOOLEAN, NUMERIC, root.training_access_when_in_debt
);
DROP FUNCTION IF EXISTS root.upsert_athlete_billing_profile_v1(
	BIGINT, root.billing_mode, BIGINT, root.tariff_override, BIGINT, BIGINT, BOOLEAN, NUMERIC, root.training_access_when_in_debt, BOOLEAN
);

CREATE OR REPLACE FUNCTION root.get_athlete_billing_profile_v1(p_athlete_id BIGINT)
RETURNS root.athlete_billing_profile_row_v1 AS $$
DECLARE
	v_athlete root.athletes%ROWTYPE;
	v_row     root.athlete_billing_profiles%ROWTYPE;
	v_pg      BIGINT;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	SELECT * INTO v_athlete FROM root.athletes a WHERE a.id = p_athlete_id;
	IF NOT FOUND OR v_athlete.archived_at IS NOT NULL THEN
		RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
	END IF;

	SELECT * INTO v_row FROM root.athlete_billing_profiles abp WHERE abp.athlete_id = p_athlete_id;
	IF NOT FOUND THEN
		v_pg := root.resolve_athlete_pricing_group_id_v1(p_athlete_id);
		RETURN (
			p_athlete_id,
			'monthly'::root.billing_mode,
			v_pg,
			'inherit_group'::root.tariff_override,
			NULL::BIGINT,
			NULL::BIGINT,
			false,
			NULL::NUMERIC(8, 4),
			'allow'::root.training_access_when_in_debt,
			now(),
			false
		)::root.athlete_billing_profile_row_v1;
	END IF;

	IF v_row.pricing_group_id IS NULL THEN
		v_row.pricing_group_id := root.resolve_athlete_pricing_group_id_v1(p_athlete_id);
	END IF;

	RETURN (
		v_row.athlete_id,
		v_row.billing_mode,
		v_row.pricing_group_id,
		v_row.tariff_override,
		v_row.monthly_amount_cents,
		v_row.session_amount_cents,
		v_row.is_exempt,
		v_row.group_price_multiplier,
		v_row.training_access_when_in_debt,
		v_row.updated_at,
		v_row.round_tariff_to_hundreds
	)::root.athlete_billing_profile_row_v1;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.upsert_athlete_billing_profile_v1(
	p_athlete_id                   BIGINT,
	p_billing_mode                 root.billing_mode,
	p_pricing_group_id             BIGINT,
	p_tariff_override              root.tariff_override,
	p_monthly_amount_cents         BIGINT,
	p_session_amount_cents         BIGINT,
	p_is_exempt                    BOOLEAN,
	p_group_price_multiplier       NUMERIC,
	p_training_access_when_in_debt root.training_access_when_in_debt,
	p_round_tariff_to_hundreds     BOOLEAN
)
RETURNS root.athlete_billing_profile_row_v1 AS $$
DECLARE
	v_athlete root.athletes%ROWTYPE;
	v_row     root.athlete_billing_profiles%ROWTYPE;
	v_resolve root.family_resolve_row_v1;
	v_members BIGINT[];
	v_monthly BIGINT;
	v_session BIGINT;
	v_multiplier NUMERIC;
	v_exempt    BOOLEAN;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;
	IF p_billing_mode IS NULL OR p_tariff_override IS NULL OR p_training_access_when_in_debt IS NULL THEN
		RAISE EXCEPTION 'billing profile fields required' USING ERRCODE = '22023';
	END IF;

	SELECT * INTO v_athlete FROM root.athletes a WHERE a.id = p_athlete_id;
	IF NOT FOUND OR v_athlete.archived_at IS NOT NULL THEN
		RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
	END IF;

	IF p_pricing_group_id IS NOT NULL THEN
		PERFORM 1
		FROM root.groups g
		WHERE g.id = p_pricing_group_id AND g.archived_at IS NULL;
		IF NOT FOUND THEN
			RAISE EXCEPTION 'pricing group not found' USING ERRCODE = 'P0002';
		END IF;
		IF NOT EXISTS (
			SELECT 1 FROM root.group_members gm
			WHERE gm.group_id = p_pricing_group_id AND gm.athlete_id = p_athlete_id
		) THEN
			RAISE EXCEPTION 'pricing group must be athlete membership' USING ERRCODE = '22023';
		END IF;
	END IF;

	IF p_tariff_override = 'custom' AND p_monthly_amount_cents IS NULL AND p_session_amount_cents IS NULL THEN
		RAISE EXCEPTION 'custom override requires amount' USING ERRCODE = '22023';
	END IF;
	IF p_tariff_override = 'multiplier' AND p_group_price_multiplier IS NULL THEN
		RAISE EXCEPTION 'multiplier override requires group_price_multiplier' USING ERRCODE = '22023';
	END IF;

	v_monthly := p_monthly_amount_cents;
	v_session := p_session_amount_cents;
	v_multiplier := p_group_price_multiplier;
	v_exempt := COALESCE(p_is_exempt, false);

	IF p_tariff_override = 'family'::root.tariff_override THEN
		IF p_billing_mode IS DISTINCT FROM 'monthly'::root.billing_mode THEN
			RAISE EXCEPTION 'family tariff requires billing_mode monthly' USING ERRCODE = '22023';
		END IF;
		v_resolve := root.resolve_family_member_ids_v1(p_athlete_id);
		IF v_resolve.member_count < 2 THEN
			RAISE EXCEPTION 'family tariff requires at least two linked athletes' USING ERRCODE = '22023';
		END IF;
		v_members := v_resolve.member_ids;
		v_monthly := NULL;
		v_session := NULL;
		v_multiplier := NULL;
		v_exempt := false;
	END IF;

	INSERT INTO root.athlete_billing_profiles AS abp (
		athlete_id,
		billing_mode,
		pricing_group_id,
		tariff_override,
		monthly_amount_cents,
		session_amount_cents,
		is_exempt,
		group_price_multiplier,
		training_access_when_in_debt,
		round_tariff_to_hundreds,
		updated_at
	)
	VALUES (
		p_athlete_id,
		p_billing_mode,
		p_pricing_group_id,
		p_tariff_override,
		v_monthly,
		v_session,
		v_exempt,
		v_multiplier,
		p_training_access_when_in_debt,
		COALESCE(p_round_tariff_to_hundreds, false),
		now()
	)
	ON CONFLICT (athlete_id) DO UPDATE SET
		billing_mode = EXCLUDED.billing_mode,
		pricing_group_id = EXCLUDED.pricing_group_id,
		tariff_override = EXCLUDED.tariff_override,
		monthly_amount_cents = EXCLUDED.monthly_amount_cents,
		session_amount_cents = EXCLUDED.session_amount_cents,
		is_exempt = EXCLUDED.is_exempt,
		group_price_multiplier = EXCLUDED.group_price_multiplier,
		training_access_when_in_debt = EXCLUDED.training_access_when_in_debt,
		round_tariff_to_hundreds = EXCLUDED.round_tariff_to_hundreds,
		updated_at = now()
	RETURNING * INTO v_row;

	IF p_tariff_override = 'family'::root.tariff_override THEN
		PERFORM root.propagate_family_tariff_v1(v_members);
		SELECT * INTO v_row FROM root.athlete_billing_profiles abp WHERE abp.athlete_id = p_athlete_id;
	END IF;

	RETURN (
		v_row.athlete_id,
		v_row.billing_mode,
		v_row.pricing_group_id,
		v_row.tariff_override,
		v_row.monthly_amount_cents,
		v_row.session_amount_cents,
		v_row.is_exempt,
		v_row.group_price_multiplier,
		v_row.training_access_when_in_debt,
		v_row.updated_at,
		v_row.round_tariff_to_hundreds
	)::root.athlete_billing_profile_row_v1;
END;
$$ LANGUAGE plpgsql;