DROP FUNCTION IF EXISTS root.get_group_v1(BIGINT);

CREATE OR REPLACE FUNCTION root.get_group_v1(p_id BIGINT)
RETURNS root.group_enriched_v1 AS $$
DECLARE
	found_id BIGINT;
	result root.group_enriched_v1;
	coach_agg RECORD;
BEGIN
	SELECT g.id INTO found_id
	FROM root.groups g
	WHERE g.id = p_id AND g.archived_at IS NULL;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'group not found' USING ERRCODE = 'P0002';
	END IF;

	SELECT * INTO coach_agg
	FROM root.group_coaches_aggregate_v1(p_id);

	SELECT
		g.id,
		g.name,
		g.hall_id,
		g.specialization_id,
		s.name,
		(s.archived_at IS NOT NULL),
		g.age_label,
		g.note,
		g.activity_status,
		g.archived_at,
		g.created_at,
		g.updated_at,
		(
			SELECT count(*)::BIGINT
			FROM root.group_members gm
			WHERE gm.group_id = g.id
		),
		root.group_schedule_summary_v1(g.id),
		COALESCE(coach_agg.coach_ids, ARRAY[]::BIGINT[]),
		COALESCE(coach_agg.coach_last_names, ARRAY[]::VARCHAR(100)[])::VARCHAR(100)[],
		COALESCE(coach_agg.coach_first_names, ARRAY[]::VARCHAR(100)[])::VARCHAR(100)[],
		COALESCE(coach_agg.coach_patronymics, ARRAY[]::VARCHAR(100)[])::VARCHAR(100)[],
		COALESCE(coach_agg.coach_activity_statuses, ARRAY[]::root.coach_activity_status[]),
		h.name,
		h.activity_status,
		b.id,
		b.name
	INTO result
	FROM root.groups g
	INNER JOIN root.halls h ON h.id = g.hall_id
	LEFT JOIN root.branches b ON b.id = h.branch_id
	INNER JOIN root.specializations s ON s.id = g.specialization_id
	WHERE g.id = p_id
		AND g.archived_at IS NULL;

	RETURN result;
END;
$$ LANGUAGE plpgsql STABLE;