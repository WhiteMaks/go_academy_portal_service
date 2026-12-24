DROP FUNCTION IF EXISTS root.record_payment_v1(
	BIGINT, root.payment_kind, BIGINT, DATE, root.payment_method, INTEGER, INTEGER, TEXT
);

CREATE OR REPLACE FUNCTION root.record_payment_v1(
	p_athlete_id     BIGINT,
	p_kind           root.payment_kind,
	p_amount_cents   BIGINT,
	p_paid_at        DATE,
	p_method         root.payment_method,
	p_months_count   INTEGER,
	p_sessions_count INTEGER,
	p_note           TEXT
)
RETURNS root.record_payment_result_v1 AS $$
DECLARE
	v_athlete                root.athletes%ROWTYPE;
	v_record                 root.payment_records%ROWTYPE;
	v_months                 INTEGER;
	v_sessions               INTEGER;
	v_expected               BIGINT;
	v_sub                    root.athlete_subscription_row_v1;
	v_subscription_id        BIGINT;
	v_sessions_after         INTEGER;
	v_profile                root.athlete_billing_profiles%ROWTYPE;
	v_is_exempt              BOOLEAN;
	v_family_res             root.family_resolve_row_v1;
	v_is_family_monthly      BOOLEAN := false;
	v_member_id              BIGINT;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;
	IF p_kind IS NULL THEN
		RAISE EXCEPTION 'kind is required' USING ERRCODE = '22023';
	END IF;
	IF p_amount_cents IS NULL OR p_amount_cents < 0 THEN
		RAISE EXCEPTION 'amount_cents must be non-negative' USING ERRCODE = '22023';
	END IF;
	IF p_paid_at IS NULL THEN
		RAISE EXCEPTION 'paid_at is required' USING ERRCODE = '22023';
	END IF;
	IF p_method IS NULL THEN
		RAISE EXCEPTION 'payment method is required' USING ERRCODE = '22023';
	END IF;
	IF p_note IS NOT NULL AND char_length(p_note) > 2000 THEN
		RAISE EXCEPTION 'note value too long' USING ERRCODE = '22023';
	END IF;

	SELECT * INTO v_athlete FROM root.athletes a WHERE a.id = p_athlete_id;
	IF NOT FOUND OR v_athlete.archived_at IS NOT NULL THEN
		RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
	END IF;

	SELECT * INTO v_profile FROM root.athlete_billing_profiles abp WHERE abp.athlete_id = p_athlete_id;
	v_is_exempt := COALESCE(v_profile.is_exempt, false) OR COALESCE(v_profile.tariff_override = 'exempt', false);

	v_months := COALESCE(p_months_count, 1);
	v_subscription_id := NULL;

	IF p_kind = 'monthly' AND v_months <= 0 THEN
		RAISE EXCEPTION 'months_count must be positive for monthly' USING ERRCODE = '22023';
	END IF;
	IF p_kind = 'sessions_purchase' AND (p_sessions_count IS NULL OR p_sessions_count <= 0) THEN
		RAISE EXCEPTION 'sessions_count must be positive for sessions_purchase' USING ERRCODE = '22023';
	END IF;
	IF p_kind = 'adjustment' AND (p_sessions_count IS NULL OR p_sessions_count = 0) THEN
		RAISE EXCEPTION 'sessions_count delta is required for adjustment' USING ERRCODE = '22023';
	END IF;
	IF p_kind NOT IN ('monthly', 'sessions_purchase', 'adjustment') THEN
		RAISE EXCEPTION 'unsupported payment kind' USING ERRCODE = '22023';
	END IF;

	IF p_kind = 'monthly' THEN
		v_expected := root.compute_monthly_due_cents_v1(p_athlete_id, v_months);
		IF v_profile.tariff_override = 'family'::root.tariff_override
			AND v_profile.billing_mode = 'monthly'::root.billing_mode
			AND (v_expected > 0 OR NOT v_is_exempt)
		THEN
			v_family_res := root.resolve_family_member_ids_v1(p_athlete_id);
			IF v_family_res.member_count < 2 THEN
				RAISE EXCEPTION 'family monthly payment requires at least two linked athletes' USING ERRCODE = '22023';
			END IF;
			v_is_family_monthly := true;
			v_sessions := v_family_res.member_count
				* COALESCE(v_family_res.sessions_per_month, 12)
				* v_months;
		ELSIF v_expected > 0 OR NOT v_is_exempt THEN
			v_sessions := root.resolve_group_sessions_per_month_v1(
				root.resolve_athlete_pricing_group_id_v1(p_athlete_id)
			) * v_months;
		ELSE
			v_sessions := NULL;
		END IF;
	ELSIF p_kind = 'sessions_purchase' THEN
		v_sessions := p_sessions_count;
		v_expected := root.compute_sessions_due_cents_v1(p_athlete_id, v_sessions);
		IF v_expected <= 0 AND NOT v_is_exempt THEN
			v_expected := p_amount_cents;
		END IF;
	ELSIF p_kind = 'adjustment' THEN
		v_expected := 0;
		IF p_amount_cents <> 0 THEN
			RAISE EXCEPTION 'amount_cents must be 0 for adjustment' USING ERRCODE = '22023';
		END IF;
	ELSE
		v_expected := p_amount_cents;
	END IF;

	IF p_kind <> 'adjustment' AND v_expected > 0 AND p_amount_cents <> v_expected THEN
		RAISE EXCEPTION 'amount_cents must match tariff for this kind' USING ERRCODE = '22023';
	END IF;
	IF p_kind <> 'adjustment' AND v_expected <= 0 AND p_amount_cents <> 0 AND NOT v_is_exempt THEN
		RAISE EXCEPTION 'amount_cents must match tariff for this kind' USING ERRCODE = '22023';
	END IF;

	INSERT INTO root.payment_records (
		athlete_id, kind, amount_cents, paid_at, method, months_count, sessions_count, note
	)
	VALUES (
		p_athlete_id,
		p_kind,
		p_amount_cents,
		p_paid_at,
		p_method,
		CASE WHEN p_kind = 'monthly' THEN v_months ELSE NULL END,
		CASE
			WHEN p_kind = 'monthly' THEN v_sessions
			WHEN p_kind = 'sessions_purchase' THEN p_sessions_count
			WHEN p_kind = 'adjustment' THEN p_sessions_count
			ELSE NULL
		END,
		NULLIF(btrim(p_note), '')
	)
	RETURNING * INTO v_record;

	IF p_kind = 'monthly' AND v_expected = 0 AND v_is_exempt THEN
		v_subscription_id := NULL;
	ELSIF p_kind = 'monthly' AND v_is_family_monthly THEN
		FOREACH v_member_id IN ARRAY v_family_res.member_ids
		LOOP
			v_sub := root.grant_athlete_sessions_pack_v1(
				v_member_id,
				'monthly'::root.athlete_subscription_type,
				v_record.id,
				v_sessions,
				p_paid_at
			);
			IF v_member_id = p_athlete_id THEN
				v_subscription_id := v_sub.id;
			END IF;
		END LOOP;
	ELSIF p_kind = 'monthly' THEN
		v_sub := root.create_athlete_subscription_v1(
			p_athlete_id,
			'monthly'::root.athlete_subscription_type,
			v_record.id,
			v_months,
			NULL,
			p_paid_at
		);
		v_subscription_id := v_sub.id;

	ELSIF p_kind = 'sessions_purchase' AND v_expected = 0 AND v_is_exempt THEN
		v_subscription_id := NULL;
	ELSIF p_kind = 'sessions_purchase' THEN
		v_sub := root.create_athlete_subscription_v1(
			p_athlete_id,
			'sessions_purchase'::root.athlete_subscription_type,
			v_record.id,
			NULL,
			p_sessions_count,
			p_paid_at
		);
		v_subscription_id := v_sub.id;

	ELSIF p_kind = 'adjustment' THEN
		IF p_sessions_count > 0 THEN
			v_sub := root.grant_athlete_sessions_pack_v1(
				p_athlete_id,
				'sessions_purchase'::root.athlete_subscription_type,
				v_record.id,
				p_sessions_count,
				p_paid_at
			);
			v_subscription_id := v_sub.id;
		ELSE
			PERFORM root.drain_athlete_sessions_v1(p_athlete_id, ABS(p_sessions_count));
			v_subscription_id := NULL;
		END IF;
	END IF;

	SELECT a.sessions_remaining INTO v_sessions_after
	FROM root.athletes a
	WHERE a.id = p_athlete_id;

	RETURN (
		v_record.id,
		v_record.athlete_id,
		v_record.kind,
		v_record.amount_cents,
		v_record.paid_at,
		v_record.method,
		v_record.months_count,
		v_record.sessions_count,
		v_record.note,
		v_record.created_at,
		v_sessions_after,
		v_subscription_id
	)::root.record_payment_result_v1;
END;
$$ LANGUAGE plpgsql;