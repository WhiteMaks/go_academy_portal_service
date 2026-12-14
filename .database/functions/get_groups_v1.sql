DROP FUNCTION IF EXISTS root.groups_search_matches_v1(root.groups, root.coaches, TEXT, TEXT);
DROP FUNCTION IF EXISTS root.groups_search_matches_v1(root.groups, TEXT, TEXT);

CREATE OR REPLACE FUNCTION root.groups_search_matches_v1(
	p_group root.groups,
	p_specialization_name TEXT,
	p_q TEXT
)
RETURNS BOOLEAN AS $$
DECLARE
	v_q TEXT;
BEGIN
	v_q := btrim(coalesce(p_q, ''));
	IF v_q = '' THEN
		RETURN TRUE;
	END IF;

	RETURN
		p_group.name ILIKE '%' || v_q || '%'
		OR (p_specialization_name IS NOT NULL AND p_specialization_name ILIKE '%' || v_q || '%')
		OR (p_group.age_label IS NOT NULL AND p_group.age_label ILIKE '%' || v_q || '%')
		OR EXISTS (
			SELECT 1
			FROM root.group_coaches gc
			INNER JOIN root.coaches c ON c.id = gc.coach_id
			WHERE gc.group_id = p_group.id
				AND concat_ws(
					' ',
					c.last_name,
					c.first_name,
					coalesce(c.patronymic, '')
				) ILIKE '%' || v_q || '%'
		);
END;
$$ LANGUAGE plpgsql IMMUTABLE;

DROP FUNCTION IF EXISTS root.count_groups_v1(TEXT, BIGINT, BIGINT, TEXT);
DROP FUNCTION IF EXISTS root.count_groups_v1(TEXT, BIGINT, BIGINT, BIGINT, TEXT);

CREATE OR REPLACE FUNCTION root.count_groups_v1(
	p_q TEXT,
	p_coach_id BIGINT,
	p_hall_id BIGINT,
	p_specialization_id BIGINT,
	p_activity_status TEXT
)
RETURNS BIGINT AS $$
DECLARE
	v_q TEXT;
	v_activity_status TEXT;
BEGIN
	v_q := NULLIF(btrim(coalesce(p_q, '')), '');
	v_activity_status := NULLIF(lower(btrim(coalesce(p_activity_status, ''))), '');

	IF v_activity_status IS NOT NULL AND v_activity_status NOT IN ('active', 'inactive') THEN
		RAISE EXCEPTION 'invalid activity_status filter' USING ERRCODE = '22023';
	END IF;

	RETURN (
		SELECT count(*)::BIGINT
		FROM root.groups g
		INNER JOIN root.specializations s ON s.id = g.specialization_id
		WHERE g.archived_at IS NULL
			AND root.groups_search_matches_v1(g, s.name, coalesce(v_q, ''))
			AND (
				p_coach_id IS NULL
				OR EXISTS (
					SELECT 1
					FROM root.group_coaches gc
					WHERE gc.group_id = g.id AND gc.coach_id = p_coach_id
				)
			)
			AND (p_hall_id IS NULL OR g.hall_id = p_hall_id)
			AND (p_specialization_id IS NULL OR g.specialization_id = p_specialization_id)
			AND (v_activity_status IS NULL OR g.activity_status::text = v_activity_status)
	);
END;
$$ LANGUAGE plpgsql STABLE;

DROP FUNCTION IF EXISTS root.get_groups_v1(TEXT, BIGINT, BIGINT, TEXT, INTEGER, INTEGER);
DROP FUNCTION IF EXISTS root.get_groups_v1(TEXT, BIGINT, BIGINT, BIGINT, TEXT, INTEGER, INTEGER);
DROP FUNCTION IF EXISTS root.get_groups_v1(TEXT, BIGINT, BIGINT, BIGINT, TEXT, TEXT, INTEGER, INTEGER);

CREATE OR REPLACE FUNCTION root.get_groups_v1(
	p_q TEXT,
	p_coach_id BIGINT,
	p_hall_id BIGINT,
	p_specialization_id BIGINT,
	p_activity_status TEXT,
	p_sort TEXT,
	p_limit INTEGER,
	p_offset INTEGER
)
RETURNS SETOF root.group_enriched_v1 AS $$
DECLARE
	v_q TEXT;
	v_activity_status TEXT;
	v_sort TEXT;
	v_limit INTEGER;
	v_offset INTEGER;
BEGIN
	v_q := NULLIF(btrim(coalesce(p_q, '')), '');
	v_activity_status := NULLIF(lower(btrim(coalesce(p_activity_status, ''))), '');

	IF v_activity_status IS NOT NULL AND v_activity_status NOT IN ('active', 'inactive') THEN
		RAISE EXCEPTION 'invalid activity_status filter' USING ERRCODE = '22023';
	END IF;

	v_sort := lower(btrim(coalesce(p_sort, 'name')));
	IF v_sort NOT IN ('name', 'members_desc') THEN
		RAISE EXCEPTION 'invalid sort' USING ERRCODE = '22023';
	END IF;

	v_limit := coalesce(p_limit, 20);
	IF v_limit <= 0 THEN
		v_limit := 20;
	ELSIF v_limit > 20 THEN
		RAISE EXCEPTION 'invalid limit' USING ERRCODE = '22023';
	END IF;
	v_offset := greatest(coalesce(p_offset, 0), 0);

	RETURN QUERY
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
		COALESCE(agg.coach_ids, ARRAY[]::BIGINT[]),
		COALESCE(agg.coach_last_names, ARRAY[]::VARCHAR(100)[])::VARCHAR(100)[],
		COALESCE(agg.coach_first_names, ARRAY[]::VARCHAR(100)[])::VARCHAR(100)[],
		COALESCE(agg.coach_patronymics, ARRAY[]::VARCHAR(100)[])::VARCHAR(100)[],
		COALESCE(agg.coach_activity_statuses, ARRAY[]::root.coach_activity_status[]),
		h.name,
		h.activity_status,
		b.id,
		b.name
	FROM root.groups g
	INNER JOIN root.halls h ON h.id = g.hall_id
	INNER JOIN root.branches b ON b.id = h.branch_id
	INNER JOIN root.specializations s ON s.id = g.specialization_id
	LEFT JOIN LATERAL root.group_coaches_aggregate_v1(g.id) agg ON TRUE
	WHERE g.archived_at IS NULL
		AND root.groups_search_matches_v1(g, s.name, coalesce(v_q, ''))
		AND (
			p_coach_id IS NULL
			OR EXISTS (
				SELECT 1
				FROM root.group_coaches gc
				WHERE gc.group_id = g.id AND gc.coach_id = p_coach_id
			)
		)
		AND (p_hall_id IS NULL OR g.hall_id = p_hall_id)
		AND (p_specialization_id IS NULL OR g.specialization_id = p_specialization_id)
		AND (v_activity_status IS NULL OR g.activity_status::text = v_activity_status)
	ORDER BY
		(
			CASE
				WHEN v_sort = 'members_desc' THEN (
					SELECT count(*)::BIGINT
					FROM root.group_members gm
					WHERE gm.group_id = g.id
				)
				ELSE NULL
			END
		) DESC NULLS LAST,
		g.name ASC,
		g.id ASC
	LIMIT v_limit
	OFFSET v_offset;
END;
$$ LANGUAGE plpgsql STABLE;