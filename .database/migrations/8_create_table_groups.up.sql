CREATE TYPE root.group_activity_status AS ENUM ('active', 'inactive');

CREATE TYPE root.group_schedule_recurrence AS ENUM ('once', 'daily', 'weekly');

CREATE TYPE root.group_enriched_v1 AS (
	id bigint,
	name character varying(120),
	coach_id bigint,
	hall_id bigint,
	direction character varying(100),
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

CREATE TYPE root.group_member_row_v1 AS (
	athlete_id bigint,
	last_name character varying(100),
	first_name character varying(100),
	patronymic character varying(100),
	phone character varying(16),
	activity_status root.athlete_activity_status,
	member_created_at timestamptz
);

CREATE TABLE root.groups (
	id                  BIGSERIAL       PRIMARY KEY,
	name                VARCHAR(120)    NOT NULL CHECK (btrim(name) <> ''),
	coach_id            BIGINT          NOT NULL REFERENCES root.coaches (id),
	hall_id             BIGINT          NOT NULL REFERENCES root.halls (id),
	direction           VARCHAR(100)    NULL,
	age_label           VARCHAR(100)    NULL,
	note                TEXT            NULL CHECK (note IS NULL OR char_length(note) <= 2000),
	activity_status     root.group_activity_status NOT NULL DEFAULT 'active',
	archived_at         TIMESTAMPTZ     NULL,
	created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
	updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX groups_name_active_uidx
	ON root.groups (lower(btrim(name)))
	WHERE archived_at IS NULL;

CREATE INDEX groups_coach_id_idx ON root.groups (coach_id) WHERE archived_at IS NULL;
CREATE INDEX groups_hall_id_idx ON root.groups (hall_id) WHERE archived_at IS NULL;

CREATE TABLE root.group_members (
	group_id            BIGINT          NOT NULL REFERENCES root.groups (id) ON DELETE CASCADE,
	athlete_id          BIGINT          NOT NULL REFERENCES root.athletes (id),
	created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
	PRIMARY KEY (group_id, athlete_id)
);

CREATE TABLE root.group_schedule_rules (
	id                  BIGSERIAL       PRIMARY KEY,
	group_id            BIGINT          NOT NULL REFERENCES root.groups (id) ON DELETE CASCADE,
	recurrence          root.group_schedule_recurrence NOT NULL,
	once_date           DATE            NULL,
	days_of_week        SMALLINT[]      NULL,
	start_time          TIME            NOT NULL,
	end_time            TIME            NOT NULL,
	until_date          DATE            NULL,
	note                VARCHAR(500)    NULL,
	created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
	updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
	CONSTRAINT group_schedule_rules_time_order_check CHECK (end_time > start_time),
	CONSTRAINT group_schedule_rules_once_date_check CHECK (
		recurrence <> 'once' OR once_date IS NOT NULL
	),
	CONSTRAINT group_schedule_rules_weekly_dow_check CHECK (
		recurrence <> 'weekly'
		OR (
			days_of_week IS NOT NULL
			AND cardinality(days_of_week) >= 1
			AND days_of_week <@ ARRAY[1::SMALLINT, 2::SMALLINT, 3::SMALLINT, 4::SMALLINT, 5::SMALLINT, 6::SMALLINT, 7::SMALLINT]
		)
	),
	CONSTRAINT group_schedule_rules_note_len_check CHECK (
		note IS NULL OR char_length(note) <= 500
	)
);