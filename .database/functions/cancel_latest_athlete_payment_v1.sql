DROP FUNCTION IF EXISTS root.cancel_latest_athlete_payment_v1(BIGINT);

CREATE OR REPLACE FUNCTION root.cancel_latest_athlete_payment_v1(p_athlete_id BIGINT)
RETURNS root.cancel_latest_athlete_payment_result_v1 AS $$
DECLARE
	v_athlete            root.athletes%ROWTYPE;
	v_record             root.payment_records%ROWTYPE;
	v_sessions_after     INTEGER;
	v_sessions_delta     INTEGER;
	v_affected_athletes  BIGINT[];
	v_aid                BIGINT;
	v_sync_ids           BIGINT[];
	v_sub                RECORD;
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	SELECT * INTO v_athlete FROM root.athletes a WHERE a.id = p_athlete_id;
	IF NOT FOUND OR v_athlete.archived_at IS NOT NULL THEN
		RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
	END IF;

	SELECT * INTO v_record
	FROM root.payment_records pr
	WHERE pr.athlete_id = p_athlete_id
	ORDER BY pr.created_at DESC, pr.id DESC
	LIMIT 1
	FOR UPDATE;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'no payment records to cancel' USING ERRCODE = '22023';
	END IF;

	IF EXISTS (
		SELECT 1
		FROM root.athlete_subscriptions s
		WHERE s.payment_record_id = v_record.id
			AND s.sessions_remaining < s.sessions_total
	) THEN
		RAISE EXCEPTION 'cannot cancel payment: sessions from this payment were already used'
			USING ERRCODE = '22023';
	END IF;

	v_sessions_delta := COALESCE(v_record.sessions_count, 0);

	IF v_record.kind NOT IN ('monthly', 'sessions_purchase', 'adjustment') THEN
		RAISE EXCEPTION 'unsupported payment kind for cancel' USING ERRCODE = '22023';
	END IF;

	IF v_record.kind IN ('monthly', 'sessions_purchase')
		OR (v_record.kind = 'adjustment' AND COALESCE(v_record.sessions_count, 0) > 0)
	THEN
		SELECT COALESCE(ARRAY_AGG(DISTINCT s.athlete_id), ARRAY[]::BIGINT[])
		INTO v_affected_athletes
		FROM root.athlete_subscriptions s
		WHERE s.payment_record_id = v_record.id;

		FOR v_sub IN
			SELECT s.athlete_id, s.sessions_total
			FROM root.athlete_subscriptions s
			WHERE s.payment_record_id = v_record.id
		LOOP
			UPDATE root.athletes a
			SET sessions_remaining = a.sessions_remaining - v_sub.sessions_total
			WHERE a.id = v_sub.athlete_id;
		END LOOP;

		DELETE FROM root.athlete_subscriptions s
		WHERE s.payment_record_id = v_record.id;

		DELETE FROM root.payment_records pr
		WHERE pr.id = v_record.id;

		v_sync_ids := v_affected_athletes;
		IF NOT (p_athlete_id = ANY (v_sync_ids)) THEN
			v_sync_ids := array_append(v_sync_ids, p_athlete_id);
		END IF;
		FOREACH v_aid IN ARRAY v_sync_ids
		LOOP
			PERFORM root.sync_athlete_sessions_remaining_v1(v_aid);
		END LOOP;

	ELSIF v_record.kind = 'adjustment' AND COALESCE(v_record.sessions_count, 0) < 0 THEN
		PERFORM root.restore_athlete_sessions_v1(p_athlete_id, ABS(v_record.sessions_count));

		DELETE FROM root.payment_records pr
		WHERE pr.id = v_record.id;
	ELSE
		RAISE EXCEPTION 'unsupported payment kind for cancel' USING ERRCODE = '22023';
	END IF;

	SELECT COALESCE(a.sessions_remaining, 0)::INTEGER
	INTO v_sessions_after
	FROM root.athletes a
	WHERE a.id = p_athlete_id;

	RETURN (
		p_athlete_id,
		v_sessions_after,
		v_record.id,
		v_record.kind,
		v_sessions_delta,
		v_record.created_at
	)::root.cancel_latest_athlete_payment_result_v1;
END;
$$ LANGUAGE plpgsql;