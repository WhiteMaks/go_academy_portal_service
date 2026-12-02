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
	v_athlete         root.athletes%ROWTYPE;
	v_record          root.payment_records%ROWTYPE;
	v_months          INTEGER;
	v_sessions        INTEGER;
	v_expected        BIGINT;
	v_wallet          root.athlete_wallet_row_v1;
	v_sub             root.athlete_subscription_row_v1;
	v_subscription_id BIGINT;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;
	IF p_kind IS NULL THEN
		RAISE EXCEPTION 'kind is required' USING ERRCODE = '22023';
	END IF;
	IF p_amount_cents IS NULL OR p_amount_cents <= 0 THEN
		RAISE EXCEPTION 'amount_cents must be positive' USING ERRCODE = '22023';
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

	v_months := COALESCE(p_months_count, 1);

	IF p_kind = 'monthly' AND v_months <= 0 THEN
		RAISE EXCEPTION 'months_count must be positive for monthly' USING ERRCODE = '22023';
	END IF;
	IF p_kind = 'balance_top_up' AND p_sessions_count IS NOT NULL AND p_sessions_count <= 0 THEN
		RAISE EXCEPTION 'sessions_count must be positive when set' USING ERRCODE = '22023';
	END IF;
	IF p_kind NOT IN ('monthly', 'balance_top_up') THEN
		RAISE EXCEPTION 'unsupported payment kind' USING ERRCODE = '22023';
	END IF;

	v_wallet := root.ensure_athlete_wallet_v1(p_athlete_id);

	IF p_kind = 'monthly' THEN
		v_expected := root.compute_monthly_due_cents_v1(p_athlete_id, v_months);
	ELSIF p_kind = 'balance_top_up' AND p_sessions_count IS NOT NULL THEN
		v_sessions := p_sessions_count;
		v_expected := root.compute_sessions_due_cents_v1(p_athlete_id, v_sessions);
		IF v_expected <= 0 THEN
			v_expected := p_amount_cents;
		END IF;
	ELSIF p_kind = 'balance_top_up' THEN
		v_expected := p_amount_cents;
	ELSE
		v_expected := p_amount_cents;
	END IF;

	IF v_expected > 0 AND p_amount_cents <> v_expected THEN
		RAISE EXCEPTION 'amount_cents must match tariff for this kind' USING ERRCODE = '22023';
	END IF;

	INSERT INTO root.payment_records (
		athlete_id, kind, amount_cents, paid_at, method, months_count, sessions_count, note
	)
	VALUES (
		p_athlete_id, p_kind, p_amount_cents, p_paid_at, p_method,
		CASE WHEN p_kind = 'monthly' THEN v_months ELSE NULL END,
		CASE
			WHEN p_kind = 'balance_top_up' AND p_sessions_count IS NOT NULL THEN p_sessions_count
			ELSE NULL
		END,
		NULLIF(btrim(p_note), '')
	)
	RETURNING * INTO v_record;

	v_subscription_id := NULL;

	IF p_kind = 'balance_top_up' THEN
		PERFORM root.append_wallet_ledger_v1(
			p_athlete_id, 'balance_top_up', p_amount_cents, v_record.id, p_note
		);
		v_wallet := root.ensure_athlete_wallet_v1(p_athlete_id);

	ELSIF p_kind = 'monthly' THEN
		PERFORM root.append_wallet_ledger_v1(
			p_athlete_id, 'payment_income', p_amount_cents, v_record.id, p_note
		);

		v_sub := root.create_athlete_subscription_v1(
			p_athlete_id,
			'monthly'::root.athlete_subscription_type,
			v_record.id,
			v_months,
			v_sessions,
			p_paid_at
		);
		v_subscription_id := v_sub.id;
	END IF;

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
		v_wallet.balance_cents,
		v_subscription_id
	)::root.record_payment_result_v1;
END;
$$ LANGUAGE plpgsql;