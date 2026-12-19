-- EPIC-HOME-002: дни рождения на главной (root.get_dashboard_birthdays_v1).

CREATE TYPE root.dashboard_birthday_item_v1 AS (
	person_kind      TEXT,
	id               BIGINT,
	last_name        VARCHAR(100),
	first_name       VARCHAR(100),
	patronymic       VARCHAR(100),
	birth_date       DATE,
	occurrence_date  DATE,
	day_offset       INTEGER,
	relative_label   TEXT,
	turning_age      INTEGER
);