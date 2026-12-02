DROP TYPE IF EXISTS root.specialization_list_item_v1;
DROP TYPE IF EXISTS root.coach_enriched_v1;
DROP TYPE IF EXISTS root.group_enriched_v1 CASCADE;

DROP INDEX IF EXISTS root.groups_specialization_id_idx;

ALTER TABLE root.groups
	ADD COLUMN direction VARCHAR(100) NULL;

ALTER TABLE root.groups
	DROP COLUMN IF EXISTS specialization_id;

ALTER TABLE root.coaches
	ADD COLUMN specialization VARCHAR(200) NOT NULL DEFAULT 'Legacy' CHECK (btrim(specialization) <> '');

ALTER TABLE root.coaches
	ALTER COLUMN specialization DROP DEFAULT;

DROP TABLE IF EXISTS root.coach_specializations;
DROP TABLE IF EXISTS root.specializations;
DROP TYPE IF EXISTS root.specialization_activity_status;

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