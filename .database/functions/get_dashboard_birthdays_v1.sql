DROP FUNCTION IF EXISTS root.get_dashboard_birthdays_v1(DATE, INTEGER);
DROP FUNCTION IF EXISTS root.birthday_occurrence_in_year_v1(DATE, INTEGER);

CREATE OR REPLACE FUNCTION root.birthday_occurrence_in_year_v1(p_birth_date DATE, p_year INTEGER)
RETURNS DATE
LANGUAGE sql
IMMUTABLE
STRICT
AS $$
	SELECT CASE
		WHEN EXTRACT(MONTH FROM p_birth_date) = 2
			AND EXTRACT(DAY FROM p_birth_date) = 29
			AND NOT (
				(p_year % 4 = 0 AND p_year % 100 <> 0)
				OR (p_year % 400 = 0)
			)
			THEN MAKE_DATE(p_year, 2, 28)
		ELSE MAKE_DATE(
			p_year,
			EXTRACT(MONTH FROM p_birth_date)::INTEGER,
			EXTRACT(DAY FROM p_birth_date)::INTEGER
		)
	END;
$$;

CREATE OR REPLACE FUNCTION root.get_dashboard_birthdays_v1(
	p_anchor_date DATE,
	p_window_days INTEGER
)
RETURNS SETOF root.dashboard_birthday_item_v1 AS $$
DECLARE
	v_from_date DATE;
	v_to_date   DATE;
BEGIN
	IF p_anchor_date IS NULL THEN
		RAISE EXCEPTION 'anchor_date is required' USING ERRCODE = '22023';
	END IF;

	IF p_window_days IS NULL OR p_window_days < 1 OR p_window_days > 14 THEN
		RAISE EXCEPTION 'window_days must be between 1 and 14' USING ERRCODE = '22023';
	END IF;

	v_from_date := p_anchor_date - p_window_days;
	v_to_date := p_anchor_date + p_window_days;

	RETURN QUERY
	WITH bounds AS (
		SELECT
			p_anchor_date AS anchor_date,
			v_from_date AS from_date,
			v_to_date AS to_date
	),
	people AS (
		SELECT
			'athlete'::TEXT AS person_kind,
			a.id,
			a.last_name,
			a.first_name,
			a.patronymic,
			a.birth_date
		FROM root.athletes a
		WHERE a.archived_at IS NULL
			AND a.activity_status = 'active'
		UNION ALL
		SELECT
			'coach'::TEXT,
			c.id,
			c.last_name,
			c.first_name,
			c.patronymic,
			c.birth_date
		FROM root.coaches c
		WHERE c.archived_at IS NULL
			AND c.activity_status = 'active'
	),
	with_occurrences AS (
		SELECT
			p.person_kind,
			p.id,
			p.last_name,
			p.first_name,
			p.patronymic,
			p.birth_date,
			root.birthday_occurrence_in_year_v1(p.birth_date, y.y)::DATE AS occurrence_date
		FROM people p
		CROSS JOIN bounds b
		CROSS JOIN generate_series(
			EXTRACT(YEAR FROM b.from_date)::INTEGER,
			EXTRACT(YEAR FROM b.to_date)::INTEGER
		) AS y(y)
	)
	SELECT
		w.person_kind,
		w.id,
		w.last_name,
		w.first_name,
		w.patronymic,
		w.birth_date,
		w.occurrence_date,
		(w.occurrence_date - b.anchor_date)::INTEGER AS day_offset,
		CASE (w.occurrence_date - b.anchor_date)
			WHEN 0 THEN 'today'
			WHEN -1 THEN 'yesterday'
			WHEN 1 THEN 'tomorrow'
			ELSE NULL
		END AS relative_label,
		(
			EXTRACT(YEAR FROM w.occurrence_date)::INTEGER
			- EXTRACT(YEAR FROM w.birth_date)::INTEGER
		)::INTEGER AS turning_age
	FROM with_occurrences w
	CROSS JOIN bounds b
	WHERE w.occurrence_date BETWEEN b.from_date AND b.to_date
	ORDER BY
		w.occurrence_date ASC,
		w.last_name ASC,
		w.first_name ASC,
		w.person_kind ASC,
		w.id ASC;
END;
$$ LANGUAGE plpgsql STABLE;