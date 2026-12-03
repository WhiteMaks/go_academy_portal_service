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
	groups_count bigint
);

CREATE TYPE root.branch_list_item_v1 AS (
	id bigint,
	name character varying(120),
	address character varying(300),
	note text,
	activity_status root.branch_activity_status,
	archived_at timestamptz,
	created_at timestamptz,
	updated_at timestamptz,
	halls_active bigint,
	halls_total bigint
);

CREATE TYPE root.hall_list_item_v1 AS (
	id bigint,
	branch_id bigint,
	name character varying(120),
	subtitle character varying(200),
	note text,
	activity_status root.hall_activity_status,
	archived_at timestamptz,
	created_at timestamptz,
	updated_at timestamptz,
	groups_count bigint
);