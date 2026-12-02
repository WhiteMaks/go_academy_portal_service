DROP FUNCTION IF EXISTS root.get_coach_v1(BIGINT);

CREATE OR REPLACE FUNCTION root.get_coach_v1(p_id BIGINT)
RETURNS root.coach_enriched_v1 AS $$
DECLARE
	found_coach root.coaches;
	agg RECORD;
	result root.coach_enriched_v1;
BEGIN
	SELECT * INTO found_coach
	FROM root.coaches
	WHERE id = p_id AND archived_at IS NULL;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'coach not found' USING ERRCODE = 'P0002';
	END IF;

	SELECT * INTO agg
	FROM root.coach_specializations_aggregate_v1(p_id);

	result := ROW(
		found_coach.id,
		found_coach.last_name,
		found_coach.first_name,
		found_coach.patronymic,
		found_coach.phone,
		found_coach.note,
		found_coach.birth_date,
		found_coach.activity_status,
		found_coach.archived_at,
		found_coach.created_at,
		found_coach.updated_at,
		COALESCE(agg.specialization_ids, ARRAY[]::BIGINT[]),
		COALESCE(agg.specialization_names, ARRAY[]::VARCHAR(120)[])::VARCHAR(120)[]
	)::root.coach_enriched_v1;

	RETURN result;
END;
$$ LANGUAGE plpgsql STABLE;