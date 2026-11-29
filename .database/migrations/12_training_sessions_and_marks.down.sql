DROP TABLE IF EXISTS root.group_attendance_marks;

CREATE TABLE root.group_attendance_marks (
	id              BIGSERIAL       PRIMARY KEY,
	group_id        BIGINT          NOT NULL REFERENCES root.groups (id) ON DELETE CASCADE,
	athlete_id      BIGINT          NOT NULL REFERENCES root.athletes (id),
	session_date    DATE            NOT NULL,
	status          root.attendance_status NOT NULL,
	created_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
	updated_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
	CONSTRAINT group_attendance_marks_unique UNIQUE (group_id, athlete_id, session_date)
);

CREATE INDEX group_attendance_marks_group_session_date_idx
	ON root.group_attendance_marks (group_id, session_date);

DROP TABLE IF EXISTS root.training_sessions;