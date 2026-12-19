DROP FUNCTION IF EXISTS root.get_schedule_events_v1(DATE, DATE, BIGINT, BIGINT, BIGINT, TEXT);

CREATE OR REPLACE FUNCTION root.get_schedule_events_v1(
	p_from DATE,
	p_to DATE,
	p_branch_id BIGINT,
	p_hall_id BIGINT,
	p_coach_id BIGINT,
	p_activity_status TEXT
)
RETURNS SETOF root.schedule_event_row_v1 AS $$
DECLARE
	v_activity_status TEXT;
BEGIN
	IF p_from IS NULL OR p_to IS NULL THEN
		RAISE EXCEPTION 'from and to are required' USING ERRCODE = '22023';
	END IF;
	IF p_from > p_to THEN
		RAISE EXCEPTION 'invalid date range' USING ERRCODE = '22023';
	END IF;
	IF (p_to - p_from) > 366 THEN
		RAISE EXCEPTION 'date range too large' USING ERRCODE = '22023';
	END IF;

	v_activity_status := NULLIF(lower(btrim(coalesce(p_activity_status, ''))), '');
	IF v_activity_status IS NOT NULL AND v_activity_status NOT IN ('active', 'inactive') THEN
		RAISE EXCEPTION 'invalid activity_status filter' USING ERRCODE = '22023';
	END IF;

	RETURN QUERY
	WITH filtered AS (
		SELECT
			g.id AS group_id,
			g.name AS group_name,
			r.id AS rule_id,
			r.recurrence,
			r.once_date,
			r.days_of_week,
			r.start_time,
			r.end_time,
			r.until_date,
			r.note,
			COALESCE(agg.coach_ids, ARRAY[]::BIGINT[]) AS coach_ids,
			COALESCE(agg.coach_last_names, ARRAY[]::VARCHAR(100)[]) AS coach_last_names,
			COALESCE(agg.coach_first_names, ARRAY[]::VARCHAR(100)[]) AS coach_first_names,
			COALESCE(agg.coach_patronymics, ARRAY[]::VARCHAR(100)[]) AS coach_patronymics,
			h.id AS hall_id,
			h.name AS hall_name,
			b.id AS branch_id,
			b.name AS branch_name
		FROM root.groups g
		INNER JOIN root.group_schedule_rules r ON r.group_id = g.id
		INNER JOIN root.halls h ON h.id = g.hall_id
		INNER JOIN root.branches b ON b.id = h.branch_id
		LEFT JOIN LATERAL root.group_coaches_aggregate_v1(g.id) agg ON TRUE
		WHERE g.archived_at IS NULL
			AND (
				p_coach_id IS NULL
				OR EXISTS (
					SELECT 1
					FROM root.group_coaches gc
					WHERE gc.group_id = g.id AND gc.coach_id = p_coach_id
				)
			)
			AND (p_hall_id IS NULL OR g.hall_id = p_hall_id)
			AND (p_branch_id IS NULL OR b.id = p_branch_id)
			AND (v_activity_status IS NULL OR g.activity_status::text = v_activity_status)
	),
	date_span AS (
		SELECT generate_series(p_from, p_to, '1 day'::interval)::date AS occurrence_date
	),
	expanded AS (
		SELECT
			ds.occurrence_date,
			f.start_time,
			f.end_time,
			f.group_id,
			f.group_name,
			f.rule_id,
			f.recurrence,
			f.coach_ids,
			f.coach_last_names,
			f.coach_first_names,
			f.coach_patronymics,
			f.hall_id,
			f.hall_name,
			f.branch_id,
			f.branch_name,
			f.note
		FROM filtered f
		CROSS JOIN date_span ds
		WHERE f.recurrence = 'weekly'
			AND f.days_of_week IS NOT NULL
			AND extract(isodow FROM ds.occurrence_date)::integer = ANY (f.days_of_week)
			AND (f.until_date IS NULL OR ds.occurrence_date <= f.until_date)

		UNION ALL

		SELECT
			ds.occurrence_date,
			f.start_time,
			f.end_time,
			f.group_id,
			f.group_name,
			f.rule_id,
			f.recurrence,
			f.coach_ids,
			f.coach_last_names,
			f.coach_first_names,
			f.coach_patronymics,
			f.hall_id,
			f.hall_name,
			f.branch_id,
			f.branch_name,
			f.note
		FROM filtered f
		CROSS JOIN date_span ds
		WHERE f.recurrence = 'daily'
			AND (f.until_date IS NULL OR ds.occurrence_date <= f.until_date)

		UNION ALL

		SELECT
			f.once_date AS occurrence_date,
			f.start_time,
			f.end_time,
			f.group_id,
			f.group_name,
			f.rule_id,
			f.recurrence,
			f.coach_ids,
			f.coach_last_names,
			f.coach_first_names,
			f.coach_patronymics,
			f.hall_id,
			f.hall_name,
			f.branch_id,
			f.branch_name,
			f.note
		FROM filtered f
		WHERE f.recurrence = 'once'
			AND f.once_date IS NOT NULL
			AND f.once_date >= p_from
			AND f.once_date <= p_to
			AND (f.until_date IS NULL OR f.once_date <= f.until_date)
	)
	SELECT
		e.occurrence_date,
		e.start_time,
		e.end_time,
		e.group_id,
		e.group_name,
		e.rule_id,
		e.recurrence,
		e.coach_ids,
		e.coach_last_names::character varying(100)[],
		e.coach_first_names::character varying(100)[],
		e.coach_patronymics::character varying(100)[],
		e.hall_id,
		e.hall_name,
		e.branch_id,
		e.branch_name,
		e.note,
		(c.group_id IS NOT NULL)
	FROM expanded e
	LEFT JOIN root.training_session_cancellations c
		ON c.group_id = e.group_id
		AND c.rule_id = e.rule_id
		AND c.occurrence_date = e.occurrence_date
		AND c.start_time = e.start_time
	ORDER BY e.occurrence_date, e.start_time, e.group_id, e.rule_id;
END;
$$ LANGUAGE plpgsql STABLE;