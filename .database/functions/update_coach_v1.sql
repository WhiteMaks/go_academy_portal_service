DROP FUNCTION IF EXISTS root.update_coach_v1(BIGINT, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT, TEXT, DATE);
DROP FUNCTION IF EXISTS root.update_coach_v1(BIGINT, TEXT, TEXT, TEXT, TEXT, BIGINT[], TEXT, TEXT, DATE);
DROP FUNCTION IF EXISTS root.update_coach_v1(BIGINT, TEXT, TEXT, TEXT, TEXT, BIGINT[], TEXT, TEXT, DATE, TEXT);

CREATE OR REPLACE FUNCTION root.update_coach_v1(
	p_id BIGINT,
	p_last_name TEXT,
	p_first_name TEXT,
	p_patronymic TEXT,
	p_phone TEXT,
	p_specialization_ids BIGINT[],
	p_note TEXT,
	p_activity_status TEXT,
	p_birth_date DATE,
	p_kyokushin_qualification_code TEXT
)
RETURNS root.coaches AS $$
DECLARE
	v_last_name TEXT;
	v_first_name TEXT;
	v_patronymic TEXT;
	v_phone TEXT;
	v_note TEXT;
	v_activity_status TEXT;
	v_kyokushin_qualification_code TEXT;
	current_coach root.coaches;
	updated_coach root.coaches;
BEGIN
	SELECT * INTO current_coach
	FROM root.coaches
	WHERE id = p_id AND archived_at IS NULL
	FOR UPDATE;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'coach not found' USING ERRCODE = 'P0002';
	END IF;

	v_last_name := btrim(coalesce(p_last_name, ''));
	v_first_name := btrim(coalesce(p_first_name, ''));
	IF v_last_name = '' OR v_first_name = '' THEN
		RAISE EXCEPTION 'last_name and first_name are required' USING ERRCODE = '22023';
	END IF;
	IF char_length(v_last_name) > 100 OR char_length(v_first_name) > 100 THEN
		RAISE EXCEPTION 'name value too long' USING ERRCODE = '22023';
	END IF;

	v_patronymic := NULLIF(btrim(coalesce(p_patronymic, '')), '');
	IF v_patronymic IS NOT NULL AND char_length(v_patronymic) > 100 THEN
		RAISE EXCEPTION 'patronymic value too long' USING ERRCODE = '22023';
	END IF;

	v_phone := root.normalize_phone_e164_v1(p_phone);

	v_note := NULLIF(btrim(coalesce(p_note, '')), '');
	IF v_note IS NOT NULL AND char_length(v_note) > 2000 THEN
		RAISE EXCEPTION 'note value too long' USING ERRCODE = '22023';
	END IF;

	v_activity_status := lower(btrim(coalesce(p_activity_status, '')));
	IF v_activity_status NOT IN ('active', 'inactive') THEN
		RAISE EXCEPTION 'invalid activity_status' USING ERRCODE = '22023';
	END IF;

	IF p_birth_date IS NULL THEN
		RAISE EXCEPTION 'birth_date is required' USING ERRCODE = '22023';
	END IF;
	IF p_birth_date > CURRENT_DATE THEN
		RAISE EXCEPTION 'birth_date cannot be in the future' USING ERRCODE = '22023';
	END IF;

	v_kyokushin_qualification_code := NULLIF(btrim(coalesce(p_kyokushin_qualification_code, '')), '');

	BEGIN
		UPDATE root.coaches
		SET
			last_name = v_last_name,
			first_name = v_first_name,
			patronymic = v_patronymic,
			phone = v_phone,
			note = v_note,
			activity_status = v_activity_status::root.coach_activity_status,
			birth_date = p_birth_date,
			kyokushin_qualification_code = v_kyokushin_qualification_code,
			updated_at = now()
		WHERE id = p_id
		RETURNING * INTO updated_coach;
	EXCEPTION
		WHEN unique_violation THEN
			RAISE EXCEPTION 'coach with the same phone already exists' USING ERRCODE = '23505';
	END;

	PERFORM root.replace_coach_specializations_v1(p_id, p_specialization_ids);

	RETURN updated_coach;
END;
$$ LANGUAGE plpgsql;