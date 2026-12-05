CREATE OR REPLACE FUNCTION root.assert_specialization_assignable_v1(
	p_specialization_id BIGINT,
	p_current_id BIGINT,
	p_is_create BOOLEAN
)
RETURNS root.specializations AS $$
DECLARE
	v_spec root.specializations;
BEGIN
	IF p_specialization_id IS NULL OR p_specialization_id <= 0 THEN
		RAISE EXCEPTION 'specialization_id is required' USING ERRCODE = '22023';
	END IF;

	SELECT * INTO v_spec
	FROM root.specializations
	WHERE id = p_specialization_id;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'specialization not found' USING ERRCODE = 'P0002';
	END IF;

	IF p_is_create THEN
		IF v_spec.archived_at IS NOT NULL OR v_spec.activity_status::text <> 'active' THEN
			RAISE EXCEPTION 'specialization is not available' USING ERRCODE = '22023';
		END IF;
		RETURN v_spec;
	END IF;

	IF p_current_id IS NOT NULL AND p_specialization_id = p_current_id THEN
		RETURN v_spec;
	END IF;

	IF v_spec.archived_at IS NOT NULL OR v_spec.activity_status::text <> 'active' THEN
		RAISE EXCEPTION 'specialization is not available' USING ERRCODE = '22023';
	END IF;

	RETURN v_spec;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.replace_coach_specializations_v1(
	p_coach_id BIGINT,
	p_specialization_ids BIGINT[]
)
RETURNS VOID AS $$
DECLARE
	v_ids BIGINT[];
	v_id BIGINT;
	v_spec root.specializations;
BEGIN
	IF p_specialization_ids IS NULL OR cardinality(p_specialization_ids) < 1 THEN
		RAISE EXCEPTION 'specialization_ids is required' USING ERRCODE = '22023';
	END IF;
	IF cardinality(p_specialization_ids) > 20 THEN
		RAISE EXCEPTION 'too many specialization_ids' USING ERRCODE = '22023';
	END IF;

	SELECT array_agg(DISTINCT x ORDER BY x)
	INTO v_ids
	FROM unnest(p_specialization_ids) AS x;

	IF v_ids IS NULL OR cardinality(v_ids) < 1 THEN
		RAISE EXCEPTION 'specialization_ids is required' USING ERRCODE = '22023';
	END IF;
	IF cardinality(v_ids) <> cardinality(p_specialization_ids) THEN
		RAISE EXCEPTION 'specialization_ids must be unique' USING ERRCODE = '22023';
	END IF;

	FOREACH v_id IN ARRAY v_ids
	LOOP
		SELECT * INTO v_spec
		FROM root.specializations
		WHERE id = v_id;

		IF NOT FOUND THEN
			RAISE EXCEPTION 'specialization not found' USING ERRCODE = 'P0002';
		END IF;
		IF v_spec.archived_at IS NOT NULL OR v_spec.activity_status::text <> 'active' THEN
			RAISE EXCEPTION 'specialization is not available' USING ERRCODE = '22023';
		END IF;
	END LOOP;

	DELETE FROM root.coach_specializations
	WHERE coach_id = p_coach_id;

	INSERT INTO root.coach_specializations (coach_id, specialization_id)
	SELECT p_coach_id, unnest(v_ids);
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.coach_specializations_aggregate_v1(p_coach_id BIGINT)
RETURNS TABLE (specialization_ids BIGINT[], specialization_names CHARACTER VARYING(120)[]) AS $$
BEGIN
	RETURN QUERY
	SELECT
		COALESCE(array_agg(s.id ORDER BY s.name, s.id), ARRAY[]::BIGINT[]),
		COALESCE(array_agg(s.name::VARCHAR(120) ORDER BY s.name, s.id), ARRAY[]::VARCHAR(120)[])
	FROM root.coach_specializations cs
	INNER JOIN root.specializations s ON s.id = cs.specialization_id
	WHERE cs.coach_id = p_coach_id;
END;
$$ LANGUAGE plpgsql STABLE;