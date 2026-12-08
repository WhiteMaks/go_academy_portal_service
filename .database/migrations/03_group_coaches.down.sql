DROP TYPE IF EXISTS root.schedule_event_row_v1 CASCADE;

DROP TYPE IF EXISTS root.group_enriched_v1 CASCADE;

ALTER TABLE root.groups
	ADD COLUMN coach_id BIGINT REFERENCES root.coaches (id);

UPDATE root.groups g
SET coach_id = (
	SELECT gc.coach_id
	FROM root.group_coaches gc
	WHERE gc.group_id = g.id
	ORDER BY gc.sort_order, gc.coach_id
	LIMIT 1
);

ALTER TABLE root.groups
	ALTER COLUMN coach_id SET NOT NULL;

CREATE INDEX groups_coach_id_idx ON root.groups (coach_id) WHERE archived_at IS NULL;

DROP TABLE IF EXISTS root.group_coaches;

CREATE TYPE root.group_enriched_v1 AS (
	id bigint,
	name character varying(120),
	coach_id bigint,
	hall_id bigint,
	specialization_id bigint,
	specialization_name character varying(120),
	specialization_archived boolean,
	age_label character varying(100),
	note text,
	activity_status root.group_activity_status,
	archived_at timestamptz,
	created_at timestamptz,
	updated_at timestamptz,
	members_count bigint,
	schedule_summary text,
	coach_last_name character varying(100),
	coach_first_name character varying(100),
	coach_patronymic character varying(100),
	coach_activity_status root.coach_activity_status,
	hall_name character varying(120),
	hall_activity_status root.hall_activity_status,
	branch_id bigint,
	branch_name character varying(120)
);

CREATE TYPE root.schedule_event_row_v1 AS (
	occurrence_date       DATE,
	start_time            TIME,
	end_time              TIME,
	group_id              BIGINT,
	group_name            CHARACTER VARYING(120),
	rule_id               BIGINT,
	recurrence            root.group_schedule_recurrence,
	coach_id              BIGINT,
	coach_last_name       CHARACTER VARYING(100),
	coach_first_name      CHARACTER VARYING(100),
	coach_patronymic      CHARACTER VARYING(100),
	hall_id               BIGINT,
	hall_name             CHARACTER VARYING(120),
	branch_id             BIGINT,
	branch_name           CHARACTER VARYING(120),
	note                  CHARACTER VARYING(500)
);