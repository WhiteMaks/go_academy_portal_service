CREATE OR REPLACE FUNCTION root.normalize_phone_e164_v1(p_phone TEXT)
RETURNS TEXT AS $$
DECLARE
	v_normalized TEXT;
BEGIN
	v_normalized := regexp_replace(btrim(coalesce(p_phone, '')), '[\s\-]', '', 'g');
	IF v_normalized !~ '^\+[1-9]\d{7,14}$' THEN
		RAISE EXCEPTION 'invalid phone format' USING ERRCODE = '22023';
	END IF;
	RETURN v_normalized;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

DROP FUNCTION IF EXISTS root.create_athlete_v1(
	TEXT, TEXT, TEXT, DATE, TEXT, TEXT, TEXT, TEXT, DATE, TEXT, TEXT,
	TEXT, TEXT, TEXT, DATE, TEXT, TEXT
);
DROP FUNCTION IF EXISTS root.create_athlete_v1(
	TEXT, TEXT, TEXT, DATE, TEXT, TEXT, TEXT, TEXT, DATE, TEXT, TEXT,
	TEXT, TEXT, TEXT, DATE, TEXT, TEXT, TEXT, TEXT, TEXT, DATE, TEXT, TEXT
);
DROP FUNCTION IF EXISTS root.create_athlete_v1(
	TEXT, TEXT, TEXT, DATE, TEXT, TEXT, TEXT, TEXT, DATE, TEXT,
	TEXT, TEXT, TEXT, DATE, TEXT, TEXT,
	TEXT, TEXT, TEXT, DATE, TEXT, TEXT, TEXT
);

CREATE OR REPLACE FUNCTION root.create_athlete_v1(
	p_last_name TEXT,
	p_first_name TEXT,
	p_patronymic TEXT,
	p_birth_date DATE,
	p_phone TEXT,
	p_parent_last_name TEXT,
	p_parent_first_name TEXT,
	p_parent_patronymic TEXT,
	p_parent_birth_date DATE,
	p_parent_phone TEXT,
	p_parent2_last_name TEXT,
	p_parent2_first_name TEXT,
	p_parent2_patronymic TEXT,
	p_parent2_birth_date DATE,
	p_parent2_phone TEXT,
	p_note TEXT,
	p_identity_document_kind TEXT,
	p_identity_series TEXT,
	p_identity_number TEXT,
	p_identity_issued_on DATE,
	p_identity_issued_by TEXT,
	p_identity_unit_code TEXT,
	p_kyokushin_qualification_code TEXT
)
RETURNS root.athletes AS $$
DECLARE
	v_last_name TEXT;
	v_first_name TEXT;
	v_patronymic TEXT;
	v_phone TEXT;
	v_parent_last_name TEXT;
	v_parent_first_name TEXT;
	v_parent_patronymic TEXT;
	v_parent_phone TEXT;
	v_parent2_last_name TEXT;
	v_parent2_first_name TEXT;
	v_parent2_patronymic TEXT;
	v_parent2_phone TEXT;
	v_note TEXT;
	v_parent_core_set BOOLEAN;
	v_parent_partial BOOLEAN;
	v_parent2_core_set BOOLEAN;
	v_parent2_partial BOOLEAN;
	v_kyokushin_qualification_code TEXT;
	v_identity_kind TEXT;
	v_identity_series VARCHAR(20);
	v_identity_number VARCHAR(20);
	v_identity_issued_on DATE;
	v_identity_issued_by VARCHAR(500);
	v_identity_unit_code VARCHAR(7);
	new_athlete root.athletes;
BEGIN
	v_last_name := btrim(coalesce(p_last_name, ''));
	v_first_name := btrim(coalesce(p_first_name, ''));
	IF v_last_name = '' OR v_first_name = '' THEN
		RAISE EXCEPTION 'last_name and first_name are required' USING ERRCODE = '22023';
	END IF;
	IF char_length(v_last_name) > 100 OR char_length(v_first_name) > 100 THEN
		RAISE EXCEPTION 'name value too long' USING ERRCODE = '22023';
	END IF;
	IF p_birth_date IS NULL THEN
		RAISE EXCEPTION 'birth_date is required' USING ERRCODE = '22023';
	END IF;
	IF p_birth_date > CURRENT_DATE THEN
		RAISE EXCEPTION 'birth_date cannot be in the future' USING ERRCODE = '22023';
	END IF;

	v_patronymic := NULLIF(btrim(coalesce(p_patronymic, '')), '');
	IF v_patronymic IS NOT NULL AND char_length(v_patronymic) > 100 THEN
		RAISE EXCEPTION 'patronymic value too long' USING ERRCODE = '22023';
	END IF;
	v_phone := CASE
		WHEN p_phone IS NULL OR btrim(p_phone) = '' THEN NULL
		ELSE root.normalize_phone_e164_v1(p_phone)
	END;

	v_parent_last_name := NULLIF(btrim(coalesce(p_parent_last_name, '')), '');
	v_parent_first_name := NULLIF(btrim(coalesce(p_parent_first_name, '')), '');
	v_parent_patronymic := NULLIF(btrim(coalesce(p_parent_patronymic, '')), '');
	v_parent_phone := CASE
		WHEN p_parent_phone IS NULL OR btrim(p_parent_phone) = '' THEN NULL
		ELSE root.normalize_phone_e164_v1(p_parent_phone)
	END;
	v_note := NULLIF(btrim(coalesce(p_note, '')), '');
	IF v_note IS NOT NULL AND char_length(v_note) > 2000 THEN
		RAISE EXCEPTION 'note value too long' USING ERRCODE = '22023';
	END IF;

	IF v_parent_last_name IS NOT NULL AND char_length(v_parent_last_name) > 100 THEN
		RAISE EXCEPTION 'parent_last_name value too long' USING ERRCODE = '22023';
	END IF;
	IF v_parent_first_name IS NOT NULL AND char_length(v_parent_first_name) > 100 THEN
		RAISE EXCEPTION 'parent_first_name value too long' USING ERRCODE = '22023';
	END IF;
	IF v_parent_patronymic IS NOT NULL AND char_length(v_parent_patronymic) > 100 THEN
		RAISE EXCEPTION 'parent_patronymic value too long' USING ERRCODE = '22023';
	END IF;

	v_parent_core_set := (
		v_parent_last_name IS NOT NULL
		AND v_parent_first_name IS NOT NULL
		AND p_parent_birth_date IS NOT NULL
		AND v_parent_phone IS NOT NULL
	);
	v_parent_partial := (
		v_parent_last_name IS NOT NULL
		OR v_parent_first_name IS NOT NULL
		OR v_parent_patronymic IS NOT NULL
		OR p_parent_birth_date IS NOT NULL
		OR v_parent_phone IS NOT NULL
	);
	IF v_parent_partial AND NOT v_parent_core_set THEN
		RAISE EXCEPTION 'fill all parent fields or leave the parent block empty' USING ERRCODE = '22023';
	END IF;
	IF v_parent_core_set AND p_parent_birth_date > CURRENT_DATE THEN
		RAISE EXCEPTION 'parent_birth_date cannot be in the future' USING ERRCODE = '22023';
	END IF;

	v_parent2_last_name := NULLIF(btrim(coalesce(p_parent2_last_name, '')), '');
	v_parent2_first_name := NULLIF(btrim(coalesce(p_parent2_first_name, '')), '');
	v_parent2_patronymic := NULLIF(btrim(coalesce(p_parent2_patronymic, '')), '');
	v_parent2_phone := CASE
		WHEN p_parent2_phone IS NULL OR btrim(p_parent2_phone) = '' THEN NULL
		ELSE root.normalize_phone_e164_v1(p_parent2_phone)
	END;

	IF v_parent2_last_name IS NOT NULL AND char_length(v_parent2_last_name) > 100 THEN
		RAISE EXCEPTION 'parent2_last_name value too long' USING ERRCODE = '22023';
	END IF;
	IF v_parent2_first_name IS NOT NULL AND char_length(v_parent2_first_name) > 100 THEN
		RAISE EXCEPTION 'parent2_first_name value too long' USING ERRCODE = '22023';
	END IF;
	IF v_parent2_patronymic IS NOT NULL AND char_length(v_parent2_patronymic) > 100 THEN
		RAISE EXCEPTION 'parent2_patronymic value too long' USING ERRCODE = '22023';
	END IF;

	v_parent2_core_set := (
		v_parent2_last_name IS NOT NULL
		AND v_parent2_first_name IS NOT NULL
		AND p_parent2_birth_date IS NOT NULL
		AND v_parent2_phone IS NOT NULL
	);
	v_parent2_partial := (
		v_parent2_last_name IS NOT NULL
		OR v_parent2_first_name IS NOT NULL
		OR v_parent2_patronymic IS NOT NULL
		OR p_parent2_birth_date IS NOT NULL
		OR v_parent2_phone IS NOT NULL
	);
	IF v_parent2_partial AND NOT v_parent2_core_set THEN
		RAISE EXCEPTION 'fill all parent fields or leave the parent block empty' USING ERRCODE = '22023';
	END IF;
	IF v_parent2_core_set AND p_parent2_birth_date > CURRENT_DATE THEN
		RAISE EXCEPTION 'parent2_birth_date cannot be in the future' USING ERRCODE = '22023';
	END IF;

	v_kyokushin_qualification_code := NULLIF(btrim(coalesce(p_kyokushin_qualification_code, '')), '');

	SELECT *
	INTO
		v_identity_kind,
		v_identity_series,
		v_identity_number,
		v_identity_issued_on,
		v_identity_issued_by,
		v_identity_unit_code
	FROM root.resolve_athlete_identity_v1(
		p_identity_document_kind,
		p_identity_series,
		p_identity_number,
		p_identity_issued_on,
		p_identity_issued_by,
		p_identity_unit_code,
		p_birth_date
	);

	BEGIN
		INSERT INTO root.athletes (
			last_name,
			first_name,
			patronymic,
			birth_date,
			phone,
			parent_last_name,
			parent_first_name,
			parent_patronymic,
			parent_birth_date,
			parent_phone,
			parent2_last_name,
			parent2_first_name,
			parent2_patronymic,
			parent2_birth_date,
			parent2_phone,
			note,
			identity_document_kind,
			identity_series,
			identity_number,
			identity_issued_on,
			identity_issued_by,
			identity_unit_code,
			kyokushin_qualification_code,
			activity_status
		)
		VALUES (
			v_last_name,
			v_first_name,
			v_patronymic,
			p_birth_date,
			v_phone,
			CASE WHEN v_parent_core_set THEN v_parent_last_name END,
			CASE WHEN v_parent_core_set THEN v_parent_first_name END,
			CASE WHEN v_parent_core_set THEN v_parent_patronymic END,
			CASE WHEN v_parent_core_set THEN p_parent_birth_date END,
			CASE WHEN v_parent_core_set THEN v_parent_phone END,
			CASE WHEN v_parent2_core_set THEN v_parent2_last_name END,
			CASE WHEN v_parent2_core_set THEN v_parent2_first_name END,
			CASE WHEN v_parent2_core_set THEN v_parent2_patronymic END,
			CASE WHEN v_parent2_core_set THEN p_parent2_birth_date END,
			CASE WHEN v_parent2_core_set THEN v_parent2_phone END,
			v_note,
			v_identity_kind,
			v_identity_series,
			v_identity_number,
			v_identity_issued_on,
			v_identity_issued_by,
			v_identity_unit_code,
			v_kyokushin_qualification_code,
			'active'
		)
		RETURNING * INTO new_athlete;
	EXCEPTION
		WHEN unique_violation THEN
			RAISE EXCEPTION 'athlete with the same phone already exists' USING ERRCODE = '23505';
	END;

	RETURN new_athlete;
END;
$$ LANGUAGE plpgsql;