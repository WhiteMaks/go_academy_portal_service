DROP FUNCTION IF EXISTS root.cancel_training_sessions_v1(BIGINT, root.training_session_slot_v1[], BIGINT, TEXT);
DROP FUNCTION IF EXISTS root.restore_training_sessions_v1(BIGINT, root.training_session_slot_v1[]);
DROP FUNCTION IF EXISTS root.list_group_training_sessions_v1(BIGINT, DATE, DATE);
DROP FUNCTION IF EXISTS root.assert_training_session_slot_not_cancelled_v1(BIGINT, BIGINT, DATE, TIME);

CREATE OR REPLACE FUNCTION root.assert_training_session_slot_not_cancelled_v1(
	p_group_id BIGINT,
	p_rule_id BIGINT,
	p_occurrence_date DATE,
	p_start_time TIME
)
RETURNS VOID AS $$
BEGIN
	IF EXISTS (
		SELECT 1
		FROM root.training_session_cancellations c
		WHERE c.group_id = p_group_id
			AND c.rule_id = p_rule_id
			AND c.occurrence_date = p_occurrence_date
			AND c.start_time = p_start_time
	) THEN
		RAISE EXCEPTION 'training session cancelled' USING ERRCODE = '22023';
	END IF;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.cancel_training_sessions_v1(
	p_group_id BIGINT,
	p_slots root.training_session_slot_v1[],
	p_cancelled_by_user_id BIGINT,
	p_reason TEXT
)
RETURNS VOID AS $$
DECLARE
	v_today DATE;
	slot root.training_session_slot_v1;
	v_event root.schedule_event_row_v1;
	v_session_id BIGINT;
	v_mark RECORD;
	v_was_cancelled BOOLEAN;
	v_other_billable BOOLEAN;
BEGIN
	PERFORM root.assert_group_membership_group_v1(p_group_id);

	v_today := (now() AT TIME ZONE 'Europe/Moscow')::date;

	IF p_slots IS NULL OR cardinality(p_slots) = 0 THEN
		RAISE EXCEPTION 'slots are required' USING ERRCODE = '22023';
	END IF;
	IF cardinality(p_slots) > 100 THEN
		RAISE EXCEPTION 'too many slots' USING ERRCODE = '22023';
	END IF;

	FOREACH slot IN ARRAY p_slots LOOP
		IF slot.rule_id IS NULL OR slot.rule_id <= 0 THEN
			RAISE EXCEPTION 'invalid rule_id' USING ERRCODE = '22023';
		END IF;
		IF slot.occurrence_date IS NULL THEN
			RAISE EXCEPTION 'occurrence_date is required' USING ERRCODE = '22023';
		END IF;
		IF slot.start_time IS NULL THEN
			RAISE EXCEPTION 'start_time is required' USING ERRCODE = '22023';
		END IF;

		SELECT ev.*
		INTO v_event
		FROM root.get_schedule_events_v1(
			slot.occurrence_date,
			slot.occurrence_date,
			NULL,
			NULL,
			NULL,
			'active'
		) ev
		WHERE ev.group_id = p_group_id
			AND ev.rule_id = slot.rule_id
			AND ev.start_time = slot.start_time
		LIMIT 1;

		IF NOT FOUND THEN
			RAISE EXCEPTION 'slot not in schedule' USING ERRCODE = '22023';
		END IF;

		IF slot.occurrence_date < v_today THEN
			RAISE EXCEPTION 'past session not allowed' USING ERRCODE = '22023';
		END IF;

		v_was_cancelled := EXISTS (
			SELECT 1
			FROM root.training_session_cancellations c
			WHERE c.group_id = p_group_id
				AND c.rule_id = slot.rule_id
				AND c.occurrence_date = slot.occurrence_date
				AND c.start_time = slot.start_time
		);

		IF NOT v_was_cancelled THEN
			INSERT INTO root.training_session_cancellations (
				group_id,
				rule_id,
				occurrence_date,
				start_time,
				cancelled_by_user_id,
				reason
			)
			VALUES (
				p_group_id,
				slot.rule_id,
				slot.occurrence_date,
				slot.start_time,
				p_cancelled_by_user_id,
				NULLIF(btrim(coalesce(p_reason, '')), '')
			);
		END IF;

		IF v_was_cancelled THEN
			CONTINUE;
		END IF;

		SELECT ts.id
		INTO v_session_id
		FROM root.training_sessions ts
		WHERE ts.group_id = p_group_id
			AND ts.rule_id = slot.rule_id
			AND ts.occurrence_date = slot.occurrence_date
			AND ts.start_time = slot.start_time;

		IF v_session_id IS NULL THEN
			CONTINUE;
		END IF;

		FOR v_mark IN
			SELECT m.athlete_id, m.status
			FROM root.group_attendance_marks m
			WHERE m.session_id = v_session_id
			ORDER BY m.athlete_id
		LOOP
			IF v_mark.status IN ('present'::root.attendance_status, 'absent'::root.attendance_status) THEN
				SELECT EXISTS (
					SELECT 1
					FROM root.group_attendance_marks m2
					INNER JOIN root.training_sessions ts2 ON ts2.id = m2.session_id
					WHERE ts2.group_id = p_group_id
						AND ts2.occurrence_date = slot.occurrence_date
						AND ts2.id <> v_session_id
						AND m2.athlete_id = v_mark.athlete_id
						AND m2.status IN ('present'::root.attendance_status, 'absent'::root.attendance_status)
				)
				INTO v_other_billable;

				IF NOT v_other_billable THEN
					PERFORM root.apply_attendance_charge_v1(
						v_mark.athlete_id,
						p_group_id,
						slot.occurrence_date,
						v_session_id,
						'sick'::root.attendance_status,
						v_mark.status
					);
				END IF;
			END IF;

			DELETE FROM root.group_attendance_marks m
			WHERE m.session_id = v_session_id
				AND m.athlete_id = v_mark.athlete_id;
		END LOOP;
	END LOOP;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.restore_training_sessions_v1(
	p_group_id BIGINT,
	p_slots root.training_session_slot_v1[]
)
RETURNS VOID AS $$
DECLARE
	v_today DATE;
	slot root.training_session_slot_v1;
	v_event root.schedule_event_row_v1;
	v_deleted BIGINT;
BEGIN
	PERFORM root.assert_group_membership_group_v1(p_group_id);

	v_today := (now() AT TIME ZONE 'Europe/Moscow')::date;

	IF p_slots IS NULL OR cardinality(p_slots) = 0 THEN
		RAISE EXCEPTION 'slots are required' USING ERRCODE = '22023';
	END IF;
	IF cardinality(p_slots) > 100 THEN
		RAISE EXCEPTION 'too many slots' USING ERRCODE = '22023';
	END IF;

	FOREACH slot IN ARRAY p_slots LOOP
		IF slot.rule_id IS NULL OR slot.rule_id <= 0 THEN
			RAISE EXCEPTION 'invalid rule_id' USING ERRCODE = '22023';
		END IF;
		IF slot.occurrence_date IS NULL THEN
			RAISE EXCEPTION 'occurrence_date is required' USING ERRCODE = '22023';
		END IF;
		IF slot.start_time IS NULL THEN
			RAISE EXCEPTION 'start_time is required' USING ERRCODE = '22023';
		END IF;

		SELECT ev.*
		INTO v_event
		FROM root.get_schedule_events_v1(
			slot.occurrence_date,
			slot.occurrence_date,
			NULL,
			NULL,
			NULL,
			'active'
		) ev
		WHERE ev.group_id = p_group_id
			AND ev.rule_id = slot.rule_id
			AND ev.start_time = slot.start_time
		LIMIT 1;

		IF NOT FOUND THEN
			RAISE EXCEPTION 'slot not in schedule' USING ERRCODE = '22023';
		END IF;

		IF slot.occurrence_date < v_today THEN
			RAISE EXCEPTION 'past session not allowed' USING ERRCODE = '22023';
		END IF;

		DELETE FROM root.training_session_cancellations c
		WHERE c.group_id = p_group_id
			AND c.rule_id = slot.rule_id
			AND c.occurrence_date = slot.occurrence_date
			AND c.start_time = slot.start_time;

		GET DIAGNOSTICS v_deleted = ROW_COUNT;

		IF v_deleted = 0 THEN
			RAISE EXCEPTION 'session is not cancelled' USING ERRCODE = '22023';
		END IF;
	END LOOP;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.list_group_training_sessions_v1(
	p_group_id BIGINT,
	p_from DATE,
	p_to DATE
)
RETURNS SETOF root.group_training_session_row_v1 AS $$
BEGIN
	PERFORM root.assert_group_membership_group_v1(p_group_id);

	IF p_from IS NULL OR p_to IS NULL THEN
		RAISE EXCEPTION 'from and to are required' USING ERRCODE = '22023';
	END IF;
	IF p_from > p_to THEN
		RAISE EXCEPTION 'invalid date range' USING ERRCODE = '22023';
	END IF;
	IF (p_to - p_from) > 92 THEN
		RAISE EXCEPTION 'date range too large' USING ERRCODE = '22023';
	END IF;

	RETURN QUERY
	SELECT
		ev.rule_id,
		ev.occurrence_date,
		ev.start_time,
		ev.end_time,
		CASE
			WHEN c.group_id IS NOT NULL THEN 'cancelled'
			ELSE 'scheduled'
		END,
		COALESCE(ts.id, 0::BIGINT),
		ev.hall_id,
		ev.hall_name,
		ev.branch_id,
		ev.branch_name,
		ev.coach_ids,
		ev.coach_last_names::character varying(100)[],
		ev.coach_first_names::character varying(100)[],
		ev.coach_patronymics::character varying(100)[]
	FROM root.get_schedule_events_v1(
		p_from,
		p_to,
		NULL,
		NULL,
		NULL,
		'active'
	) ev
	LEFT JOIN root.training_session_cancellations c
		ON c.group_id = ev.group_id
		AND c.rule_id = ev.rule_id
		AND c.occurrence_date = ev.occurrence_date
		AND c.start_time = ev.start_time
	LEFT JOIN root.training_sessions ts
		ON ts.group_id = ev.group_id
		AND ts.rule_id = ev.rule_id
		AND ts.occurrence_date = ev.occurrence_date
		AND ts.start_time = ev.start_time
	WHERE ev.group_id = p_group_id
	ORDER BY ev.occurrence_date, ev.start_time, ev.rule_id;
END;
$$ LANGUAGE plpgsql STABLE;