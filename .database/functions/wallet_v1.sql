DROP FUNCTION IF EXISTS root.ensure_athlete_wallet_v1(BIGINT);
DROP FUNCTION IF EXISTS root.append_wallet_ledger_v1(
	BIGINT, root.wallet_ledger_entry_kind, BIGINT, BIGINT, TEXT
);
DROP FUNCTION IF EXISTS root.get_wallet_ledger_tail_v1(BIGINT, INTEGER);
DROP FUNCTION IF EXISTS root.get_athlete_wallet_v1(BIGINT, INTEGER);

CREATE OR REPLACE FUNCTION root.ensure_athlete_wallet_v1(p_athlete_id BIGINT)
RETURNS root.athlete_wallet_row_v1 AS $$
DECLARE
	v_row root.athlete_wallet_row_v1;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	INSERT INTO root.athlete_wallets (athlete_id)
	VALUES (p_athlete_id)
	ON CONFLICT (athlete_id) DO NOTHING;

	SELECT w.athlete_id, w.balance_cents
	INTO v_row.athlete_id, v_row.balance_cents
	FROM root.athlete_wallets w
	WHERE w.athlete_id = p_athlete_id;

	RETURN v_row;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.append_wallet_ledger_v1(
	p_athlete_id          BIGINT,
	p_entry_kind          root.wallet_ledger_entry_kind,
	p_amount_cents        BIGINT,
	p_payment_record_id   BIGINT,
	p_note                TEXT
)
RETURNS root.wallet_ledger_row_v1 AS $$
DECLARE
	v_wallet       root.athlete_wallets%ROWTYPE;
	v_new_balance  BIGINT;
	v_delta        BIGINT;
	v_entry        root.wallet_ledger%ROWTYPE;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;
	IF p_entry_kind IS NULL THEN
		RAISE EXCEPTION 'entry_kind is required' USING ERRCODE = '22023';
	END IF;
	IF p_amount_cents IS NULL OR p_amount_cents = 0 THEN
		RAISE EXCEPTION 'amount_cents must be non-zero' USING ERRCODE = '22023';
	END IF;

	PERFORM root.ensure_athlete_wallet_v1(p_athlete_id);

	SELECT * INTO v_wallet
	FROM root.athlete_wallets w
	WHERE w.athlete_id = p_athlete_id
	FOR UPDATE;

	v_delta := p_amount_cents;
	IF p_entry_kind = 'session_debit' THEN
		v_delta := -ABS(p_amount_cents);
	ELSIF p_entry_kind = 'session_debit_reversal' THEN
		v_delta := ABS(p_amount_cents);
	ELSIF p_entry_kind = 'payment_income' THEN
		v_delta := 0;
	ELSIF p_entry_kind = 'balance_top_up' THEN
		v_delta := ABS(p_amount_cents);
	ELSE
		RAISE EXCEPTION 'unsupported entry_kind' USING ERRCODE = '22023';
	END IF;

	v_new_balance := v_wallet.balance_cents + v_delta;

	INSERT INTO root.wallet_ledger (
		athlete_id, entry_kind, amount_cents, balance_after_cents, payment_record_id, note
	)
	VALUES (
		p_athlete_id,
		p_entry_kind,
		CASE
			WHEN p_entry_kind = 'session_debit' THEN -ABS(p_amount_cents)
			WHEN p_entry_kind = 'session_debit_reversal' THEN ABS(p_amount_cents)
			ELSE ABS(p_amount_cents)
		END,
		v_new_balance,
		p_payment_record_id,
		NULLIF(btrim(p_note), '')
	)
	RETURNING * INTO v_entry;

	IF v_delta <> 0 THEN
		UPDATE root.athlete_wallets
		SET balance_cents = v_new_balance, updated_at = now()
		WHERE athlete_id = p_athlete_id;
	END IF;

	RETURN (
		v_entry.id,
		v_entry.entry_kind,
		v_entry.amount_cents,
		v_entry.balance_after_cents,
		v_entry.payment_record_id,
		v_entry.note,
		v_entry.created_at
	)::root.wallet_ledger_row_v1;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.get_wallet_ledger_tail_v1(
	p_athlete_id BIGINT,
	p_limit      INTEGER
)
RETURNS SETOF root.wallet_ledger_row_v1 AS $$
DECLARE
	v_limit INTEGER;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	v_limit := COALESCE(p_limit, 20);
	IF v_limit < 1 OR v_limit > 100 THEN
		RAISE EXCEPTION 'ledger limit must be between 1 and 100' USING ERRCODE = '22023';
	END IF;

	PERFORM root.ensure_athlete_wallet_v1(p_athlete_id);

	RETURN QUERY
	SELECT
		wl.id,
		wl.entry_kind,
		wl.amount_cents,
		wl.balance_after_cents,
		wl.payment_record_id,
		wl.note,
		wl.created_at
	FROM root.wallet_ledger wl
	WHERE wl.athlete_id = p_athlete_id
	ORDER BY wl.created_at DESC, wl.id DESC
	LIMIT v_limit;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.get_athlete_wallet_v1(
	p_athlete_id BIGINT,
	p_ledger_limit INTEGER
)
RETURNS root.athlete_wallet_row_v1 AS $$
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	PERFORM 1
	FROM root.athletes a
	WHERE a.id = p_athlete_id AND a.archived_at IS NULL;
	IF NOT FOUND THEN
		RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
	END IF;

	RETURN root.ensure_athlete_wallet_v1(p_athlete_id);
END;
$$ LANGUAGE plpgsql STABLE;