DROP FUNCTION IF EXISTS root.apply_attendance_charge_debit_member_v1(BIGINT, BIGINT, DATE, BIGINT, BIGINT, UUID, BIGINT);
DROP FUNCTION IF EXISTS root.apply_attendance_charge_debit_member_v1(BIGINT, BIGINT, DATE, UUID, BIGINT);
DROP FUNCTION IF EXISTS root.apply_attendance_charge_debit_member_v1(BIGINT, BIGINT, DATE, UUID);
DROP FUNCTION IF EXISTS root.apply_attendance_charge_v1(BIGINT, BIGINT, DATE, BIGINT, root.attendance_status, root.attendance_status);
DROP FUNCTION IF EXISTS root.apply_attendance_charge_v1(BIGINT, BIGINT, DATE, root.attendance_status, root.attendance_status);

-- Family pool: fan-out −1 to each linked member per billable mark on training_sessions.id.
-- Idempotency: repeat present↔absent by same athlete on same session is noop; another member's
-- mark on the same session triggers a separate fan-out.
CREATE OR REPLACE FUNCTION root.apply_attendance_charge_debit_member_v1(
	p_athlete_id                    BIGINT,
	p_group_id                      BIGINT,
	p_session_date                  DATE,
	p_session_id                    BIGINT,
	p_attendance_mark_athlete_id    BIGINT,
	p_family_attendance_event_id    UUID,
	p_family_payment_record_id      BIGINT DEFAULT NULL
)
RETURNS SETOF root.attendance_charge_result_v1 AS $$
DECLARE
	v_subscription_id  BIGINT;
	v_remaining_before INTEGER;
	v_billing_mode     root.billing_mode;
	v_session_price    BIGINT;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 OR p_group_id IS NULL OR p_group_id <= 0 THEN
		RAISE EXCEPTION 'invalid attendance charge parameters' USING ERRCODE = '22023';
	END IF;
	IF p_session_date IS NULL THEN
		RAISE EXCEPTION 'session_date is required' USING ERRCODE = '22023';
	END IF;
	IF p_session_id IS NULL OR p_session_id <= 0 THEN
		RAISE EXCEPTION 'session_id is required' USING ERRCODE = '22023';
	END IF;
	IF p_attendance_mark_athlete_id IS NULL OR p_attendance_mark_athlete_id <= 0 THEN
		RAISE EXCEPTION 'attendance_mark_athlete_id is required' USING ERRCODE = '22023';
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
		INSERT INTO root.attendance_charges (
			athlete_id, group_id, session_date, session_id, attendance_mark_athlete_id,
			coverage, amount_cents, family_attendance_event_id
		)
		VALUES (
			p_athlete_id, p_group_id, p_session_date, p_session_id, p_attendance_mark_athlete_id,
			'none', 0, p_family_attendance_event_id
		);
		RETURN QUERY SELECT 'applied'::TEXT, 'none'::root.attendance_charge_coverage,
			'no_coverage'::TEXT, 'Нет тарифа, списание не применено'::TEXT;
		RETURN;
	END IF;

	IF v_billing_mode = 'single_session'::root.billing_mode AND COALESCE(v_remaining_before, 0) <= 0 THEN
		INSERT INTO root.attendance_charges (
			athlete_id, group_id, session_date, session_id, attendance_mark_athlete_id,
			coverage, amount_cents, family_attendance_event_id
		)
		VALUES (
			p_athlete_id, p_group_id, p_session_date, p_session_id, p_attendance_mark_athlete_id,
			'none', 0, p_family_attendance_event_id
		);
		RETURN QUERY SELECT 'applied'::TEXT, 'none'::root.attendance_charge_coverage,
			'sessions_depleted'::TEXT, 'Нет предоплаченных посещений'::TEXT;
		RETURN;
	END IF;

	IF p_family_payment_record_id IS NOT NULL THEN
		v_subscription_id := root.debit_athlete_session_by_payment_record_v1(
			p_athlete_id,
			p_family_payment_record_id
		);
	ELSE
		v_subscription_id := root.debit_athlete_session_fifo_v1(p_athlete_id);
	END IF;

	IF v_subscription_id IS NULL THEN
		INSERT INTO root.attendance_charges (
			athlete_id, group_id, session_date, session_id, attendance_mark_athlete_id,
			coverage, amount_cents, family_attendance_event_id
		)
		VALUES (
			p_athlete_id, p_group_id, p_session_date, p_session_id, p_attendance_mark_athlete_id,
			'none', 0, p_family_attendance_event_id
		);
		RETURN QUERY SELECT 'applied'::TEXT, 'none'::root.attendance_charge_coverage,
			'sessions_depleted'::TEXT, 'Осталось 0 посещений'::TEXT;
		RETURN;
	END IF;

	INSERT INTO root.attendance_charges (
		athlete_id, group_id, session_date, session_id, attendance_mark_athlete_id,
		coverage, amount_cents, subscription_id, family_attendance_event_id
	)
	VALUES (
		p_athlete_id, p_group_id, p_session_date, p_session_id, p_attendance_mark_athlete_id,
		'session_pool', 0, v_subscription_id, p_family_attendance_event_id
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

CREATE OR REPLACE FUNCTION root.apply_attendance_charge_v1(
	p_athlete_id      BIGINT,
	p_group_id        BIGINT,
	p_session_date    DATE,
	p_session_id      BIGINT,
	p_new_status      root.attendance_status,
	p_previous_status root.attendance_status
)
RETURNS SETOF root.attendance_charge_result_v1 AS $$
DECLARE
	v_charge               root.attendance_charges%ROWTYPE;
	v_subscription_id      BIGINT;
	v_remaining_before     INTEGER;
	v_billing_mode         root.billing_mode;
	v_session_price        BIGINT;
	v_prev_billable        BOOLEAN;
	v_new_billable         BOOLEAN;
	v_family_fanout        BOOLEAN;
	v_resolve              root.family_resolve_row_v1;
	v_event_id             UUID;
	v_member_id            BIGINT;
	v_member_result        root.attendance_charge_result_v1;
	v_restore_coverage     root.attendance_charge_coverage;
	v_family_event_id      UUID;
	v_fanout_charge        root.attendance_charges%ROWTYPE;
	v_peek_sub_id          BIGINT;
	v_peek_payment_id      BIGINT;
	v_pool_payment_id      BIGINT;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 OR p_group_id IS NULL OR p_group_id <= 0 THEN
		RAISE EXCEPTION 'invalid attendance charge parameters' USING ERRCODE = '22023';
	END IF;
	IF p_session_date IS NULL THEN
		RAISE EXCEPTION 'session_date is required' USING ERRCODE = '22023';
	END IF;
	IF p_session_id IS NULL OR p_session_id <= 0 THEN
		RAISE EXCEPTION 'session_id is required' USING ERRCODE = '22023';
	END IF;

	v_prev_billable := p_previous_status IN ('present'::root.attendance_status, 'absent'::root.attendance_status);
	v_new_billable := p_new_status IN ('present'::root.attendance_status, 'absent'::root.attendance_status);

	IF v_prev_billable AND p_new_status = 'sick'::root.attendance_status THEN
		SELECT * INTO v_charge
		FROM root.attendance_charges ac
		WHERE ac.session_id = p_session_id
			AND ac.attendance_mark_athlete_id = p_athlete_id
		ORDER BY ac.id ASC
		LIMIT 1
		FOR UPDATE;

		IF NOT FOUND THEN
			SELECT * INTO v_charge
			FROM root.attendance_charges ac
			WHERE ac.athlete_id = p_athlete_id
				AND ac.group_id = p_group_id
				AND ac.session_date = p_session_date
				AND ac.session_id IS NULL
			FOR UPDATE;

			IF NOT FOUND THEN
				RETURN QUERY SELECT 'noop'::TEXT, 'none'::root.attendance_charge_coverage, NULL::TEXT, NULL::TEXT;
				RETURN;
			END IF;
		END IF;

		v_restore_coverage := v_charge.coverage;
		v_family_event_id := v_charge.family_attendance_event_id;

		IF v_family_event_id IS NOT NULL THEN
			FOR v_fanout_charge IN
				SELECT ac.*
				FROM root.attendance_charges ac
				WHERE ac.family_attendance_event_id = v_family_event_id
				ORDER BY ac.athlete_id
				FOR UPDATE
			LOOP
				IF v_fanout_charge.coverage = 'session_pool'::root.attendance_charge_coverage THEN
					PERFORM root.credit_athlete_session_v1(
						v_fanout_charge.athlete_id,
						v_fanout_charge.subscription_id,
						1
					);
				END IF;
				DELETE FROM root.attendance_charges WHERE id = v_fanout_charge.id;
			END LOOP;
		ELSE
			IF v_charge.coverage = 'session_pool'::root.attendance_charge_coverage THEN
				PERFORM root.credit_athlete_session_v1(
					p_athlete_id,
					v_charge.subscription_id,
					1
				);
			END IF;
			DELETE FROM root.attendance_charges WHERE id = v_charge.id;
		END IF;

		RETURN QUERY SELECT 'restored'::TEXT, v_restore_coverage, NULL::TEXT, NULL::TEXT;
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

	IF EXISTS (
		SELECT 1
		FROM root.attendance_charges ac
		WHERE ac.session_id = p_session_id
			AND ac.attendance_mark_athlete_id = p_athlete_id
	) THEN
		RETURN QUERY SELECT 'noop'::TEXT, 'none'::root.attendance_charge_coverage, NULL::TEXT, NULL::TEXT;
		RETURN;
	END IF;

	SELECT peek.subscription_id, peek.payment_record_id
	INTO v_peek_sub_id, v_peek_payment_id
	FROM root.peek_athlete_session_fifo_subscription_v1(p_athlete_id) AS peek;

	v_family_fanout := false;
	v_pool_payment_id := NULL;
	IF v_peek_sub_id IS NOT NULL
		AND root.is_family_pool_payment_record_v1(v_peek_payment_id)
	THEN
		v_resolve := root.resolve_family_member_ids_v1(p_athlete_id);
		IF COALESCE(v_resolve.member_count, 0) >= 2 THEN
			v_family_fanout := true;
			v_pool_payment_id := v_peek_payment_id;
		END IF;
	END IF;

	IF v_family_fanout THEN
		v_event_id := gen_random_uuid();
		FOREACH v_member_id IN ARRAY v_resolve.member_ids LOOP
			FOR v_member_result IN
				SELECT *
				FROM root.apply_attendance_charge_debit_member_v1(
					v_member_id,
					p_group_id,
					p_session_date,
					p_session_id,
					p_athlete_id,
					v_event_id,
					v_pool_payment_id
				)
			LOOP
				IF v_member_id = p_athlete_id THEN
					RETURN QUERY SELECT
						v_member_result.action,
						v_member_result.coverage,
						v_member_result.warning_code,
						v_member_result.warning_message;
				END IF;
			END LOOP;
		END LOOP;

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
		INSERT INTO root.attendance_charges (
			athlete_id, group_id, session_date, session_id, attendance_mark_athlete_id,
			coverage, amount_cents
		)
		VALUES (
			p_athlete_id, p_group_id, p_session_date, p_session_id, p_athlete_id,
			'none', 0
		);
		RETURN QUERY SELECT 'applied'::TEXT, 'none'::root.attendance_charge_coverage,
			'no_coverage'::TEXT, 'Нет тарифа, списание не применено'::TEXT;
		RETURN;
	END IF;

	IF v_billing_mode = 'single_session'::root.billing_mode AND COALESCE(v_remaining_before, 0) <= 0 THEN
		INSERT INTO root.attendance_charges (
			athlete_id, group_id, session_date, session_id, attendance_mark_athlete_id,
			coverage, amount_cents
		)
		VALUES (
			p_athlete_id, p_group_id, p_session_date, p_session_id, p_athlete_id,
			'none', 0
		);
		RETURN QUERY SELECT 'applied'::TEXT, 'none'::root.attendance_charge_coverage,
			'sessions_depleted'::TEXT, 'Нет предоплаченных посещений'::TEXT;
		RETURN;
	END IF;

	v_subscription_id := root.debit_athlete_session_fifo_v1(p_athlete_id);

	IF v_subscription_id IS NULL THEN
		INSERT INTO root.attendance_charges (
			athlete_id, group_id, session_date, session_id, attendance_mark_athlete_id,
			coverage, amount_cents
		)
		VALUES (
			p_athlete_id, p_group_id, p_session_date, p_session_id, p_athlete_id,
			'none', 0
		);
		RETURN QUERY SELECT 'applied'::TEXT, 'none'::root.attendance_charge_coverage,
			'sessions_depleted'::TEXT, 'Осталось 0 посещений'::TEXT;
		RETURN;
	END IF;

	INSERT INTO root.attendance_charges (
		athlete_id, group_id, session_date, session_id, attendance_mark_athlete_id,
		coverage, amount_cents, subscription_id
	)
	VALUES (
		p_athlete_id, p_group_id, p_session_date, p_session_id, p_athlete_id,
		'session_pool', 0, v_subscription_id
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