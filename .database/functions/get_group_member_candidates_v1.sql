DROP FUNCTION IF EXISTS root.get_group_member_candidates_v1(BIGINT, TEXT, INTEGER, INTEGER);
DROP FUNCTION IF EXISTS root.count_group_member_candidates_v1(BIGINT, TEXT);

CREATE OR REPLACE FUNCTION root.count_group_member_candidates_v1(p_group_id BIGINT, p_q TEXT)
RETURNS BIGINT AS $$
DECLARE
	v_q TEXT;
BEGIN
	PERFORM root.assert_group_membership_group_v1(p_group_id);

	v_q := NULLIF(btrim(coalesce(p_q, '')), '');

	RETURN (
		SELECT count(*)::BIGINT
		FROM root.athletes a
		WHERE a.archived_at IS NULL
			AND a.activity_status = 'active'::root.athlete_activity_status
			AND NOT EXISTS (
				SELECT 1
				FROM root.group_members gm
				WHERE gm.group_id = p_group_id
					AND gm.athlete_id = a.id
			)
			AND root.athletes_search_matches_v1(a, coalesce(v_q, ''))
	);
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.get_group_member_candidates_v1(
	p_group_id BIGINT,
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
	PERFORM root.assert_group_membership_group_v1(p_group_id);

	v_q := NULLIF(btrim(coalesce(p_q, '')), '');
	-- default/max must match Go model.AthletesListMaxLimit (20); recent page size default is applied in Go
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
		AND a.activity_status = 'active'::root.athlete_activity_status
		AND NOT EXISTS (
			SELECT 1
			FROM root.group_members gm
			WHERE gm.group_id = p_group_id
				AND gm.athlete_id = a.id
		)
		AND root.athletes_search_matches_v1(a, coalesce(v_q, ''))
	ORDER BY
		CASE WHEN v_q IS NULL THEN a.created_at END DESC NULLS LAST,
		CASE WHEN v_q IS NULL THEN a.id END DESC NULLS LAST,
		CASE WHEN v_q IS NOT NULL THEN a.last_name END ASC NULLS LAST,
		CASE WHEN v_q IS NOT NULL THEN a.first_name END ASC NULLS LAST,
		CASE WHEN v_q IS NOT NULL THEN a.id END ASC NULLS LAST
	LIMIT v_limit
	OFFSET v_offset;
END;
$$ LANGUAGE plpgsql STABLE;