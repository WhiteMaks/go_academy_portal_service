CREATE TYPE root.specialization_activity_status AS ENUM ('active', 'inactive');

CREATE TABLE root.specializations (
	id                  BIGSERIAL       PRIMARY KEY,
	name                VARCHAR(120)    NOT NULL CHECK (btrim(name) <> ''),
	activity_status     root.specialization_activity_status NOT NULL DEFAULT 'active',
	archived_at         TIMESTAMPTZ     NULL,
	created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
	updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX specializations_name_active_uidx
	ON root.specializations (lower(btrim(name)))
	WHERE archived_at IS NULL;

INSERT INTO root.specializations (name) VALUES
	('Кикбоксинг'),
	('Каратэ'),
	('ММА'),
	('ОФП'),
	('Дзюдо');

CREATE TABLE root.coach_specializations (
	coach_id            BIGINT          NOT NULL REFERENCES root.coaches (id) ON DELETE CASCADE,
	specialization_id   BIGINT          NOT NULL REFERENCES root.specializations (id) ON DELETE RESTRICT,
	PRIMARY KEY (coach_id, specialization_id)
);

CREATE INDEX coach_specializations_specialization_id_idx
	ON root.coach_specializations (specialization_id);

DROP TYPE IF EXISTS root.group_enriched_v1 CASCADE;

ALTER TABLE root.coaches
	DROP COLUMN specialization;

ALTER TABLE root.groups
	ADD COLUMN specialization_id BIGINT REFERENCES root.specializations (id) ON DELETE RESTRICT;

UPDATE root.groups
SET specialization_id = (SELECT id FROM root.specializations ORDER BY id LIMIT 1)
WHERE specialization_id IS NULL;

ALTER TABLE root.groups
	ALTER COLUMN specialization_id SET NOT NULL;

ALTER TABLE root.groups
	DROP COLUMN direction;

CREATE INDEX groups_specialization_id_idx
	ON root.groups (specialization_id)
	WHERE archived_at IS NULL;

CREATE TYPE root.coach_enriched_v1 AS (
	id bigint,
	last_name character varying(100),
	first_name character varying(100),
	patronymic character varying(100),
	phone character varying(16),
	note text,
	birth_date date,
	activity_status root.coach_activity_status,
	archived_at timestamptz,
	created_at timestamptz,
	updated_at timestamptz,
	specialization_ids bigint[],
	specialization_names character varying(120)[]
);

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

CREATE TYPE root.specialization_list_item_v1 AS (
	id bigint,
	name character varying(120),
	activity_status root.specialization_activity_status,
	archived_at timestamptz,
	created_at timestamptz,
	updated_at timestamptz,
	groups_count bigint,
	coaches_count bigint
);