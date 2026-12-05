DROP FUNCTION IF EXISTS root.get_schedule_filter_options_v1(BOOLEAN);

CREATE OR REPLACE FUNCTION root.get_schedule_filter_options_v1(
	p_include_inactive_groups BOOLEAN
)
RETURNS root.schedule_filter_options_result_v1 AS $$
DECLARE
	v_result root.schedule_filter_options_result_v1;
	v_include_inactive BOOLEAN;
BEGIN
	v_include_inactive := coalesce(p_include_inactive_groups, FALSE);

	SELECT coalesce(
		array_agg(
			(b.id, b.name)::root.schedule_filter_branch_option_v1
			ORDER BY b.name, b.id
		),
		ARRAY[]::root.schedule_filter_branch_option_v1[]
	)
	INTO v_result.branches
	FROM root.branches b
	WHERE b.archived_at IS NULL
		AND b.activity_status = 'active';

	SELECT coalesce(
		array_agg(
			(
				h.id,
				h.branch_id,
				h.name,
				h.subtitle,
				br.name
			)::root.schedule_filter_hall_option_v1
			ORDER BY br.name, h.name, h.id
		),
		ARRAY[]::root.schedule_filter_hall_option_v1[]
	)
	INTO v_result.halls
	FROM root.halls h
	INNER JOIN root.branches br ON br.id = h.branch_id
	WHERE h.archived_at IS NULL
		AND br.archived_at IS NULL
		AND h.activity_status = 'active';

	SELECT coalesce(
		array_agg(
			(
				c.id,
				c.first_name,
				c.last_name,
				c.patronymic
			)::root.schedule_filter_coach_option_v1
			ORDER BY c.last_name, c.first_name, c.id
		),
		ARRAY[]::root.schedule_filter_coach_option_v1[]
	)
	INTO v_result.coaches
	FROM root.coaches c
	WHERE c.archived_at IS NULL
		AND c.activity_status = 'active';

	SELECT coalesce(
		array_agg(
			(
				g.id,
				g.name,
				g.activity_status
			)::root.schedule_filter_group_option_v1
			ORDER BY g.name, g.id
		),
		ARRAY[]::root.schedule_filter_group_option_v1[]
	)
	INTO v_result.groups
	FROM root.groups g
	WHERE g.archived_at IS NULL
		AND (
			g.activity_status = 'active'
			OR (v_include_inactive AND g.activity_status = 'inactive')
		);

	RETURN v_result;
END;
$$ LANGUAGE plpgsql STABLE;