DROP FUNCTION IF EXISTS root.coaches_search_matches_v1(root.coaches, TEXT);

CREATE OR REPLACE FUNCTION root.coaches_search_matches_v1(
	p_row root.coaches,
	p_specialization_names TEXT,
	p_q TEXT
)
RETURNS BOOLEAN AS $$
BEGIN
	RETURN root.person_search_query_matches_v1(
		p_row.last_name,
		p_row.first_name,
		p_row.patronymic,
		p_row.phone,
		p_row.birth_date,
		p_specialization_names,
		p_q
	);
END;
$$ LANGUAGE plpgsql IMMUTABLE;

CREATE OR REPLACE FUNCTION root.count_coaches_v1(p_q TEXT)
RETURNS BIGINT AS $$
DECLARE
	v_q TEXT;
BEGIN
	v_q := NULLIF(btrim(coalesce(p_q, '')), '');
	RETURN (
		SELECT count(*)::BIGINT
		FROM root.coaches c
		LEFT JOIN LATERAL (
			SELECT string_agg(s.name, ', ' ORDER BY s.name) AS names
			FROM root.coach_specializations cs
			INNER JOIN root.specializations s ON s.id = cs.specialization_id
			WHERE cs.coach_id = c.id
		) spec_names ON TRUE
		WHERE c.archived_at IS NULL
			AND root.coaches_search_matches_v1(c, spec_names.names, coalesce(v_q, ''))
	);
END;
$$ LANGUAGE plpgsql STABLE;

DROP FUNCTION IF EXISTS root.get_coaches_v1(TEXT, INTEGER, INTEGER);

CREATE OR REPLACE FUNCTION root.get_coaches_v1(
	p_q TEXT,
	p_limit INTEGER,
	p_offset INTEGER
)
RETURNS SETOF root.coach_list_item_v1 AS $$
DECLARE
	v_q TEXT;
	v_limit INTEGER;
	v_offset INTEGER;
BEGIN
	v_q := NULLIF(btrim(coalesce(p_q, '')), '');
	v_limit := coalesce(p_limit, 20);
	IF v_limit <= 0 THEN
		v_limit := 20;
	ELSIF v_limit > 20 THEN
		RAISE EXCEPTION 'invalid limit' USING ERRCODE = '22023';
	END IF;
	v_offset := greatest(coalesce(p_offset, 0), 0);

	RETURN QUERY
	SELECT
		c.id,
		c.last_name,
		c.first_name,
		c.patronymic,
		c.phone,
		c.note,
		c.birth_date,
		c.activity_status,
		c.archived_at,
		c.created_at,
		c.updated_at,
		COALESCE(agg.specialization_ids, ARRAY[]::BIGINT[]),
		COALESCE(agg.specialization_names, ARRAY[]::VARCHAR(120)[])::VARCHAR(120)[],
		(
			SELECT count(DISTINCT g.id)::BIGINT
			FROM root.group_coaches gc
			INNER JOIN root.groups g ON g.id = gc.group_id AND g.archived_at IS NULL
			WHERE gc.coach_id = c.id
		),
		c.kyokushin_qualification_code
	FROM root.coaches c
	LEFT JOIN LATERAL root.coach_specializations_aggregate_v1(c.id) agg ON TRUE
	LEFT JOIN LATERAL (
		SELECT string_agg(s.name, ', ' ORDER BY s.name) AS names
		FROM root.coach_specializations cs
		INNER JOIN root.specializations s ON s.id = cs.specialization_id
		WHERE cs.coach_id = c.id
	) spec_names ON TRUE
	WHERE c.archived_at IS NULL
		AND root.coaches_search_matches_v1(c, spec_names.names, coalesce(v_q, ''))
	ORDER BY c.last_name, c.first_name, c.id
	LIMIT v_limit
	OFFSET v_offset;
END;
$$ LANGUAGE plpgsql STABLE;