DROP FUNCTION IF EXISTS root.get_group_v1(BIGINT);

CREATE OR REPLACE FUNCTION root.get_group_v1(p_id BIGINT)
RETURNS root.group_enriched_v1 AS $$
DECLARE
	found_id BIGINT;
	result root.group_enriched_v1;
BEGIN
	SELECT g.id INTO found_id
	FROM root.groups g
	WHERE g.id = p_id AND g.archived_at IS NULL;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'group not found' USING ERRCODE = 'P0002';
	END IF;

	SELECT
		g.id,
		g.name,
		g.coach_id,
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
		c.last_name,
		c.first_name,
		c.patronymic,
		c.activity_status,
		h.name,
		h.activity_status,
		b.id,
		b.name
	INTO result
	FROM root.groups g
	INNER JOIN root.coaches c ON c.id = g.coach_id
	INNER JOIN root.halls h ON h.id = g.hall_id
	LEFT JOIN root.branches b ON b.id = h.branch_id
	INNER JOIN root.specializations s ON s.id = g.specialization_id
	WHERE g.id = p_id
		AND g.archived_at IS NULL;

	RETURN result;
END;
$$ LANGUAGE plpgsql STABLE;