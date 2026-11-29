CREATE TYPE root.group_attendance_summary_row_v1 AS (
	group_id      BIGINT,
	title         CHARACTER VARYING(120),
	member_count  BIGINT,
	present       BIGINT,
	absent        BIGINT,
	sick          BIGINT,
	unmarked      BIGINT
);