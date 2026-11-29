CREATE TABLE root.training_sessions (
	id               BIGSERIAL       PRIMARY KEY,
	group_id         BIGINT          NOT NULL REFERENCES root.groups (id) ON DELETE CASCADE,
	rule_id          BIGINT          NOT NULL REFERENCES root.group_schedule_rules (id) ON DELETE CASCADE,
	occurrence_date  DATE            NOT NULL,
	start_time       TIME            NOT NULL,
	end_time         TIME            NOT NULL,
	created_at       TIMESTAMPTZ     NOT NULL DEFAULT now(),
	CONSTRAINT training_sessions_natural_key UNIQUE (group_id, rule_id, occurrence_date, start_time)
);

CREATE INDEX training_sessions_occurrence_date_idx
	ON root.training_sessions (occurrence_date);

CREATE INDEX training_sessions_group_occurrence_idx
	ON root.training_sessions (group_id, occurrence_date);

DROP TABLE IF EXISTS root.group_attendance_marks;

CREATE TABLE root.group_attendance_marks (
	id              BIGSERIAL       PRIMARY KEY,
	session_id      BIGINT          NOT NULL REFERENCES root.training_sessions (id) ON DELETE CASCADE,
	athlete_id      BIGINT          NOT NULL REFERENCES root.athletes (id),
	status          root.attendance_status NOT NULL,
	created_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
	updated_at      TIMESTAMPTZ     NOT NULL DEFAULT now(),
	CONSTRAINT group_attendance_marks_session_athlete_unique UNIQUE (session_id, athlete_id)
);

CREATE INDEX group_attendance_marks_session_id_idx
	ON root.group_attendance_marks (session_id);