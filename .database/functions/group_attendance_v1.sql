DROP FUNCTION IF EXISTS root.get_group_attendance_v1(BIGINT, DATE);
DROP FUNCTION IF EXISTS root.get_group_attendance_v1(BIGINT, BIGINT);
DROP FUNCTION IF EXISTS root.upsert_group_attendance_v1(BIGINT, DATE, root.group_attendance_mark_input_v1[]);
DROP FUNCTION IF EXISTS root.upsert_group_attendance_v1(BIGINT, BIGINT, root.group_attendance_mark_input_v1[]);

CREATE OR REPLACE FUNCTION root.get_group_attendance_v1(
	p_group_id BIGINT,
	p_session_id BIGINT
)
RETURNS SETOF root.group_attendance_mark_row_v1 AS $$
DECLARE
	v_session root.training_sessions%ROWTYPE;
BEGIN
	IF p_session_id IS NULL OR p_session_id <= 0 THEN
		RAISE EXCEPTION 'session_id is required' USING ERRCODE = '22023';
	END IF;

	SELECT *
	INTO v_session
	FROM root.training_sessions ts
	WHERE ts.id = p_session_id;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'training session not found' USING ERRCODE = 'P0002';
	END IF;

	IF v_session.group_id <> p_group_id THEN
		RAISE EXCEPTION 'session does not belong to group' USING ERRCODE = '22023';
	END IF;

	PERFORM root.assert_group_membership_group_v1(p_group_id);

	RETURN QUERY
	SELECT
		m.athlete_id,
		m.status,
		m.updated_at
	FROM root.group_attendance_marks m
	WHERE m.session_id = p_session_id
	ORDER BY m.athlete_id;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.upsert_group_attendance_v1(
	p_group_id BIGINT,
	p_session_id BIGINT,
	p_marks root.group_attendance_mark_input_v1[]
)
RETURNS SETOF root.group_attendance_upsert_item_v1 AS $$
	DECLARE
	mark root.group_attendance_mark_input_v1;
	v_athlete_id BIGINT;
	v_session root.training_sessions%ROWTYPE;
	v_updated_at TIMESTAMPTZ;
	v_prev_status root.attendance_status;
	v_charge root.attendance_charge_result_v1;
	v_projected INTEGER;
BEGIN
	IF p_session_id IS NULL OR p_session_id <= 0 THEN
		RAISE EXCEPTION 'session_id is required' USING ERRCODE = '22023';
	END IF;

	SELECT *
	INTO v_session
	FROM root.training_sessions ts
	WHERE ts.id = p_session_id;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'training session not found' USING ERRCODE = 'P0002';
	END IF;

	IF v_session.group_id <> p_group_id THEN
		RAISE EXCEPTION 'session does not belong to group' USING ERRCODE = '22023';
	END IF;

	PERFORM root.assert_training_session_slot_not_cancelled_v1(
		v_session.group_id,
		v_session.rule_id,
		v_session.occurrence_date,
		v_session.start_time
	);

	PERFORM root.assert_group_membership_group_v1(p_group_id);

	IF p_marks IS NULL OR cardinality(p_marks) = 0 THEN
		RETURN QUERY
		SELECT
			'mark'::TEXT,
			m.athlete_id,
			m.status,
			m.updated_at,
			NULL::TEXT,
			NULL::TEXT,
			NULL::INTEGER
		FROM root.group_attendance_marks m
		WHERE m.session_id = p_session_id
		ORDER BY m.athlete_id;
		RETURN;
	END IF;

	FOREACH mark IN ARRAY p_marks LOOP
		v_athlete_id := mark.athlete_id;
		IF v_athlete_id IS NULL OR v_athlete_id <= 0 THEN
			RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
		END IF;

		PERFORM 1
		FROM root.athletes a
		WHERE a.id = v_athlete_id AND a.archived_at IS NULL;
		IF NOT FOUND THEN
			RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
		END IF;

		IF NOT EXISTS (
			SELECT 1
			FROM root.group_members gm
			WHERE gm.group_id = p_group_id AND gm.athlete_id = v_athlete_id
		) THEN
			RAISE EXCEPTION 'athlete is not in group for attendance' USING ERRCODE = '22023';
		END IF;

		-- PL/pgSQL keeps SELECT INTO target on NOT FOUND; must reset between marks in batch.
		v_prev_status := NULL;
		SELECT m.status
		INTO v_prev_status
		FROM root.group_attendance_marks m
		WHERE m.session_id = p_session_id AND m.athlete_id = v_athlete_id;

		INSERT INTO root.group_attendance_marks (session_id, athlete_id, status, updated_at)
		VALUES (p_session_id, v_athlete_id, mark.status, now())
		ON CONFLICT ON CONSTRAINT group_attendance_marks_session_athlete_unique
		DO UPDATE SET
			status = EXCLUDED.status,
			updated_at = now()
		RETURNING updated_at INTO v_updated_at;

		RETURN QUERY
		SELECT 'mark'::TEXT, v_athlete_id, mark.status, v_updated_at, NULL::TEXT, NULL::TEXT, NULL::INTEGER;

		FOR v_charge IN
			SELECT *
			FROM root.apply_attendance_charge_v1(
				v_athlete_id,
				p_group_id,
				v_session.occurrence_date,
				p_session_id,
				mark.status,
				v_prev_status
			)
		LOOP
			IF v_charge.warning_code IS NOT NULL AND btrim(v_charge.warning_code) <> '' THEN
				SELECT COALESCE(a.sessions_remaining, 0)::INTEGER
				INTO v_projected
				FROM root.athletes a
				WHERE a.id = v_athlete_id;

				RETURN QUERY
				SELECT
					'warning'::TEXT,
					v_athlete_id,
					NULL::root.attendance_status,
					v_updated_at,
					v_charge.warning_code,
					v_charge.warning_message,
					v_projected;
			END IF;
		END LOOP;

		PERFORM root.sync_athlete_sessions_remaining_v1(v_athlete_id);
	END LOOP;
END;
$$ LANGUAGE plpgsql;