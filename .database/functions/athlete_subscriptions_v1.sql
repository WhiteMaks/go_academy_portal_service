DROP FUNCTION IF EXISTS root.create_athlete_subscription_v1(
	BIGINT, root.athlete_subscription_type, BIGINT, INTEGER, INTEGER, DATE
);
DROP FUNCTION IF EXISTS root.list_active_athlete_subscriptions_v1(BIGINT);

CREATE OR REPLACE FUNCTION root.create_athlete_subscription_v1(
	p_athlete_id           BIGINT,
	p_subscription_type    root.athlete_subscription_type,
	p_payment_record_id    BIGINT,
	p_months_count         INTEGER,
	p_sessions_count       INTEGER,
	p_paid_at              DATE
)
RETURNS root.athlete_subscription_row_v1 AS $$
DECLARE
	v_sub   root.athlete_subscriptions%ROWTYPE;
	v_month INTEGER;
	v_from  DATE;
	v_until DATE;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;
	IF p_subscription_type IS NULL THEN
		RAISE EXCEPTION 'subscription_type is required' USING ERRCODE = '22023';
	END IF;
	IF p_paid_at IS NULL THEN
		RAISE EXCEPTION 'paid_at is required' USING ERRCODE = '22023';
	END IF;
	IF p_subscription_type <> 'monthly' THEN
		RAISE EXCEPTION 'unsupported subscription type' USING ERRCODE = '22023';
	END IF;

	v_month := COALESCE(p_months_count, 1);
	IF v_month <= 0 THEN
		RAISE EXCEPTION 'months_count must be positive' USING ERRCODE = '22023';
	END IF;

	SELECT *
	INTO v_sub
	FROM root.athlete_subscriptions s
	WHERE s.athlete_id = p_athlete_id
		AND s.subscription_type = 'monthly'
		AND s.status = 'active'
		AND s.valid_until >= p_paid_at
	ORDER BY s.valid_until DESC, s.id DESC
	LIMIT 1
	FOR UPDATE;

	IF FOUND THEN
		v_from := v_sub.valid_from;
		v_until := root.add_calendar_months_v1(GREATEST(v_sub.valid_until, p_paid_at), v_month);
		UPDATE root.athlete_subscriptions
		SET
			valid_until = v_until,
			payment_record_id = p_payment_record_id,
			updated_at = now()
		WHERE id = v_sub.id
		RETURNING * INTO v_sub;
	ELSE
		v_from := p_paid_at;
		v_until := root.add_calendar_months_v1(p_paid_at, v_month);
		INSERT INTO root.athlete_subscriptions (
			athlete_id, subscription_type, status, valid_from, valid_until, payment_record_id
		)
		VALUES (
			p_athlete_id, 'monthly', 'active', v_from, v_until, p_payment_record_id
		)
		RETURNING * INTO v_sub;
	END IF;

	UPDATE root.athlete_subscriptions
	SET status = 'expired', updated_at = now()
	WHERE athlete_id = p_athlete_id
		AND subscription_type = 'monthly'
		AND status = 'active'
		AND valid_until < CURRENT_DATE
		AND id <> v_sub.id;

	RETURN (
		v_sub.id,
		v_sub.subscription_type,
		v_sub.status,
		v_sub.valid_from,
		v_sub.valid_until,
		v_sub.sessions_total,
		v_sub.sessions_remaining,
		v_sub.payment_record_id,
		v_sub.created_at,
		v_sub.updated_at
	)::root.athlete_subscription_row_v1;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.list_active_athlete_subscriptions_v1(p_athlete_id BIGINT)
RETURNS SETOF root.athlete_subscription_row_v1 AS $$
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	PERFORM root.ensure_athlete_wallet_v1(p_athlete_id);

	RETURN QUERY
	SELECT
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
	FROM root.athlete_subscriptions s
	WHERE s.athlete_id = p_athlete_id
		AND s.status = 'active'
		AND s.subscription_type = 'monthly'
		AND s.valid_until >= CURRENT_DATE
	ORDER BY s.valid_until DESC, s.id DESC;
END;
$$ LANGUAGE plpgsql STABLE;