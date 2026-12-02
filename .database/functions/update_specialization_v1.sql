CREATE OR REPLACE FUNCTION root.update_specialization_v1(
	p_id BIGINT,
	p_name TEXT,
	p_activity_status TEXT,
	p_archive BOOLEAN
)
RETURNS root.specializations AS $$
DECLARE
	v_name TEXT;
	v_activity_status TEXT;
	v_archive BOOLEAN;
	current_row root.specializations;
	updated_row root.specializations;
BEGIN
	SELECT * INTO current_row
	FROM root.specializations
	WHERE id = p_id
	FOR UPDATE;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'specialization not found' USING ERRCODE = 'P0002';
	END IF;

	IF current_row.archived_at IS NOT NULL THEN
		RAISE EXCEPTION 'specialization not found' USING ERRCODE = 'P0002';
	END IF;

	v_name := btrim(coalesce(p_name, ''));
	IF v_name = '' THEN
		RAISE EXCEPTION 'name is required' USING ERRCODE = '22023';
	END IF;
	IF char_length(v_name) > 120 THEN
		RAISE EXCEPTION 'name value too long' USING ERRCODE = '22023';
	END IF;

	v_activity_status := lower(btrim(coalesce(p_activity_status, '')));
	IF v_activity_status NOT IN ('active', 'inactive') THEN
		RAISE EXCEPTION 'invalid activity_status' USING ERRCODE = '22023';
	END IF;

	v_archive := COALESCE(p_archive, FALSE);

	BEGIN
		UPDATE root.specializations
		SET
			name = v_name,
			activity_status = v_activity_status::root.specialization_activity_status,
			archived_at = CASE
				WHEN v_archive THEN COALESCE(current_row.archived_at, now())
				ELSE current_row.archived_at
			END,
			updated_at = now()
		WHERE id = p_id
		RETURNING * INTO updated_row;
	EXCEPTION
		WHEN unique_violation THEN
			RAISE EXCEPTION 'specialization with the same name already exists' USING ERRCODE = '23505';
	END;

	RETURN updated_row;
END;
$$ LANGUAGE plpgsql;