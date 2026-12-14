DROP FUNCTION IF EXISTS root.get_attendance_sessions_summary_v1(DATE);

CREATE OR REPLACE FUNCTION root.get_attendance_sessions_summary_v1(p_occurrence_date DATE)
RETURNS SETOF root.attendance_session_summary_row_v1 AS $$
BEGIN
	IF p_occurrence_date IS NULL THEN
		RAISE EXCEPTION 'occurrence_date is required' USING ERRCODE = '22023';
	END IF;

	INSERT INTO root.training_sessions (
		group_id,
		rule_id,
		occurrence_date,
		start_time,
		end_time
	)
	SELECT
		ev.group_id,
		ev.rule_id,
		ev.occurrence_date,
		ev.start_time,
		ev.end_time
	FROM root.get_schedule_events_v1(
		p_occurrence_date,
		p_occurrence_date,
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
	WHERE c.group_id IS NULL
	ON CONFLICT ON CONSTRAINT training_sessions_natural_key
	DO UPDATE SET
		end_time = EXCLUDED.end_time;

	RETURN QUERY
	SELECT *
	FROM (
	SELECT
		ts.id,
		ts.group_id,
		g.name,
		ev.hall_name,
		ts.rule_id,
		ts.occurrence_date,
		ts.start_time,
		ts.end_time,
		coalesce(st.present_cnt, 0::BIGINT),
		coalesce(st.absent_cnt, 0::BIGINT),
		coalesce(st.sick_cnt, 0::BIGINT),
		mc.members_total
			- coalesce(st.present_cnt, 0::BIGINT)
			- coalesce(st.absent_cnt, 0::BIGINT)
			- coalesce(st.sick_cnt, 0::BIGINT),
		CASE
			WHEN now() >= ((ts.occurrence_date + ts.end_time) AT TIME ZONE 'Europe/Moscow') THEN 'completed'
			WHEN now() >= ((ts.occurrence_date + ts.start_time) AT TIME ZONE 'Europe/Moscow') THEN 'in_progress'
			ELSE 'upcoming'
		END,
		FALSE
	FROM root.training_sessions ts
	INNER JOIN root.groups g ON g.id = ts.group_id
	INNER JOIN root.get_schedule_events_v1(
		p_occurrence_date,
		p_occurrence_date,
		NULL,
		NULL,
		NULL,
		'active'
	) ev
		ON ev.group_id = ts.group_id
		AND ev.rule_id = ts.rule_id
		AND ev.occurrence_date = ts.occurrence_date
		AND ev.start_time = ts.start_time
	LEFT JOIN root.training_session_cancellations c
		ON c.group_id = ts.group_id
		AND c.rule_id = ts.rule_id
		AND c.occurrence_date = ts.occurrence_date
		AND c.start_time = ts.start_time
	CROSS JOIN LATERAL (
		SELECT count(*)::BIGINT AS members_total
		FROM root.group_members gm
		WHERE gm.group_id = ts.group_id
	) mc
	LEFT JOIN LATERAL (
		SELECT
			count(*) FILTER (WHERE m.status = 'present'::root.attendance_status)::BIGINT AS present_cnt,
			count(*) FILTER (WHERE m.status = 'absent'::root.attendance_status)::BIGINT AS absent_cnt,
			count(*) FILTER (WHERE m.status = 'sick'::root.attendance_status)::BIGINT AS sick_cnt
		FROM root.group_attendance_marks m
		INNER JOIN root.group_members gm
			ON gm.group_id = ts.group_id AND gm.athlete_id = m.athlete_id
		WHERE m.session_id = ts.id
	) st ON TRUE
	WHERE ts.occurrence_date = p_occurrence_date
		AND g.archived_at IS NULL
		AND c.group_id IS NULL

	UNION ALL

	SELECT
		ts.id,
		ev.group_id,
		ev.group_name,
		ev.hall_name,
		ev.rule_id,
		ev.occurrence_date,
		ev.start_time,
		ev.end_time,
		0::BIGINT,
		0::BIGINT,
		0::BIGINT,
		0::BIGINT,
		'cancelled',
		TRUE
	FROM root.get_schedule_events_v1(
		p_occurrence_date,
		p_occurrence_date,
		NULL,
		NULL,
		NULL,
		'active'
	) ev
	INNER JOIN root.training_session_cancellations c
		ON c.group_id = ev.group_id
		AND c.rule_id = ev.rule_id
		AND c.occurrence_date = ev.occurrence_date
		AND c.start_time = ev.start_time
	INNER JOIN root.groups g ON g.id = ev.group_id
	LEFT JOIN root.training_sessions ts
		ON ts.group_id = ev.group_id
		AND ts.rule_id = ev.rule_id
		AND ts.occurrence_date = ev.occurrence_date
		AND ts.start_time = ev.start_time
	WHERE g.archived_at IS NULL
	) combined
	ORDER BY 7, 2, 1 NULLS LAST;
END;
$$ LANGUAGE plpgsql;