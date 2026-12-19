CREATE OR REPLACE FUNCTION root.replace_group_coaches_v1(
	p_group_id BIGINT,
	p_coach_ids BIGINT[]
)
RETURNS VOID AS $$
DECLARE
	v_id BIGINT;
BEGIN
	IF p_coach_ids IS NULL OR cardinality(p_coach_ids) < 1 THEN
		RAISE EXCEPTION 'coach_ids is required' USING ERRCODE = '22023';
	END IF;

	IF cardinality(p_coach_ids) <> (
		SELECT count(DISTINCT x)::INTEGER
		FROM unnest(p_coach_ids) AS x
	) THEN
		RAISE EXCEPTION 'coach_ids must be unique' USING ERRCODE = '22023';
	END IF;

	FOREACH v_id IN ARRAY p_coach_ids
	LOOP
		PERFORM root.assert_group_coach_v1(v_id, TRUE);
	END LOOP;

	DELETE FROM root.group_coaches
	WHERE group_id = p_group_id;

	INSERT INTO root.group_coaches (group_id, coach_id, sort_order)
	SELECT
		p_group_id,
		x.coach_id,
		x.ordinality::INTEGER
	FROM unnest(p_coach_ids) WITH ORDINALITY AS x(coach_id, ordinality);
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.group_coaches_aggregate_v1(p_group_id BIGINT)
RETURNS TABLE (
	coach_ids BIGINT[],
	coach_last_names CHARACTER VARYING(100)[],
	coach_first_names CHARACTER VARYING(100)[],
	coach_patronymics CHARACTER VARYING(100)[],
	coach_activity_statuses root.coach_activity_status[]
) AS $$
BEGIN
	RETURN QUERY
	SELECT
		COALESCE(array_agg(c.id ORDER BY gc.sort_order), ARRAY[]::BIGINT[]),
		COALESCE(array_agg(c.last_name::VARCHAR(100) ORDER BY gc.sort_order), ARRAY[]::VARCHAR(100)[]),
		COALESCE(array_agg(c.first_name::VARCHAR(100) ORDER BY gc.sort_order), ARRAY[]::VARCHAR(100)[]),
		COALESCE(
			array_agg(COALESCE(c.patronymic, '')::VARCHAR(100) ORDER BY gc.sort_order),
			ARRAY[]::VARCHAR(100)[]
		),
		COALESCE(
			array_agg(c.activity_status ORDER BY gc.sort_order),
			ARRAY[]::root.coach_activity_status[]
		)
	FROM root.group_coaches gc
	INNER JOIN root.coaches c ON c.id = gc.coach_id
	WHERE gc.group_id = p_group_id;
END;
$$ LANGUAGE plpgsql STABLE;