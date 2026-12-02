CREATE OR REPLACE FUNCTION root.specializations_search_matches_v1(
	p_row root.specializations,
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

	RETURN p_row.name ILIKE '%' || v_q || '%';
END;
$$ LANGUAGE plpgsql IMMUTABLE;

CREATE OR REPLACE FUNCTION root.count_specializations_v1(
	p_q TEXT,
	p_activity_status TEXT,
	p_include_archived BOOLEAN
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
		FROM root.specializations s
		WHERE root.specializations_search_matches_v1(s, coalesce(v_q, ''))
			AND (
				COALESCE(p_include_archived, FALSE)
				OR s.archived_at IS NULL
			)
			AND (
				v_activity_status IS NULL
				OR (
					s.activity_status::text = v_activity_status
					AND (v_activity_status <> 'active' OR s.archived_at IS NULL)
				)
			)
	);
END;
$$ LANGUAGE plpgsql STABLE;

DROP FUNCTION IF EXISTS root.get_specializations_v1(TEXT, TEXT, BOOLEAN, INTEGER, INTEGER);

CREATE OR REPLACE FUNCTION root.get_specializations_v1(
	p_q TEXT,
	p_activity_status TEXT,
	p_include_archived BOOLEAN,
	p_limit INTEGER,
	p_offset INTEGER
)
RETURNS SETOF root.specialization_list_item_v1 AS $$
DECLARE
	v_q TEXT;
	v_activity_status TEXT;
	v_limit INTEGER;
	v_offset INTEGER;
BEGIN
	v_q := NULLIF(btrim(coalesce(p_q, '')), '');
	v_activity_status := NULLIF(lower(btrim(coalesce(p_activity_status, ''))), '');

	IF v_activity_status IS NOT NULL AND v_activity_status NOT IN ('active', 'inactive') THEN
		RAISE EXCEPTION 'invalid activity_status filter' USING ERRCODE = '22023';
	END IF;

	-- default/max must match Go SpecializationsListDefaultLimit / SpecializationsListMaxLimit (50/200)
	v_limit := coalesce(p_limit, 50);
	IF v_limit <= 0 THEN
		v_limit := 50;
	ELSIF v_limit > 200 THEN
		RAISE EXCEPTION 'invalid limit' USING ERRCODE = '22023';
	END IF;
	v_offset := greatest(coalesce(p_offset, 0), 0);

	RETURN QUERY
	SELECT
		s.id,
		s.name,
		s.activity_status,
		s.archived_at,
		s.created_at,
		s.updated_at,
		(
			SELECT count(*)::BIGINT
			FROM root.groups g
			WHERE g.specialization_id = s.id AND g.archived_at IS NULL
		),
		(
			SELECT count(DISTINCT cs.coach_id)::BIGINT
			FROM root.coach_specializations cs
			INNER JOIN root.coaches c ON c.id = cs.coach_id AND c.archived_at IS NULL
			WHERE cs.specialization_id = s.id
		)
	FROM root.specializations s
	WHERE root.specializations_search_matches_v1(s, coalesce(v_q, ''))
		AND (
			COALESCE(p_include_archived, FALSE)
			OR s.archived_at IS NULL
		)
		AND (
			v_activity_status IS NULL
			OR (
				s.activity_status::text = v_activity_status
				AND (v_activity_status <> 'active' OR s.archived_at IS NULL)
			)
		)
	ORDER BY s.name, s.id
	LIMIT v_limit
	OFFSET v_offset;
END;
$$ LANGUAGE plpgsql STABLE;