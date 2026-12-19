CREATE OR REPLACE FUNCTION root.assert_group_coach_v1(p_coach_id BIGINT, p_require_active BOOLEAN)
RETURNS root.coaches AS $$
DECLARE
	found_coach root.coaches;
BEGIN
	SELECT * INTO found_coach
	FROM root.coaches
	WHERE id = p_coach_id;

	IF NOT FOUND OR found_coach.archived_at IS NOT NULL THEN
		RAISE EXCEPTION 'coach not found' USING ERRCODE = 'P0002';
	END IF;

	IF p_require_active AND found_coach.activity_status::text <> 'active' THEN
		RAISE EXCEPTION 'coach must be active' USING ERRCODE = '22023';
	END IF;

	RETURN found_coach;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.assert_group_hall_v1(p_hall_id BIGINT, p_require_active BOOLEAN)
RETURNS root.halls AS $$
DECLARE
	found_hall root.halls;
BEGIN
	SELECT h.* INTO found_hall
	FROM root.halls h
	INNER JOIN root.branches b ON b.id = h.branch_id
	WHERE h.id = p_hall_id
		AND h.archived_at IS NULL
		AND b.archived_at IS NULL;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'hall not found' USING ERRCODE = 'P0002';
	END IF;

	IF p_require_active AND found_hall.activity_status::text <> 'active' THEN
		RAISE EXCEPTION 'hall must be active' USING ERRCODE = '22023';
	END IF;

	RETURN found_hall;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.assert_group_membership_group_v1(p_group_id BIGINT)
RETURNS root.groups AS $$
DECLARE
	found_group root.groups;
BEGIN
	SELECT * INTO found_group
	FROM root.groups
	WHERE id = p_group_id AND archived_at IS NULL;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'group not found' USING ERRCODE = 'P0002';
	END IF;

	RETURN found_group;
END;
$$ LANGUAGE plpgsql STABLE;

DROP FUNCTION IF EXISTS root.create_group_v1(TEXT, BIGINT, BIGINT, BIGINT, TEXT, TEXT);
DROP FUNCTION IF EXISTS root.create_group_v1(TEXT, BIGINT[], BIGINT, BIGINT, TEXT, TEXT);

CREATE OR REPLACE FUNCTION root.create_group_v1(
	p_name TEXT,
	p_coach_ids BIGINT[],
	p_hall_id BIGINT,
	p_specialization_id BIGINT,
	p_age_label TEXT,
	p_note TEXT
)
RETURNS root.groups AS $$
DECLARE
	v_name TEXT;
	v_age_label TEXT;
	v_note TEXT;
	new_group root.groups;
BEGIN
	v_name := btrim(coalesce(p_name, ''));
	IF v_name = '' THEN
		RAISE EXCEPTION 'name is required' USING ERRCODE = '22023';
	END IF;
	IF char_length(v_name) > 120 THEN
		RAISE EXCEPTION 'name value too long' USING ERRCODE = '22023';
	END IF;

	PERFORM root.assert_group_hall_v1(p_hall_id, TRUE);
	PERFORM root.assert_specialization_assignable_v1(p_specialization_id, NULL, TRUE);

	v_age_label := NULLIF(btrim(coalesce(p_age_label, '')), '');
	IF v_age_label IS NOT NULL AND char_length(v_age_label) > 100 THEN
		RAISE EXCEPTION 'age_label value too long' USING ERRCODE = '22023';
	END IF;

	v_note := NULLIF(btrim(coalesce(p_note, '')), '');
	IF v_note IS NOT NULL AND char_length(v_note) > 2000 THEN
		RAISE EXCEPTION 'note value too long' USING ERRCODE = '22023';
	END IF;

	BEGIN
		INSERT INTO root.groups (
			name,
			hall_id,
			specialization_id,
			age_label,
			note,
			activity_status
		)
		VALUES (
			v_name,
			p_hall_id,
			p_specialization_id,
			v_age_label,
			v_note,
			'active'
		)
		RETURNING * INTO new_group;
	EXCEPTION
		WHEN unique_violation THEN
			RAISE EXCEPTION 'group with the same name already exists' USING ERRCODE = '23505';
	END;

	PERFORM root.replace_group_coaches_v1(new_group.id, p_coach_ids);

	RETURN new_group;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.group_schedule_summary_v1(p_group_id BIGINT)
RETURNS TEXT AS $$
DECLARE
	v_parts TEXT[] := ARRAY[]::TEXT[];
	v_rule RECORD;
	v_dow_labels TEXT[] := ARRAY['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'];
	v_dows INTEGER[];
	v_dow SMALLINT;
	v_label_parts TEXT[] := ARRAY[]::TEXT[];
	v_time TEXT;
BEGIN
	FOR v_rule IN
		SELECT r.*
		FROM root.group_schedule_rules r
		WHERE r.group_id = p_group_id
		ORDER BY r.id
	LOOP
		v_time := to_char(v_rule.start_time, 'HH24:MI');
		IF v_rule.recurrence::text = 'once' THEN
			v_parts := array_append(
				v_parts,
				to_char(v_rule.once_date, 'DD.MM.YYYY') || ' · ' || v_time
			);
		ELSIF v_rule.recurrence::text = 'daily' THEN
			v_parts := array_append(v_parts, 'Ежедн. · ' || v_time);
		ELSE
			v_dows := ARRAY(
				SELECT DISTINCT unnest
				FROM unnest(v_rule.days_of_week) AS unnest
				ORDER BY 1
			);
			v_label_parts := ARRAY[]::TEXT[];
			FOREACH v_dow IN ARRAY v_dows
			LOOP
				IF v_dow BETWEEN 1 AND 7 THEN
					v_label_parts := array_append(v_label_parts, v_dow_labels[v_dow]);
				END IF;
			END LOOP;
			v_parts := array_append(
				v_parts,
				array_to_string(v_label_parts, ', ') || ' · ' || v_time
			);
		END IF;
	END LOOP;

	IF array_length(v_parts, 1) IS NULL THEN
		RETURN NULL;
	END IF;

	RETURN array_to_string(v_parts, '; ');
END;
$$ LANGUAGE plpgsql STABLE;