CREATE TYPE root.schedule_filter_branch_option_v1 AS (
	id bigint,
	name character varying(120)
);

CREATE TYPE root.schedule_filter_hall_option_v1 AS (
	id bigint,
	branch_id bigint,
	name character varying(120),
	subtitle character varying(200),
	branch_name character varying(120)
);

CREATE TYPE root.schedule_filter_coach_option_v1 AS (
	id bigint,
	first_name character varying(100),
	last_name character varying(100),
	patronymic character varying(100)
);

CREATE TYPE root.schedule_filter_group_option_v1 AS (
	id bigint,
	name character varying(120),
	activity_status root.group_activity_status
);

CREATE TYPE root.schedule_filter_options_result_v1 AS (
	branches root.schedule_filter_branch_option_v1[],
	halls root.schedule_filter_hall_option_v1[],
	coaches root.schedule_filter_coach_option_v1[],
	groups root.schedule_filter_group_option_v1[]
);