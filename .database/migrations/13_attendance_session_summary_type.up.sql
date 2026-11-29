CREATE TYPE root.attendance_session_summary_row_v1 AS (
	session_id       BIGINT,
	group_id         BIGINT,
	title            CHARACTER VARYING(120),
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

CREATE TYPE root.training_session_row_v1 AS (
	id               BIGINT,
	group_id         BIGINT,
	rule_id          BIGINT,
	occurrence_date  DATE,
	start_time       TIME,
	end_time         TIME
);