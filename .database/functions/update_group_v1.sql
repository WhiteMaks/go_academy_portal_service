DROP FUNCTION IF EXISTS root.update_group_v1(BIGINT, TEXT, BIGINT, BIGINT, TEXT, TEXT, TEXT);
DROP FUNCTION IF EXISTS root.update_group_v1(BIGINT, TEXT, BIGINT[], BIGINT, TEXT, TEXT, TEXT);

CREATE OR REPLACE FUNCTION root.update_group_v1(
	p_id BIGINT,
	p_name TEXT,
	p_coach_ids BIGINT[],
	p_specialization_id BIGINT,
	p_age_label TEXT,
	p_note TEXT,
	p_activity_status TEXT
)
RETURNS root.groups AS $$
DECLARE
	v_name TEXT;
	v_age_label TEXT;
	v_note TEXT;
	v_activity_status TEXT;
	current_group root.groups;
	current_hall root.halls;
	updated_group root.groups;
BEGIN
	SELECT * INTO current_group
	FROM root.groups
	WHERE id = p_id AND archived_at IS NULL
	FOR UPDATE;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'group not found' USING ERRCODE = 'P0002';
	END IF;

	current_hall := root.assert_group_hall_v1(current_group.hall_id, FALSE);
	PERFORM root.assert_specialization_assignable_v1(
		p_specialization_id,
		current_group.specialization_id,
		FALSE
	);

	v_name := btrim(coalesce(p_name, ''));
	IF v_name = '' THEN
		RAISE EXCEPTION 'name is required' USING ERRCODE = '22023';
	END IF;
	IF char_length(v_name) > 120 THEN
		RAISE EXCEPTION 'name value too long' USING ERRCODE = '22023';
	END IF;

	v_age_label := NULLIF(btrim(coalesce(p_age_label, '')), '');
	IF v_age_label IS NOT NULL AND char_length(v_age_label) > 100 THEN
		RAISE EXCEPTION 'age_label value too long' USING ERRCODE = '22023';
	END IF;

	v_note := NULLIF(btrim(coalesce(p_note, '')), '');
	IF v_note IS NOT NULL AND char_length(v_note) > 2000 THEN
		RAISE EXCEPTION 'note value too long' USING ERRCODE = '22023';
	END IF;

	v_activity_status := lower(btrim(coalesce(p_activity_status, '')));
	IF v_activity_status NOT IN ('active', 'inactive') THEN
		RAISE EXCEPTION 'invalid activity_status' USING ERRCODE = '22023';
	END IF;

	IF v_activity_status = 'active' AND current_hall.activity_status::text <> 'active' THEN
		RAISE EXCEPTION 'cannot activate group while hall is inactive' USING ERRCODE = '22023';
	END IF;

	BEGIN
		UPDATE root.groups
		SET
			name = v_name,
			specialization_id = p_specialization_id,
			age_label = v_age_label,
			note = v_note,
			activity_status = v_activity_status::root.group_activity_status,
			updated_at = now()
		WHERE id = p_id
		RETURNING * INTO updated_group;
	EXCEPTION
		WHEN unique_violation THEN
			RAISE EXCEPTION 'group with the same name already exists' USING ERRCODE = '23505';
	END;

	PERFORM root.replace_group_coaches_v1(p_id, p_coach_ids);

	RETURN updated_group;
END;
$$ LANGUAGE plpgsql;