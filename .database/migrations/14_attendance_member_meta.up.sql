DROP FUNCTION IF EXISTS root.get_attendance_sessions_summary_v1(DATE);
DROP TYPE IF EXISTS root.attendance_session_summary_row_v1;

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

DROP FUNCTION IF EXISTS root.get_group_members_v1(BIGINT);
DROP TYPE IF EXISTS root.group_member_row_v1;

CREATE TYPE root.group_member_row_v1 AS (
	athlete_id       BIGINT,
	last_name        CHARACTER VARYING(100),
	first_name       CHARACTER VARYING(100),
	patronymic       CHARACTER VARYING(100),
	phone            CHARACTER VARYING(16),
	activity_status  root.athlete_activity_status,
	birth_date       DATE,
	member_created_at TIMESTAMPTZ
);