DROP FUNCTION IF EXISTS root.apply_attendance_charge_v1(BIGINT, BIGINT, DATE, root.attendance_status, root.attendance_status);

CREATE OR REPLACE FUNCTION root.apply_attendance_charge_v1(
	p_athlete_id      BIGINT,
	p_group_id        BIGINT,
	p_session_date    DATE,
	p_new_status      root.attendance_status,
	p_previous_status root.attendance_status
)
RETURNS SETOF root.attendance_charge_result_v1 AS $$
DECLARE
	v_charge            root.attendance_charges%ROWTYPE;
	v_subscription_id   BIGINT;
	v_remaining_before  INTEGER;
	v_billing_mode      root.billing_mode;
	v_session_price     BIGINT;
	v_prev_billable     BOOLEAN;
	v_new_billable      BOOLEAN;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 OR p_group_id IS NULL OR p_group_id <= 0 THEN
		RAISE EXCEPTION 'invalid attendance charge parameters' USING ERRCODE = '22023';
	END IF;
	IF p_session_date IS NULL THEN
		RAISE EXCEPTION 'session_date is required' USING ERRCODE = '22023';
	END IF;

	v_prev_billable := p_previous_status IN ('present'::root.attendance_status, 'absent'::root.attendance_status);
	v_new_billable := p_new_status IN ('present'::root.attendance_status, 'absent'::root.attendance_status);

	IF v_prev_billable AND p_new_status = 'sick'::root.attendance_status THEN
		SELECT * INTO v_charge
		FROM root.attendance_charges ac
		WHERE ac.athlete_id = p_athlete_id
			AND ac.group_id = p_group_id
			AND ac.session_date = p_session_date
		FOR UPDATE;

		IF NOT FOUND THEN
			RETURN QUERY SELECT 'noop'::TEXT, 'none'::root.attendance_charge_coverage, NULL::TEXT, NULL::TEXT;
			RETURN;
		END IF;

		IF v_charge.coverage = 'session_pool'::root.attendance_charge_coverage THEN
			PERFORM root.credit_athlete_session_v1(
				p_athlete_id,
				v_charge.subscription_id,
				1
			);
		END IF;

		DELETE FROM root.attendance_charges WHERE id = v_charge.id;
		RETURN QUERY SELECT 'restored'::TEXT, v_charge.coverage, NULL::TEXT, NULL::TEXT;
		RETURN;
	END IF;

	IF NOT v_new_billable THEN
		RETURN QUERY SELECT 'skipped'::TEXT, 'none'::root.attendance_charge_coverage, NULL::TEXT, NULL::TEXT;
		RETURN;
	END IF;

	IF v_prev_billable THEN
		RETURN QUERY SELECT 'noop'::TEXT, 'none'::root.attendance_charge_coverage, NULL::TEXT, NULL::TEXT;
		RETURN;
	END IF;

	SELECT * INTO v_charge
	FROM root.attendance_charges ac
	WHERE ac.athlete_id = p_athlete_id
		AND ac.group_id = p_group_id
		AND ac.session_date = p_session_date;

	IF FOUND THEN
		RETURN QUERY SELECT 'noop'::TEXT, v_charge.coverage, NULL::TEXT, NULL::TEXT;
		RETURN;
	END IF;

	SELECT COALESCE(abp.billing_mode, 'monthly'::root.billing_mode)
	INTO v_billing_mode
	FROM root.athlete_billing_profiles abp
	WHERE abp.athlete_id = p_athlete_id;

	SELECT a.sessions_remaining INTO v_remaining_before
	FROM root.athletes a
	WHERE a.id = p_athlete_id
	FOR UPDATE;

	v_session_price := root.compute_session_unit_cents_v1(p_athlete_id, p_group_id);
	IF v_session_price <= 0 THEN
		INSERT INTO root.attendance_charges (athlete_id, group_id, session_date, coverage, amount_cents)
		VALUES (p_athlete_id, p_group_id, p_session_date, 'none', 0);
		RETURN QUERY SELECT 'applied'::TEXT, 'none'::root.attendance_charge_coverage,
			'no_coverage'::TEXT, 'Нет тарифа, списание не применено'::TEXT;
		RETURN;
	END IF;

	IF v_billing_mode = 'single_session'::root.billing_mode AND COALESCE(v_remaining_before, 0) <= 0 THEN
		INSERT INTO root.attendance_charges (athlete_id, group_id, session_date, coverage, amount_cents)
		VALUES (p_athlete_id, p_group_id, p_session_date, 'none', 0);
		RETURN QUERY SELECT 'applied'::TEXT, 'none'::root.attendance_charge_coverage,
			'sessions_depleted'::TEXT, 'Нет предоплаченных посещений'::TEXT;
		RETURN;
	END IF;

	v_subscription_id := root.debit_athlete_session_fifo_v1(p_athlete_id);

	IF v_subscription_id IS NULL THEN
		INSERT INTO root.attendance_charges (athlete_id, group_id, session_date, coverage, amount_cents)
		VALUES (p_athlete_id, p_group_id, p_session_date, 'none', 0);
		RETURN QUERY SELECT 'applied'::TEXT, 'none'::root.attendance_charge_coverage,
			'sessions_depleted'::TEXT, 'Осталось 0 посещений'::TEXT;
		RETURN;
	END IF;

	INSERT INTO root.attendance_charges (
		athlete_id, group_id, session_date, coverage, amount_cents, subscription_id
	)
	VALUES (
		p_athlete_id, p_group_id, p_session_date, 'session_pool', 0, v_subscription_id
	);

	RETURN QUERY SELECT 'applied'::TEXT, 'session_pool'::root.attendance_charge_coverage, NULL::TEXT, NULL::TEXT;

	IF COALESCE(v_remaining_before, 0) <= 2 THEN
		RETURN QUERY SELECT 'applied'::TEXT, 'session_pool'::root.attendance_charge_coverage,
			'sessions_low'::TEXT, 'Мало оставшихся посещений'::TEXT;
	END IF;

	IF COALESCE(v_remaining_before, 0) = 1 THEN
		RETURN QUERY SELECT 'applied'::TEXT, 'session_pool'::root.attendance_charge_coverage,
			'sessions_depleted'::TEXT, 'Последнее посещение списано'::TEXT;
	END IF;

	RETURN;
END;
$$ LANGUAGE plpgsql;