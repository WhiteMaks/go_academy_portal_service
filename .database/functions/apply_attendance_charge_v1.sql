DROP FUNCTION IF EXISTS root.apply_attendance_charge_v1(BIGINT, BIGINT, DATE, root.attendance_status, root.attendance_status);

CREATE OR REPLACE FUNCTION root.apply_attendance_charge_v1(
	p_athlete_id     BIGINT,
	p_group_id       BIGINT,
	p_session_date   DATE,
	p_new_status     root.attendance_status,
	p_previous_status root.attendance_status
)
RETURNS SETOF root.attendance_charge_result_v1 AS $$
DECLARE
	v_charge            root.attendance_charges%ROWTYPE;
	v_monthly           root.athlete_subscriptions%ROWTYPE;
	v_session_price     BIGINT;
	v_wallet_before     BIGINT;
	v_was_negative      BOOLEAN;
	v_ledger            root.wallet_ledger_row_v1;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 OR p_group_id IS NULL OR p_group_id <= 0 THEN
		RAISE EXCEPTION 'invalid attendance charge parameters' USING ERRCODE = '22023';
	END IF;
	IF p_session_date IS NULL THEN
		RAISE EXCEPTION 'session_date is required' USING ERRCODE = '22023';
	END IF;

	IF p_new_status IS DISTINCT FROM 'present' AND p_previous_status = 'present' THEN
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

		IF v_charge.coverage = 'balance' AND v_charge.amount_cents > 0 THEN
			PERFORM root.append_wallet_ledger_v1(
				p_athlete_id,
				'session_debit_reversal',
				v_charge.amount_cents,
				NULL,
				'Отмена списания за посещение'
			);
		END IF;

		DELETE FROM root.attendance_charges WHERE id = v_charge.id;
		RETURN QUERY SELECT 'restored'::TEXT, v_charge.coverage, NULL::TEXT, NULL::TEXT;
		RETURN;
	END IF;

	IF p_new_status <> 'present' THEN
		RETURN QUERY SELECT 'skipped'::TEXT, 'none'::root.attendance_charge_coverage, NULL::TEXT, NULL::TEXT;
		RETURN;
	END IF;

	IF p_previous_status = 'present' THEN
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

	PERFORM root.ensure_athlete_wallet_v1(p_athlete_id);

	UPDATE root.athlete_subscriptions
	SET status = 'expired', updated_at = now()
	WHERE athlete_id = p_athlete_id
		AND subscription_type = 'monthly'
		AND status = 'active'
		AND valid_until < p_session_date;

	SELECT *
	INTO v_monthly
	FROM root.athlete_subscriptions s
	WHERE s.athlete_id = p_athlete_id
		AND s.subscription_type = 'monthly'
		AND s.status = 'active'
		AND s.valid_from <= p_session_date
		AND s.valid_until >= p_session_date
	ORDER BY s.valid_until DESC, s.id DESC
	LIMIT 1;

	IF FOUND THEN
		INSERT INTO root.attendance_charges (athlete_id, group_id, session_date, coverage, amount_cents, subscription_id)
		VALUES (p_athlete_id, p_group_id, p_session_date, 'monthly', 0, v_monthly.id);
		RETURN QUERY SELECT 'applied'::TEXT, 'monthly'::root.attendance_charge_coverage, NULL::TEXT, NULL::TEXT;
		RETURN;
	END IF;

	v_session_price := root.compute_session_unit_cents_v1(p_athlete_id, p_group_id);

	IF v_session_price <= 0 THEN
		INSERT INTO root.attendance_charges (athlete_id, group_id, session_date, coverage, amount_cents)
		VALUES (p_athlete_id, p_group_id, p_session_date, 'none', 0);
		RETURN QUERY SELECT 'applied'::TEXT, 'none'::root.attendance_charge_coverage,
			'no_coverage'::TEXT, 'Нет активного покрытия, списание не применено'::TEXT;
		RETURN;
	END IF;

	SELECT w.balance_cents INTO v_wallet_before
	FROM root.athlete_wallets w WHERE w.athlete_id = p_athlete_id;

	v_was_negative := COALESCE(v_wallet_before, 0) < v_session_price;

	v_ledger := root.append_wallet_ledger_v1(
		p_athlete_id,
		'session_debit',
		v_session_price,
		NULL,
		'Списание за посещение'
	);

	INSERT INTO root.attendance_charges (
		athlete_id, group_id, session_date, coverage, amount_cents, ledger_entry_id
	)
	VALUES (
		p_athlete_id, p_group_id, p_session_date, 'balance', v_session_price, v_ledger.id
	);

	RETURN QUERY SELECT 'applied'::TEXT, 'balance'::root.attendance_charge_coverage, NULL::TEXT, NULL::TEXT;

	IF COALESCE(v_wallet_before, 0) >= 0 AND v_ledger.balance_after_cents < 0 THEN
		RETURN QUERY SELECT 'applied'::TEXT, 'balance'::root.attendance_charge_coverage,
			'balance_negative'::TEXT, 'Баланс ушёл в минус после списания'::TEXT;
	ELSIF COALESCE(v_wallet_before, 0) < v_session_price AND NOT v_was_negative THEN
		RETURN QUERY SELECT 'applied'::TEXT, 'balance'::root.attendance_charge_coverage,
			'balance_negative'::TEXT, 'Баланс ушёл в минус после списания'::TEXT;
	END IF;

	RETURN;
END;
$$ LANGUAGE plpgsql;