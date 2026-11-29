CREATE OR REPLACE FUNCTION root.validate_group_schedule_rule_fields_v1(
	p_recurrence TEXT,
	p_once_date DATE,
	p_days_of_week SMALLINT[],
	p_start_time TIME,
	p_end_time TIME,
	p_until_date DATE
)
RETURNS root.group_schedule_recurrence AS $$
DECLARE
	v_recurrence TEXT;
	v_recurrence_enum root.group_schedule_recurrence;
	v_dow SMALLINT;
	v_reference_date DATE;
BEGIN
	v_recurrence := lower(btrim(coalesce(p_recurrence, '')));
	IF v_recurrence NOT IN ('once', 'daily', 'weekly') THEN
		RAISE EXCEPTION 'invalid recurrence' USING ERRCODE = '22023';
	END IF;
	v_recurrence_enum := v_recurrence::root.group_schedule_recurrence;

	IF p_start_time IS NULL OR p_end_time IS NULL THEN
		RAISE EXCEPTION 'start_time and end_time are required' USING ERRCODE = '22023';
	END IF;
	IF p_end_time <= p_start_time THEN
		RAISE EXCEPTION 'end_time must be after start_time' USING ERRCODE = '22023';
	END IF;

	IF v_recurrence = 'once' THEN
		IF p_once_date IS NULL THEN
			RAISE EXCEPTION 'once_date is required for once recurrence' USING ERRCODE = '22023';
		END IF;
		IF p_days_of_week IS NOT NULL AND cardinality(p_days_of_week) > 0 THEN
			RAISE EXCEPTION 'days_of_week must be empty for once recurrence' USING ERRCODE = '22023';
		END IF;
		v_reference_date := p_once_date;
	ELSIF v_recurrence = 'daily' THEN
		IF p_once_date IS NOT NULL THEN
			RAISE EXCEPTION 'once_date must be empty for daily recurrence' USING ERRCODE = '22023';
		END IF;
		IF p_days_of_week IS NOT NULL AND cardinality(p_days_of_week) > 0 THEN
			RAISE EXCEPTION 'days_of_week must be empty for daily recurrence' USING ERRCODE = '22023';
		END IF;
		v_reference_date := CURRENT_DATE;
	ELSE
		IF p_once_date IS NOT NULL THEN
			RAISE EXCEPTION 'once_date must be empty for weekly recurrence' USING ERRCODE = '22023';
		END IF;
		IF p_days_of_week IS NULL OR cardinality(p_days_of_week) < 1 THEN
			RAISE EXCEPTION 'days_of_week is required for weekly recurrence' USING ERRCODE = '22023';
		END IF;
		FOREACH v_dow IN ARRAY p_days_of_week
		LOOP
			IF v_dow IS NULL OR v_dow < 1 OR v_dow > 7 THEN
				RAISE EXCEPTION 'invalid day of week' USING ERRCODE = '22023';
			END IF;
		END LOOP;
		v_reference_date := CURRENT_DATE;
	END IF;

	IF p_until_date IS NOT NULL AND p_until_date < v_reference_date THEN
		RAISE EXCEPTION 'until_date must be on or after schedule start' USING ERRCODE = '22023';
	END IF;

	RETURN v_recurrence_enum;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.create_group_schedule_rule_v1(
	p_group_id BIGINT,
	p_recurrence TEXT,
	p_once_date DATE,
	p_days_of_week SMALLINT[],
	p_start_time TIME,
	p_end_time TIME,
	p_until_date DATE,
	p_note TEXT
)
RETURNS root.group_schedule_rules AS $$
DECLARE
	v_note TEXT;
	v_recurrence_enum root.group_schedule_recurrence;
	new_rule root.group_schedule_rules;
BEGIN
	PERFORM root.assert_group_membership_group_v1(p_group_id);

	v_recurrence_enum := root.validate_group_schedule_rule_fields_v1(
		p_recurrence,
		p_once_date,
		p_days_of_week,
		p_start_time,
		p_end_time,
		p_until_date
	);

	v_note := NULLIF(btrim(coalesce(p_note, '')), '');
	IF v_note IS NOT NULL AND char_length(v_note) > 500 THEN
		RAISE EXCEPTION 'note value too long' USING ERRCODE = '22023';
	END IF;

	INSERT INTO root.group_schedule_rules (
		group_id,
		recurrence,
		once_date,
		days_of_week,
		start_time,
		end_time,
		until_date,
		note
	)
	VALUES (
		p_group_id,
		v_recurrence_enum,
		p_once_date,
		p_days_of_week,
		p_start_time,
		p_end_time,
		p_until_date,
		v_note
	)
	RETURNING * INTO new_rule;

	RETURN new_rule;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.get_group_schedule_rules_v1(p_group_id BIGINT)
RETURNS SETOF root.group_schedule_rules AS $$
BEGIN
	PERFORM root.assert_group_membership_group_v1(p_group_id);

	RETURN QUERY
	SELECT r.*
	FROM root.group_schedule_rules r
	WHERE r.group_id = p_group_id
	ORDER BY r.id;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.update_group_schedule_rule_v1(
	p_group_id BIGINT,
	p_rule_id BIGINT,
	p_recurrence TEXT,
	p_once_date DATE,
	p_days_of_week SMALLINT[],
	p_start_time TIME,
	p_end_time TIME,
	p_until_date DATE,
	p_note TEXT
)
RETURNS root.group_schedule_rules AS $$
DECLARE
	v_note TEXT;
	v_recurrence_enum root.group_schedule_recurrence;
	current_rule root.group_schedule_rules;
	updated_rule root.group_schedule_rules;
BEGIN
	PERFORM root.assert_group_membership_group_v1(p_group_id);

	SELECT * INTO current_rule
	FROM root.group_schedule_rules
	WHERE id = p_rule_id AND group_id = p_group_id
	FOR UPDATE;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'schedule rule not found' USING ERRCODE = 'P0002';
	END IF;

	v_recurrence_enum := root.validate_group_schedule_rule_fields_v1(
		p_recurrence,
		p_once_date,
		p_days_of_week,
		p_start_time,
		p_end_time,
		p_until_date
	);

	v_note := NULLIF(btrim(coalesce(p_note, '')), '');
	IF v_note IS NOT NULL AND char_length(v_note) > 500 THEN
		RAISE EXCEPTION 'note value too long' USING ERRCODE = '22023';
	END IF;

	UPDATE root.group_schedule_rules
	SET
		recurrence = v_recurrence_enum,
		once_date = p_once_date,
		days_of_week = p_days_of_week,
		start_time = p_start_time,
		end_time = p_end_time,
		until_date = p_until_date,
		note = v_note,
		updated_at = now()
	WHERE id = p_rule_id AND group_id = p_group_id
	RETURNING * INTO updated_rule;

	RETURN updated_rule;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.delete_group_schedule_rule_v1(p_group_id BIGINT, p_rule_id BIGINT)
RETURNS VOID AS $$
DECLARE
	v_deleted BIGINT;
BEGIN
	PERFORM root.assert_group_membership_group_v1(p_group_id);

	DELETE FROM root.group_schedule_rules
	WHERE id = p_rule_id AND group_id = p_group_id;

	GET DIAGNOSTICS v_deleted = ROW_COUNT;
	IF v_deleted = 0 THEN
		RAISE EXCEPTION 'schedule rule not found' USING ERRCODE = 'P0002';
	END IF;
END;
$$ LANGUAGE plpgsql;