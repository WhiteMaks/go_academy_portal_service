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
	v_group_id  BIGINT;
	v_spm       INTEGER;
	v_sessions  INTEGER;
	v_months    INTEGER;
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
	IF p_payment_record_id IS NULL OR p_payment_record_id <= 0 THEN
		RAISE EXCEPTION 'payment_record_id is required' USING ERRCODE = '22023';
	END IF;

	v_months := COALESCE(p_months_count, 1);

	IF p_subscription_type = 'monthly' THEN
		IF v_months <= 0 THEN
			RAISE EXCEPTION 'months_count must be positive for monthly' USING ERRCODE = '22023';
		END IF;
		v_group_id := root.resolve_athlete_pricing_group_id_v1(p_athlete_id);
		v_spm := root.resolve_group_sessions_per_month_v1(v_group_id);
		v_sessions := v_spm * v_months;
	ELSIF p_subscription_type = 'sessions_purchase' THEN
		v_sessions := p_sessions_count;
		IF v_sessions IS NULL OR v_sessions <= 0 THEN
			RAISE EXCEPTION 'sessions_count must be positive' USING ERRCODE = '22023';
		END IF;
	ELSE
		RAISE EXCEPTION 'unsupported subscription type' USING ERRCODE = '22023';
	END IF;

	RETURN root.grant_athlete_sessions_pack_v1(
		p_athlete_id,
		p_subscription_type,
		p_payment_record_id,
		v_sessions,
		p_paid_at
	);
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.list_active_athlete_subscriptions_v1(p_athlete_id BIGINT)
RETURNS SETOF root.athlete_subscription_row_v1 AS $$
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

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
		AND s.sessions_remaining > 0
	ORDER BY
		CASE WHEN root.is_family_pool_payment_record_v1(s.payment_record_id) THEN 1 ELSE 0 END,
		s.created_at ASC,
		s.id ASC;
END;
$$ LANGUAGE plpgsql STABLE;