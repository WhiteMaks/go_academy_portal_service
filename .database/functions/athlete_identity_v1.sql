CREATE OR REPLACE FUNCTION root.resolve_athlete_identity_v1(
	p_kind TEXT,
	p_series TEXT,
	p_number TEXT,
	p_issued_on DATE,
	p_issued_by TEXT,
	p_unit_code TEXT,
	p_birth_date DATE,
	OUT o_kind TEXT,
	OUT o_series VARCHAR(20),
	OUT o_number VARCHAR(20),
	OUT o_issued_on DATE,
	OUT o_issued_by VARCHAR(500),
	OUT o_unit_code VARCHAR(7)
) AS $$
DECLARE
	v_kind_raw TEXT;
	v_kind TEXT;
	v_series TEXT;
	v_number TEXT;
	v_issued_by TEXT;
	v_unit_code TEXT;
	v_any_set BOOLEAN;
	v_core_set BOOLEAN;
BEGIN
	v_kind_raw := NULLIF(lower(btrim(coalesce(p_kind, ''))), '');
	v_series := NULLIF(btrim(coalesce(p_series, '')), '');
	v_number := NULLIF(btrim(coalesce(p_number, '')), '');
	v_issued_by := NULLIF(btrim(coalesce(p_issued_by, '')), '');
	v_unit_code := NULLIF(btrim(coalesce(p_unit_code, '')), '');

	v_any_set := (
		v_kind_raw IS NOT NULL
		OR v_series IS NOT NULL
		OR v_number IS NOT NULL
		OR p_issued_on IS NOT NULL
		OR v_issued_by IS NOT NULL
		OR v_unit_code IS NOT NULL
	);

	IF NOT v_any_set THEN
		o_kind := NULL;
		o_series := NULL;
		o_number := NULL;
		o_issued_on := NULL;
		o_issued_by := NULL;
		o_unit_code := NULL;
		RETURN;
	END IF;

	IF v_kind_raw IS NULL THEN
		RAISE EXCEPTION 'fill all identity document fields or leave the identity block empty' USING ERRCODE = '22023';
	END IF;

	IF v_kind_raw NOT IN ('passport', 'birth_certificate') THEN
		RAISE EXCEPTION 'invalid identity_document_kind' USING ERRCODE = '22023';
	END IF;
	v_kind := v_kind_raw;

	v_core_set := (
		v_series IS NOT NULL
		AND v_number IS NOT NULL
		AND p_issued_on IS NOT NULL
		AND v_issued_by IS NOT NULL
	);
	IF v_kind = 'passport' THEN
		v_core_set := v_core_set AND v_unit_code IS NOT NULL;
	END IF;
	IF NOT v_core_set THEN
		RAISE EXCEPTION 'fill all identity document fields or leave the identity block empty' USING ERRCODE = '22023';
	END IF;

	IF p_issued_on > CURRENT_DATE THEN
		RAISE EXCEPTION 'identity_issued_on cannot be in the future' USING ERRCODE = '22023';
	END IF;
	IF p_issued_on < p_birth_date THEN
		RAISE EXCEPTION 'identity_issued_on cannot be before birth_date' USING ERRCODE = '22023';
	END IF;

	IF char_length(v_issued_by) > 500 THEN
		RAISE EXCEPTION 'identity_issued_by value too long' USING ERRCODE = '22023';
	END IF;

	IF v_kind = 'passport' THEN
		IF v_series !~ '^\d{4}$' OR v_number !~ '^\d{6}$' THEN
			RAISE EXCEPTION 'invalid passport series or number' USING ERRCODE = '22023';
		END IF;
		IF v_unit_code !~ '^\d{3}-\d{3}$' THEN
			RAISE EXCEPTION 'invalid identity_unit_code' USING ERRCODE = '22023';
		END IF;
	ELSIF v_kind = 'birth_certificate' THEN
		IF v_unit_code IS NOT NULL THEN
			RAISE EXCEPTION 'identity_unit_code must be empty for birth certificate' USING ERRCODE = '22023';
		END IF;
		IF char_length(v_series) > 20 OR v_number !~ '^\d{6}$' THEN
			RAISE EXCEPTION 'invalid birth certificate series or number' USING ERRCODE = '22023';
		END IF;
	END IF;

	o_kind := v_kind;
	o_series := v_series;
	o_number := v_number;
	o_issued_on := p_issued_on;
	o_issued_by := v_issued_by;
	o_unit_code := CASE WHEN v_kind = 'passport' THEN v_unit_code END;
END;
$$ LANGUAGE plpgsql IMMUTABLE;