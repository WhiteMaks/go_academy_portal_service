CREATE OR REPLACE FUNCTION root.create_specialization_v1(p_name TEXT)
RETURNS root.specializations AS $$
DECLARE
	v_name TEXT;
	new_row root.specializations;
BEGIN
	v_name := btrim(coalesce(p_name, ''));
	IF v_name = '' THEN
		RAISE EXCEPTION 'name is required' USING ERRCODE = '22023';
	END IF;
	IF char_length(v_name) > 120 THEN
		RAISE EXCEPTION 'name value too long' USING ERRCODE = '22023';
	END IF;

	BEGIN
		INSERT INTO root.specializations (name, activity_status)
		VALUES (v_name, 'active')
		RETURNING * INTO new_row;
	EXCEPTION
		WHEN unique_violation THEN
			RAISE EXCEPTION 'specialization with the same name already exists' USING ERRCODE = '23505';
	END;

	RETURN new_row;
END;
$$ LANGUAGE plpgsql;