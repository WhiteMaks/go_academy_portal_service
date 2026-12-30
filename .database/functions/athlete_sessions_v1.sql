DROP FUNCTION IF EXISTS root.sync_athlete_sessions_remaining_v1(BIGINT);
DROP FUNCTION IF EXISTS root.grant_athlete_sessions_pack_v1(
	BIGINT, root.athlete_subscription_type, BIGINT, INTEGER, DATE
);
DROP FUNCTION IF EXISTS root.resolve_group_sessions_per_month_v1(BIGINT);
DROP FUNCTION IF EXISTS root.debit_athlete_session_by_payment_record_v1(BIGINT, BIGINT);
DROP FUNCTION IF EXISTS root.debit_athlete_session_fifo_v1(BIGINT);
DROP FUNCTION IF EXISTS root.reduce_athlete_pack_sessions_v1(BIGINT, INTEGER);
DROP FUNCTION IF EXISTS root.apply_pack_session_to_athlete_debt_v1(BIGINT);
DROP FUNCTION IF EXISTS root.debit_athlete_session_debt_v1(BIGINT);
DROP FUNCTION IF EXISTS root.credit_athlete_session_v1(BIGINT, BIGINT, INTEGER);
DROP FUNCTION IF EXISTS root.drain_athlete_sessions_v1(BIGINT, INTEGER);
DROP FUNCTION IF EXISTS root.restore_athlete_sessions_v1(BIGINT, INTEGER);

-- Model 2: athletes.sessions_remaining is source of truth; packs align (debt payoff, no phantom pack remainder).
CREATE OR REPLACE FUNCTION root.reduce_athlete_pack_sessions_v1(p_athlete_id BIGINT, p_count INTEGER)
RETURNS VOID AS $$
DECLARE
	v_left INTEGER;
	v_sub  root.athlete_subscriptions%ROWTYPE;
	v_take INTEGER;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 OR p_count IS NULL OR p_count <= 0 THEN
		RETURN;
	END IF;

	v_left := p_count;

	FOR v_sub IN
		SELECT *
		FROM root.athlete_subscriptions s
		WHERE s.athlete_id = p_athlete_id
			AND s.status = 'active'
			AND s.sessions_remaining > 0
		ORDER BY
			CASE WHEN root.is_family_pool_payment_record_v1(s.payment_record_id) THEN 1 ELSE 0 END,
			s.created_at ASC,
			s.id ASC
		FOR UPDATE
	LOOP
		EXIT WHEN v_left <= 0;
		v_take := LEAST(v_sub.sessions_remaining, v_left);
		UPDATE root.athlete_subscriptions
		SET
			sessions_remaining = sessions_remaining - v_take,
			status = CASE WHEN sessions_remaining - v_take <= 0 THEN 'expired'::root.athlete_subscription_status ELSE status END,
			updated_at = now()
		WHERE id = v_sub.id;
		v_left := v_left - v_take;
	END LOOP;

	IF v_left > 0 THEN
		RAISE EXCEPTION 'not enough pack sessions to reduce' USING ERRCODE = '22023';
	END IF;
END;
$$ LANGUAGE plpgsql;

-- FIFO: consume one pack session to raise aggregate (pay session_debt without new attendance).
CREATE OR REPLACE FUNCTION root.apply_pack_session_to_athlete_debt_v1(p_athlete_id BIGINT)
RETURNS BOOLEAN AS $$
DECLARE
	v_sub root.athlete_subscriptions%ROWTYPE;
BEGIN
	SELECT s.*
	INTO v_sub
	FROM root.athlete_subscriptions s
	WHERE s.athlete_id = p_athlete_id
		AND s.status = 'active'
		AND s.sessions_remaining > 0
	ORDER BY
		CASE WHEN root.is_family_pool_payment_record_v1(s.payment_record_id) THEN 1 ELSE 0 END,
		s.created_at ASC,
		s.id ASC
	LIMIT 1
	FOR UPDATE;

	IF NOT FOUND THEN
		RETURN FALSE;
	END IF;

	UPDATE root.athlete_subscriptions
	SET
		sessions_remaining = sessions_remaining - 1,
		status = CASE WHEN sessions_remaining - 1 <= 0 THEN 'expired'::root.athlete_subscription_status ELSE status END,
		updated_at = now()
	WHERE id = v_sub.id;

	UPDATE root.athletes
	SET sessions_remaining = COALESCE(sessions_remaining, 0) + 1
	WHERE id = p_athlete_id;

	RETURN TRUE;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.sync_athlete_sessions_remaining_v1(p_athlete_id BIGINT)
RETURNS INTEGER AS $$
DECLARE
	v_pack_sum INTEGER;
	v_current  INTEGER;
	v_excess   INTEGER;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	SELECT COALESCE(a.sessions_remaining, 0)::INTEGER
	INTO v_current
	FROM root.athletes a
	WHERE a.id = p_athlete_id
	FOR UPDATE;

	WHILE v_current < 0 LOOP
		EXIT WHEN NOT root.apply_pack_session_to_athlete_debt_v1(p_athlete_id);
		v_current := v_current + 1;
	END LOOP;

	SELECT COALESCE(SUM(s.sessions_remaining), 0)::INTEGER
	INTO v_pack_sum
	FROM root.athlete_subscriptions s
	WHERE s.athlete_id = p_athlete_id
		AND s.status = 'active'
		AND s.sessions_remaining > 0;

	IF v_current >= 0 AND v_pack_sum > v_current THEN
		v_excess := v_pack_sum - v_current;
		PERFORM root.reduce_athlete_pack_sessions_v1(p_athlete_id, v_excess);
	END IF;

	SELECT COALESCE(SUM(s.sessions_remaining), 0)::INTEGER
	INTO v_pack_sum
	FROM root.athlete_subscriptions s
	WHERE s.athlete_id = p_athlete_id
		AND s.status = 'active'
		AND s.sessions_remaining > 0;

	IF v_current >= 0 AND v_current <> v_pack_sum THEN
		UPDATE root.athletes
		SET sessions_remaining = v_pack_sum
		WHERE id = p_athlete_id;
		v_current := v_pack_sum;
	END IF;

	RETURN v_current;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.resolve_group_sessions_per_month_v1(p_group_id BIGINT)
RETURNS INTEGER AS $$
DECLARE
	v_spm INTEGER;
BEGIN
	IF p_group_id IS NULL OR p_group_id <= 0 THEN
		RETURN 12;
	END IF;

	SELECT COALESCE(gp.sessions_per_month, 12) INTO v_spm
	FROM root.group_pricing gp
	WHERE gp.group_id = p_group_id;

	RETURN COALESCE(v_spm, 12);
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.grant_athlete_sessions_pack_v1(
	p_athlete_id        BIGINT,
	p_subscription_type root.athlete_subscription_type,
	p_payment_record_id BIGINT,
	p_sessions          INTEGER,
	p_paid_at           DATE
)
RETURNS root.athlete_subscription_row_v1 AS $$
DECLARE
	v_sub        root.athlete_subscriptions%ROWTYPE;
	v_agg_before INTEGER;
	v_payoff     INTEGER;
	v_pack_rem   INTEGER;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;
	IF p_sessions IS NULL OR p_sessions <= 0 THEN
		RAISE EXCEPTION 'sessions must be positive' USING ERRCODE = '22023';
	END IF;
	IF p_paid_at IS NULL THEN
		RAISE EXCEPTION 'paid_at is required' USING ERRCODE = '22023';
	END IF;

	SELECT COALESCE(a.sessions_remaining, 0)::INTEGER
	INTO v_agg_before
	FROM root.athletes a
	WHERE a.id = p_athlete_id
	FOR UPDATE;

	v_payoff := LEAST(p_sessions, GREATEST(0, -v_agg_before));
	v_pack_rem := p_sessions - v_payoff;

	INSERT INTO root.athlete_subscriptions (
		athlete_id,
		subscription_type,
		status,
		valid_from,
		valid_until,
		sessions_total,
		sessions_remaining,
		payment_record_id
	)
	VALUES (
		p_athlete_id,
		p_subscription_type,
		'active',
		p_paid_at,
		NULL,
		p_sessions,
		v_pack_rem,
		p_payment_record_id
	)
	RETURNING * INTO v_sub;

	UPDATE root.athletes
	SET sessions_remaining = v_agg_before + p_sessions
	WHERE id = p_athlete_id;

	PERFORM root.sync_athlete_sessions_remaining_v1(p_athlete_id);

	SELECT * INTO v_sub FROM root.athlete_subscriptions WHERE id = v_sub.id;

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

CREATE OR REPLACE FUNCTION root.debit_athlete_session_by_payment_record_v1(
	p_athlete_id         BIGINT,
	p_payment_record_id  BIGINT
)
RETURNS BIGINT AS $$
DECLARE
	v_sub root.athlete_subscriptions%ROWTYPE;
BEGIN
	IF p_payment_record_id IS NULL OR p_payment_record_id <= 0 THEN
		RETURN NULL;
	END IF;

	SELECT *
	INTO v_sub
	FROM root.athlete_subscriptions s
	WHERE s.athlete_id = p_athlete_id
		AND s.payment_record_id = p_payment_record_id
		AND s.status = 'active'
		AND s.sessions_remaining > 0
	ORDER BY s.created_at ASC, s.id ASC
	LIMIT 1
	FOR UPDATE;

	IF NOT FOUND THEN
		RETURN NULL;
	END IF;

	UPDATE root.athlete_subscriptions
	SET
		sessions_remaining = sessions_remaining - 1,
		status = CASE WHEN sessions_remaining - 1 <= 0 THEN 'expired'::root.athlete_subscription_status ELSE status END,
		updated_at = now()
	WHERE id = v_sub.id;

	UPDATE root.athletes
	SET sessions_remaining = sessions_remaining - 1
	WHERE id = p_athlete_id;

	RETURN v_sub.id;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.debit_athlete_session_debt_v1(p_athlete_id BIGINT)
RETURNS VOID AS $$
BEGIN
	UPDATE root.athletes
	SET sessions_remaining = COALESCE(sessions_remaining, 0) - 1
	WHERE id = p_athlete_id;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.debit_athlete_session_fifo_v1(p_athlete_id BIGINT)
RETURNS BIGINT AS $$
DECLARE
	v_sub root.athlete_subscriptions%ROWTYPE;
BEGIN
	SELECT s.*
	INTO v_sub
	FROM root.athlete_subscriptions s
	WHERE s.athlete_id = p_athlete_id
		AND s.status = 'active'
		AND s.sessions_remaining > 0
	ORDER BY
		CASE WHEN root.is_family_pool_payment_record_v1(s.payment_record_id) THEN 1 ELSE 0 END,
		s.created_at ASC,
		s.id ASC
	LIMIT 1
	FOR UPDATE;

	IF NOT FOUND THEN
		RETURN NULL;
	END IF;

	UPDATE root.athlete_subscriptions
	SET
		sessions_remaining = sessions_remaining - 1,
		status = CASE WHEN sessions_remaining - 1 <= 0 THEN 'expired'::root.athlete_subscription_status ELSE status END,
		updated_at = now()
	WHERE id = v_sub.id;

	UPDATE root.athletes
	SET sessions_remaining = sessions_remaining - 1
	WHERE id = p_athlete_id;

	RETURN v_sub.id;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.credit_athlete_session_v1(
	p_athlete_id      BIGINT,
	p_subscription_id BIGINT,
	p_count           INTEGER
)
RETURNS VOID AS $$
DECLARE
	v_sub root.athlete_subscriptions%ROWTYPE;
	v_cnt INTEGER;
BEGIN
	v_cnt := COALESCE(p_count, 1);
	IF v_cnt <= 0 THEN
		RETURN;
	END IF;

	IF p_subscription_id IS NULL THEN
		UPDATE root.athletes
		SET sessions_remaining = COALESCE(sessions_remaining, 0) + v_cnt
		WHERE id = p_athlete_id;
		RETURN;
	END IF;

	SELECT * INTO v_sub
	FROM root.athlete_subscriptions s
	WHERE s.id = p_subscription_id
	FOR UPDATE;

	IF FOUND THEN
		UPDATE root.athlete_subscriptions
		SET
			sessions_remaining = LEAST(sessions_remaining + v_cnt, sessions_total),
			status = 'active',
			updated_at = now()
		WHERE id = v_sub.id;

		UPDATE root.athletes
		SET sessions_remaining = sessions_remaining + v_cnt
		WHERE id = p_athlete_id;
	END IF;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.drain_athlete_sessions_v1(p_athlete_id BIGINT, p_count INTEGER)
RETURNS VOID AS $$
DECLARE
	v_left   INTEGER;
	v_sub    root.athlete_subscriptions%ROWTYPE;
	v_take   INTEGER;
BEGIN
	IF p_count IS NULL OR p_count <= 0 THEN
		RETURN;
	END IF;

	v_left := p_count;

	FOR v_sub IN
		SELECT *
		FROM root.athlete_subscriptions s
		WHERE s.athlete_id = p_athlete_id
			AND s.status = 'active'
			AND s.sessions_remaining > 0
		ORDER BY s.created_at ASC, s.id ASC
		FOR UPDATE
	LOOP
		EXIT WHEN v_left <= 0;
		v_take := LEAST(v_sub.sessions_remaining, v_left);
		UPDATE root.athlete_subscriptions
		SET
			sessions_remaining = sessions_remaining - v_take,
			status = CASE WHEN sessions_remaining - v_take <= 0 THEN 'expired'::root.athlete_subscription_status ELSE status END,
			updated_at = now()
		WHERE id = v_sub.id;
		v_left := v_left - v_take;
	END LOOP;

	IF v_left > 0 THEN
		RAISE EXCEPTION 'not enough sessions remaining for adjustment' USING ERRCODE = '22023';
	END IF;

	PERFORM root.sync_athlete_sessions_remaining_v1(p_athlete_id);
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.restore_athlete_sessions_v1(p_athlete_id BIGINT, p_count INTEGER)
RETURNS VOID AS $$
DECLARE
	v_left INTEGER;
	v_sub  root.athlete_subscriptions%ROWTYPE;
	v_add  INTEGER;
BEGIN
	IF p_count IS NULL OR p_count <= 0 THEN
		RETURN;
	END IF;

	v_left := p_count;

	FOR v_sub IN
		SELECT *
		FROM root.athlete_subscriptions s
		WHERE s.athlete_id = p_athlete_id
		ORDER BY s.created_at ASC, s.id ASC
		FOR UPDATE
	LOOP
		EXIT WHEN v_left <= 0;
		IF v_sub.sessions_remaining >= v_sub.sessions_total THEN
			CONTINUE;
		END IF;
		v_add := LEAST(v_sub.sessions_total - v_sub.sessions_remaining, v_left);
		UPDATE root.athlete_subscriptions
		SET
			sessions_remaining = sessions_remaining + v_add,
			status = 'active'::root.athlete_subscription_status,
			updated_at = now()
		WHERE id = v_sub.id;
		v_left := v_left - v_add;
	END LOOP;

	IF v_left > 0 THEN
		RAISE EXCEPTION 'cannot restore sessions beyond subscription capacity' USING ERRCODE = '22023';
	END IF;

	UPDATE root.athletes
	SET sessions_remaining = sessions_remaining + (p_count - v_left)
	WHERE id = p_athlete_id;
END;
$$ LANGUAGE plpgsql;