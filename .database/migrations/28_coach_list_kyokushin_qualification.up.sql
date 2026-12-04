DROP FUNCTION IF EXISTS root.get_coaches_v1(TEXT, INTEGER, INTEGER);

DROP TYPE IF EXISTS root.coach_list_item_v1;

CREATE TYPE root.coach_list_item_v1 AS (
	id bigint,
	last_name character varying(100),
	first_name character varying(100),
	patronymic character varying(100),
	phone character varying(16),
	note text,
	birth_date date,
	activity_status root.coach_activity_status,
	archived_at timestamptz,
	created_at timestamptz,
	updated_at timestamptz,
	specialization_ids bigint[],
	specialization_names character varying(120)[],
	groups_count bigint,
	kyokushin_qualification_code text
);