DROP FUNCTION IF EXISTS root.ensure_training_session_v1(BIGINT, BIGINT, DATE, TIME);
DROP FUNCTION IF EXISTS root.get_training_session_v1(BIGINT);

CREATE OR REPLACE FUNCTION root.ensure_training_session_v1(
	p_group_id BIGINT,
	p_rule_id BIGINT,
	p_occurrence_date DATE,
	p_start_time TIME
)
RETURNS BIGINT AS $$
DECLARE
	v_event root.schedule_event_row_v1;
	v_session_id BIGINT;
BEGIN
	IF p_group_id IS NULL OR p_group_id <= 0 THEN
		RAISE EXCEPTION 'invalid group_id' USING ERRCODE = '22023';
	END IF;
	IF p_rule_id IS NULL OR p_rule_id <= 0 THEN
		RAISE EXCEPTION 'invalid rule_id' USING ERRCODE = '22023';
	END IF;
	IF p_occurrence_date IS NULL THEN
		RAISE EXCEPTION 'occurrence_date is required' USING ERRCODE = '22023';
	END IF;
	IF p_start_time IS NULL THEN
		RAISE EXCEPTION 'start_time is required' USING ERRCODE = '22023';
	END IF;

	SELECT ev.*
	INTO v_event
	FROM root.get_schedule_events_v1(
		p_occurrence_date,
		p_occurrence_date,
		NULL,
		NULL,
		NULL,
		'active'
	) ev
	WHERE ev.group_id = p_group_id
		AND ev.rule_id = p_rule_id
		AND ev.start_time = p_start_time
	LIMIT 1;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'schedule slot not found for attendance session' USING ERRCODE = '22023';
	END IF;

	PERFORM root.assert_training_session_slot_not_cancelled_v1(
		p_group_id,
		p_rule_id,
		p_occurrence_date,
		p_start_time
	);

	PERFORM root.assert_group_membership_group_v1(p_group_id);

	INSERT INTO root.training_sessions (
		group_id,
		rule_id,
		occurrence_date,
		start_time,
		end_time
	)
	VALUES (
		p_group_id,
		p_rule_id,
		p_occurrence_date,
		v_event.start_time,
		v_event.end_time
	)
	ON CONFLICT ON CONSTRAINT training_sessions_natural_key
	DO UPDATE SET
		end_time = EXCLUDED.end_time
	RETURNING id INTO v_session_id;

	RETURN v_session_id;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.get_training_session_v1(p_session_id BIGINT)
RETURNS root.training_session_row_v1 AS $$
DECLARE
	v_row root.training_sessions%ROWTYPE;
BEGIN
	IF p_session_id IS NULL OR p_session_id <= 0 THEN
		RAISE EXCEPTION 'invalid session_id' USING ERRCODE = '22023';
	END IF;

	SELECT *
	INTO v_row
	FROM root.training_sessions ts
	WHERE ts.id = p_session_id;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'training session not found' USING ERRCODE = 'P0002';
	END IF;

	PERFORM root.assert_group_membership_group_v1(v_row.group_id);

	RETURN (
		v_row.id,
		v_row.group_id,
		v_row.rule_id,
		v_row.occurrence_date,
		v_row.start_time,
		v_row.end_time
	)::root.training_session_row_v1;
END;
$$ LANGUAGE plpgsql STABLE;