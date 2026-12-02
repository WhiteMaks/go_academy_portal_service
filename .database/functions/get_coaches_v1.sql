DROP FUNCTION IF EXISTS root.coaches_search_matches_v1(root.coaches, TEXT);

CREATE OR REPLACE FUNCTION root.coaches_search_matches_v1(
	p_row root.coaches,
	p_specialization_names TEXT,
	p_q TEXT
)
RETURNS BOOLEAN AS $$
DECLARE
	v_q TEXT;
	v_digits_q TEXT;
	v_phone_digits TEXT;
BEGIN
	v_q := btrim(coalesce(p_q, ''));
	IF v_q = '' THEN
		RETURN TRUE;
	END IF;

	v_digits_q := regexp_replace(v_q, '[^\d]', '', 'g');
	v_phone_digits := regexp_replace(p_row.phone, '[^\d]', '', 'g');

	RETURN
		p_row.last_name ILIKE '%' || v_q || '%'
		OR p_row.first_name ILIKE '%' || v_q || '%'
		OR (p_row.patronymic IS NOT NULL AND p_row.patronymic ILIKE '%' || v_q || '%')
		OR (p_specialization_names IS NOT NULL AND p_specialization_names ILIKE '%' || v_q || '%')
		OR (v_digits_q <> '' AND v_phone_digits LIKE '%' || v_digits_q || '%')
		OR to_char(p_row.birth_date, 'DD.MM.YYYY') ILIKE '%' || v_q || '%'
		OR to_char(p_row.birth_date, 'YYYY-MM-DD') ILIKE '%' || v_q || '%'
		OR to_char(p_row.birth_date, 'YYYY') ILIKE '%' || v_q || '%';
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
RETURNS SETOF root.coach_enriched_v1 AS $$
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
		COALESCE(agg.specialization_names, ARRAY[]::VARCHAR(120)[])::VARCHAR(120)[]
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