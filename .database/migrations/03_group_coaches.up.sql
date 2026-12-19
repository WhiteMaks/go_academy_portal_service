CREATE TABLE root.group_coaches (
	group_id            BIGINT          NOT NULL REFERENCES root.groups (id) ON DELETE CASCADE,
	coach_id            BIGINT          NOT NULL REFERENCES root.coaches (id) ON DELETE RESTRICT,
	sort_order          INTEGER         NOT NULL CHECK (sort_order >= 1),
	PRIMARY KEY (group_id, coach_id)
);

CREATE INDEX group_coaches_coach_id_idx ON root.group_coaches (coach_id);

INSERT INTO root.group_coaches (group_id, coach_id, sort_order)
SELECT id, coach_id, 1
FROM root.groups
WHERE coach_id IS NOT NULL;

ALTER TABLE root.groups
	DROP COLUMN coach_id;

DROP INDEX IF EXISTS root.groups_coach_id_idx;

DROP TYPE IF EXISTS root.schedule_event_row_v1 CASCADE;

DROP TYPE IF EXISTS root.group_enriched_v1 CASCADE;

CREATE TYPE root.group_enriched_v1 AS (
	id bigint,
	name character varying(120),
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
	coach_ids bigint[],
	coach_last_names character varying(100)[],
	coach_first_names character varying(100)[],
	coach_patronymics character varying(100)[],
	coach_activity_statuses root.coach_activity_status[],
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
	coach_ids             BIGINT[],
	coach_last_names      CHARACTER VARYING(100)[],
	coach_first_names     CHARACTER VARYING(100)[],
	coach_patronymics     CHARACTER VARYING(100)[],
	hall_id               BIGINT,
	hall_name             CHARACTER VARYING(120),
	branch_id             BIGINT,
	branch_name           CHARACTER VARYING(120),
	note                  CHARACTER VARYING(500)
);