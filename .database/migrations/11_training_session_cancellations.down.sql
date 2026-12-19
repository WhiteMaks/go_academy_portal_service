DROP TYPE IF EXISTS root.group_training_session_row_v1;

DROP TYPE IF EXISTS root.attendance_session_summary_row_v1 CASCADE;

CREATE TYPE root.attendance_session_summary_row_v1 AS (
	session_id       BIGINT,
	group_id         BIGINT,
	title            CHARACTER VARYING(120),
	hall_name        CHARACTER VARYING(120),
	rule_id          BIGINT,
	occurrence_date  DATE,
	start_time       TIME,
	end_time         TIME,
	present          BIGINT,
	absent           BIGINT,
	sick             BIGINT,
	unmarked         BIGINT,
	session_phase    TEXT
);

DROP TYPE IF EXISTS root.schedule_event_row_v1 CASCADE;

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

DROP TABLE IF EXISTS root.training_session_cancellations;

DROP TYPE IF EXISTS root.training_session_slot_v1;