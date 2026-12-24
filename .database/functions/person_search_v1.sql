-- Поиск по ФИО: одно слово — префикс по полям; 2–3 слова — Фамилия Имя (Отчество), без «Иван» внутри «Иванович»/«Иванов» по OR.
CREATE OR REPLACE FUNCTION root.person_search_single_token_matches_v1(
	p_last         TEXT,
	p_first        TEXT,
	p_patronymic   TEXT,
	p_phone        TEXT,
	p_birth_date   DATE,
	p_extra        TEXT,
	p_token        TEXT
)
RETURNS BOOLEAN AS $$
DECLARE
	v_digits_t     TEXT;
	v_phone_digits TEXT;
BEGIN
	v_digits_t := regexp_replace(p_token, '[^\d]', '', 'g');
	v_phone_digits := regexp_replace(coalesce(p_phone, ''), '[^\d]', '', 'g');

	RETURN
		coalesce(p_last, '') ILIKE p_token || '%'
		OR coalesce(p_first, '') ILIKE p_token || '%'
		OR (p_patronymic IS NOT NULL AND p_patronymic ILIKE p_token || '%')
		OR (p_extra IS NOT NULL AND p_extra ILIKE '%' || p_token || '%')
		OR (v_digits_t <> '' AND v_phone_digits LIKE '%' || v_digits_t || '%')
		OR (p_birth_date IS NOT NULL AND to_char(p_birth_date, 'DD.MM.YYYY') ILIKE '%' || p_token || '%')
		OR (p_birth_date IS NOT NULL AND to_char(p_birth_date, 'YYYY-MM-DD') ILIKE '%' || p_token || '%')
		OR (p_birth_date IS NOT NULL AND to_char(p_birth_date, 'YYYY') ILIKE '%' || p_token || '%');
END;
$$ LANGUAGE plpgsql IMMUTABLE;

CREATE OR REPLACE FUNCTION root.person_search_query_matches_v1(
	p_last         TEXT,
	p_first        TEXT,
	p_patronymic   TEXT,
	p_phone        TEXT,
	p_birth_date   DATE,
	p_extra        TEXT,
	p_q            TEXT
)
RETURNS BOOLEAN AS $$
DECLARE
	v_q            TEXT;
	v_fio          TEXT;
	v_tokens       TEXT[];
	v_n            INTEGER;
	t1             TEXT;
	t2             TEXT;
	t3             TEXT;
	v_token        TEXT;
BEGIN
	v_q := btrim(coalesce(p_q, ''));
	IF v_q = '' THEN
		RETURN TRUE;
	END IF;

	SELECT coalesce(array_agg(btrim(t) ORDER BY ord), ARRAY[]::TEXT[])
	INTO v_tokens
	FROM regexp_split_to_table(v_q, '\s+') WITH ORDINALITY AS x(t, ord)
	WHERE btrim(t) <> '';

	v_n := coalesce(array_length(v_tokens, 1), 0);
	IF v_n = 0 THEN
		RETURN TRUE;
	END IF;

	v_fio := concat_ws(' ', btrim(coalesce(p_last, '')), btrim(coalesce(p_first, '')));
	IF p_patronymic IS NOT NULL AND btrim(p_patronymic) <> '' THEN
		v_fio := v_fio || ' ' || btrim(p_patronymic);
	END IF;
	IF v_fio ILIKE '%' || v_q || '%' THEN
		RETURN TRUE;
	END IF;

	IF v_n = 1 THEN
		RETURN root.person_search_single_token_matches_v1(
			p_last, p_first, p_patronymic, p_phone, p_birth_date, p_extra, v_tokens[1]
		);
	END IF;

	IF v_n = 2 THEN
		t1 := v_tokens[1];
		t2 := v_tokens[2];
		IF (
			coalesce(p_last, '') ILIKE t1 || '%' AND coalesce(p_first, '') ILIKE t2 || '%'
		) OR (
			coalesce(p_first, '') ILIKE t1 || '%' AND coalesce(p_last, '') ILIKE t2 || '%'
		) THEN
			RETURN TRUE;
		END IF;
		IF p_extra IS NOT NULL
			AND coalesce(p_last, '') ILIKE t1 || '%'
			AND p_extra ILIKE '%' || t2 || '%' THEN
			RETURN TRUE;
		END IF;
		RETURN FALSE;
	END IF;

	IF v_n = 3 THEN
		t1 := v_tokens[1];
		t2 := v_tokens[2];
		t3 := v_tokens[3];
		IF coalesce(p_last, '') ILIKE t1 || '%'
			AND coalesce(p_first, '') ILIKE t2 || '%'
			AND coalesce(p_patronymic, '') ILIKE t3 || '%' THEN
			RETURN TRUE;
		END IF;
		RETURN FALSE;
	END IF;

	RETURN FALSE;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

DROP FUNCTION IF EXISTS root.athletes_search_matches_v1(root.athletes, TEXT);

CREATE OR REPLACE FUNCTION root.athletes_search_matches_v1(
	p_row root.athletes,
	p_q TEXT
)
RETURNS BOOLEAN AS $$
BEGIN
	RETURN root.person_search_query_matches_v1(
		p_row.last_name,
		p_row.first_name,
		p_row.patronymic,
		p_row.phone,
		p_row.birth_date,
		NULL,
		p_q
	);
END;
$$ LANGUAGE plpgsql IMMUTABLE;