DROP FUNCTION IF EXISTS root.get_athlete_billing_v1(BIGINT, INTEGER);

CREATE OR REPLACE FUNCTION root.get_athlete_billing_v1(
	p_athlete_id    BIGINT,
	p_payment_limit INTEGER
)
RETURNS root.athlete_billing_row_v1 AS $$
DECLARE
	v_limit     INTEGER;
	v_remaining INTEGER;
	v_subs      root.athlete_subscription_row_v1[];
	v_payments  root.payment_record_row_v1[];
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	PERFORM 1 FROM root.athletes a WHERE a.id = p_athlete_id AND a.archived_at IS NULL;
	IF NOT FOUND THEN
		RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
	END IF;

	v_limit := COALESCE(p_payment_limit, 20);
	IF v_limit < 1 OR v_limit > 100 THEN
		RAISE EXCEPTION 'payment limit must be between 1 and 100' USING ERRCODE = '22023';
	END IF;

	SELECT a.sessions_remaining INTO v_remaining FROM root.athletes a WHERE a.id = p_athlete_id;

	SELECT COALESCE(array_agg(sub_row), '{}'::root.athlete_subscription_row_v1[])
	INTO v_subs
	FROM (
		SELECT (
			s.id,
			s.subscription_type,
			s.status,
			s.valid_from,
			s.valid_until,
			s.sessions_total,
			s.sessions_remaining,
			s.payment_record_id,
			s.created_at,
			s.updated_at
		)::root.athlete_subscription_row_v1 AS sub_row
		FROM root.athlete_subscriptions s
		WHERE s.athlete_id = p_athlete_id
			AND s.status = 'active'
			AND s.sessions_remaining > 0
		ORDER BY s.created_at ASC, s.id ASC
	) subq;

	SELECT COALESCE(array_agg(pay_row), '{}'::root.payment_record_row_v1[])
	INTO v_payments
	FROM (
		SELECT (
			pr.id,
			pr.athlete_id,
			pr.kind,
			pr.amount_cents,
			pr.paid_at,
			pr.method,
			pr.months_count,
			pr.sessions_count,
			pr.note,
			pr.created_at
		)::root.payment_record_row_v1 AS pay_row
		FROM root.payment_records pr
		WHERE pr.athlete_id = p_athlete_id
		ORDER BY pr.created_at DESC, pr.id DESC
		LIMIT v_limit
	) payq;

	RETURN (
		p_athlete_id,
		COALESCE(v_remaining, 0),
		v_subs,
		v_payments
	)::root.athlete_billing_row_v1;
END;
$$ LANGUAGE plpgsql STABLE;