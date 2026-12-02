CREATE OR REPLACE FUNCTION root.athletes_search_matches_v1(p_row root.athletes, p_q TEXT)
RETURNS BOOLEAN AS $$
BEGIN
	RETURN root.person_search_query_matches_v1(
		p_row.last_name,
		p_row.first_name,
		p_row.patronymic,
		p_row.phone,
		p_row.birth_date,
		NULL,
		p_q
	);
END;
$$ LANGUAGE plpgsql IMMUTABLE;

CREATE OR REPLACE FUNCTION root.count_athletes_v1(p_q TEXT)
RETURNS BIGINT AS $$
DECLARE
	v_q TEXT;
BEGIN
	v_q := NULLIF(btrim(coalesce(p_q, '')), '');
	RETURN (
		SELECT count(*)::BIGINT
		FROM root.athletes a
		WHERE a.archived_at IS NULL
			AND root.athletes_search_matches_v1(a, coalesce(v_q, ''))
	);
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.get_athletes_v1(
	p_q TEXT,
	p_limit INTEGER,
	p_offset INTEGER
)
RETURNS SETOF root.athletes AS $$
DECLARE
	v_q TEXT;
	v_limit INTEGER;
	v_offset INTEGER;
BEGIN
	v_q := NULLIF(btrim(coalesce(p_q, '')), '');
	-- default/max must match Go model.ListQueryDefaultLimit / ListQueryMaxLimit (20)
	v_limit := coalesce(p_limit, 20);
	IF v_limit <= 0 THEN
		v_limit := 20;
	ELSIF v_limit > 20 THEN
		RAISE EXCEPTION 'invalid limit' USING ERRCODE = '22023';
	END IF;
	v_offset := greatest(coalesce(p_offset, 0), 0);

	RETURN QUERY
	SELECT a.*
	FROM root.athletes a
	WHERE a.archived_at IS NULL
		AND root.athletes_search_matches_v1(a, coalesce(v_q, ''))
	ORDER BY a.last_name, a.first_name, a.id
	LIMIT v_limit
	OFFSET v_offset;
END;
$$ LANGUAGE plpgsql STABLE;