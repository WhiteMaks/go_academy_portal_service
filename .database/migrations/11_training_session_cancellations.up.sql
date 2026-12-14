-- EPIC-TSC-001: отмена экземпляров занятия (training_session_cancellations).

CREATE TYPE root.training_session_slot_v1 AS (
	rule_id         BIGINT,
	occurrence_date DATE,
	start_time      TIME
);

CREATE TABLE root.training_session_cancellations (
	id                   BIGSERIAL       PRIMARY KEY,
	group_id             BIGINT          NOT NULL REFERENCES root.groups (id) ON DELETE CASCADE,
	rule_id              BIGINT          NOT NULL REFERENCES root.group_schedule_rules (id) ON DELETE CASCADE,
	occurrence_date      DATE            NOT NULL,
	start_time           TIME            NOT NULL,
	cancelled_at         TIMESTAMPTZ     NOT NULL DEFAULT now(),
	cancelled_by_user_id BIGINT          REFERENCES root.users (id),
	reason               TEXT,
	CONSTRAINT training_session_cancellations_natural_key
		UNIQUE (group_id, rule_id, occurrence_date, start_time)
);

CREATE INDEX training_session_cancellations_group_occurrence_idx
	ON root.training_session_cancellations (group_id, occurrence_date);

CREATE INDEX training_session_cancellations_occurrence_start_idx
	ON root.training_session_cancellations (occurrence_date, start_time);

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
	note                  CHARACTER VARYING(500),
	cancelled             BOOLEAN
);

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
	session_phase    TEXT,
	cancelled        BOOLEAN
);

CREATE TYPE root.group_training_session_row_v1 AS (
	rule_id           BIGINT,
	occurrence_date   DATE,
	start_time        TIME,
	end_time          TIME,
	status            TEXT,
	session_id        BIGINT,
	hall_id           BIGINT,
	hall_name         CHARACTER VARYING(120),
	branch_id         BIGINT,
	branch_name       CHARACTER VARYING(120),
	coach_ids         BIGINT[],
	coach_last_names  CHARACTER VARYING(100)[],
	coach_first_names CHARACTER VARYING(100)[],
	coach_patronymics CHARACTER VARYING(100)[]
);