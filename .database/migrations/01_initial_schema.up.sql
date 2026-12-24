-- Initial schema: squashed DDL from migrations 01–28 (greenfield / full DB reset only).
-- SQL functions: applied after DDL from .database/functions/ (cmd/migration).

-- >>> 01_create_shema_root.up.sql
CREATE SCHEMA root;

-- >>> 02_create_roles.up.sql
CREATE TYPE root.user_role AS ENUM ('admin');

ALTER TYPE root.user_role ADD VALUE 'coach';
ALTER TYPE root.user_role ADD VALUE 'athlete';

-- >>> 03_create_table_users.up.sql
CREATE TABLE root.users (
	id 				bigserial 		PRIMARY KEY,
	username 		VARCHAR(64) 	UNIQUE NOT NULL,
	password 		VARCHAR(255) 	NOT NULL,
	role 			root.user_role 	NOT NULL,
	is_active 		BOOLEAN 		NOT NULL DEFAULT FALSE,
	created_at 		TIMESTAMPTZ 	NOT NULL DEFAULT now(),
	updated_at 		TIMESTAMPTZ 	NOT NULL DEFAULT now()
);

-- >>> 04_create_table_athletes.up.sql
CREATE TYPE root.athlete_activity_status AS ENUM ('active', 'inactive');

CREATE TABLE root.athletes (
	id                  BIGSERIAL       PRIMARY KEY,
	last_name           VARCHAR(100)    NOT NULL CHECK (btrim(last_name) <> ''),
	first_name          VARCHAR(100)    NOT NULL CHECK (btrim(first_name) <> ''),
	patronymic          VARCHAR(100)    NULL,
	birth_date          DATE            NOT NULL,
	phone               VARCHAR(16)     NOT NULL,
	parent_last_name    VARCHAR(100)    NULL,
	parent_first_name   VARCHAR(100)    NULL,
	parent_patronymic   VARCHAR(100)    NULL,
	parent_birth_date   DATE            NULL,
	parent_phone        VARCHAR(16)     NULL,
	note                TEXT            NULL CHECK (note IS NULL OR char_length(note) <= 2000),
	activity_status     root.athlete_activity_status NOT NULL DEFAULT 'active',
	archived_at         TIMESTAMPTZ     NULL,
	created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
	updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
	CONSTRAINT athletes_phone_e164_check CHECK (phone ~ '^\+[1-9]\d{7,14}$'),
	CONSTRAINT athletes_parent_phone_e164_check CHECK (
		parent_phone IS NULL OR parent_phone ~ '^\+[1-9]\d{7,14}$'
	)
);

CREATE UNIQUE INDEX athletes_phone_active_uidx ON root.athletes (phone) WHERE archived_at IS NULL;

-- >>> 05_create_table_coaches.up.sql
CREATE TYPE root.coach_activity_status AS ENUM ('active', 'inactive');

CREATE TABLE root.coaches (
	id                  BIGSERIAL       PRIMARY KEY,
	last_name           VARCHAR(100)    NOT NULL CHECK (btrim(last_name) <> ''),
	first_name          VARCHAR(100)    NOT NULL CHECK (btrim(first_name) <> ''),
	patronymic          VARCHAR(100)    NULL,
	phone               VARCHAR(16)     NOT NULL,
	specialization      VARCHAR(200)    NOT NULL CHECK (btrim(specialization) <> ''),
	note                TEXT            NULL CHECK (note IS NULL OR char_length(note) <= 2000),
	activity_status     root.coach_activity_status NOT NULL DEFAULT 'active',
	archived_at         TIMESTAMPTZ     NULL,
	created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
	updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
	CONSTRAINT coaches_phone_e164_check CHECK (phone ~ '^\+[1-9]\d{7,14}$')
);

CREATE UNIQUE INDEX coaches_phone_active_uidx ON root.coaches (phone) WHERE archived_at IS NULL;

-- >>> 06_coaches_birth_date.up.sql
ALTER TABLE root.coaches
	ADD COLUMN birth_date DATE NOT NULL DEFAULT DATE '1990-01-01';

ALTER TABLE root.coaches
	ALTER COLUMN birth_date DROP DEFAULT;

-- >>> 07_create_table_branches_halls.up.sql
CREATE TYPE root.branch_activity_status AS ENUM ('active', 'inactive');

CREATE TABLE root.branches (
	id                  BIGSERIAL       PRIMARY KEY,
	name                VARCHAR(120)    NOT NULL CHECK (btrim(name) <> ''),
	address             VARCHAR(300)    NOT NULL CHECK (btrim(address) <> ''),
	note                TEXT            NULL CHECK (note IS NULL OR char_length(note) <= 2000),
	activity_status     root.branch_activity_status NOT NULL DEFAULT 'active',
	archived_at         TIMESTAMPTZ     NULL,
	created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
	updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX branches_name_active_uidx
	ON root.branches (lower(btrim(name)))
	WHERE archived_at IS NULL;

CREATE TYPE root.hall_activity_status AS ENUM ('active', 'inactive');

CREATE TABLE root.halls (
	id                  BIGSERIAL       PRIMARY KEY,
	branch_id           BIGINT          NOT NULL REFERENCES root.branches (id),
	name                VARCHAR(120)    NOT NULL CHECK (btrim(name) <> ''),
	subtitle            VARCHAR(200)    NULL,
	note                TEXT            NULL CHECK (note IS NULL OR char_length(note) <= 2000),
	activity_status     root.hall_activity_status NOT NULL DEFAULT 'active',
	archived_at         TIMESTAMPTZ     NULL,
	created_at          TIMESTAMPTZ     NOT NULL DEFAULT now(),
	updated_at          TIMESTAMPTZ     NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX halls_branch_name_active_uidx
	ON root.halls (branch_id, lower(btrim(name)))
	WHERE archived_at IS NULL;

-- >>> 08_create_table_groups.up.sql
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
	days_of_week        INTEGER[]       NULL,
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
			AND days_of_week <@ ARRAY[1, 2, 3, 4, 5, 6, 7]
		)
	),
	CONSTRAINT group_schedule_rules_note_len_check CHECK (
		note IS NULL OR char_length(note) <= 500
	)
);

-- >>> 09_schedule_events_type.up.sql
CREATE TYPE root.schedule_event_row_v1 AS (
	occurrence_date       DATE,
	start_time            TIME,
	end_time              TIME,
	group_id              BIGINT,
	group_name            CHARACTER VARYING(120),
	rule_id               BIGINT,
	recurrence            root.group_schedule_recurrence,
	coach_id              BIGINT,
	coach_last_name       CHARACTER VARYING(100),
	coach_first_name      CHARACTER VARYING(100),
	coach_patronymic      CHARACTER VARYING(100),
	hall_id               BIGINT,
	hall_name             CHARACTER VARYING(120),
	branch_id             BIGINT,
	branch_name           CHARACTER VARYING(120),
	note                  CHARACTER VARYING(500)
);

-- >>> 10_create_table_group_attendance.up.sql
CREATE TYPE root.attendance_status AS ENUM ('present', 'absent', 'sick');

CREATE TYPE root.group_attendance_mark_input_v1 AS (
	athlete_id BIGINT,
	status root.attendance_status
);

CREATE TYPE root.group_attendance_mark_row_v1 AS (
	athlete_id BIGINT,
	status root.attendance_status,
	updated_at TIMESTAMPTZ
);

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

-- >>> 11_group_attendance_summary_type.up.sql
CREATE TYPE root.group_attendance_summary_row_v1 AS (
	group_id      BIGINT,
	title         CHARACTER VARYING(120),
	member_count  BIGINT,
	present       BIGINT,
	absent        BIGINT,
	sick          BIGINT,
	unmarked      BIGINT
);

-- >>> 12_training_sessions_and_marks.up.sql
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

-- >>> 13_attendance_session_summary_type.up.sql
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

-- >>> 14_attendance_member_meta.up.sql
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

-- >>> 15_create_payments_tables.up.sql
-- Payments domain (EPIC-PAY-001): group pricing, billing profiles, periods, ledger, packages.

CREATE TYPE root.billing_mode AS ENUM ('monthly', 'single_session', 'session_package');

CREATE TYPE root.tariff_override AS ENUM ('inherit_group', 'exempt', 'custom', 'multiplier');

CREATE TYPE root.training_access_when_in_debt AS ENUM ('allow', 'deny');

CREATE TYPE root.billing_period_status AS ENUM ('open', 'partial', 'paid', 'overdue');

CREATE TYPE root.payment_method AS ENUM ('cash', 'card', 'transfer');

CREATE TYPE root.payment_kind AS ENUM ('monthly', 'single_session', 'session_package');

CREATE TABLE root.group_pricing (
	group_id                       BIGINT      PRIMARY KEY REFERENCES root.groups (id),
	monthly_default_cents          BIGINT      NOT NULL DEFAULT 0 CHECK (monthly_default_cents >= 0),
	session_default_cents          BIGINT      NOT NULL DEFAULT 0 CHECK (session_default_cents >= 0),
	package_session_default_cents  BIGINT      NULL CHECK (package_session_default_cents IS NULL OR package_session_default_cents >= 0),
	effective_from                 DATE        NOT NULL DEFAULT CURRENT_DATE,
	updated_at                     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE root.athlete_billing_profiles (
	athlete_id                     BIGINT      PRIMARY KEY REFERENCES root.athletes (id),
	billing_mode                   root.billing_mode NOT NULL DEFAULT 'monthly',
	pricing_group_id               BIGINT      NULL REFERENCES root.groups (id),
	tariff_override                root.tariff_override NOT NULL DEFAULT 'inherit_group',
	monthly_amount_cents           BIGINT      NULL CHECK (monthly_amount_cents IS NULL OR monthly_amount_cents >= 0),
	session_amount_cents           BIGINT      NULL CHECK (session_amount_cents IS NULL OR session_amount_cents >= 0),
	is_exempt                      BOOLEAN     NOT NULL DEFAULT false,
	group_price_multiplier         NUMERIC(8, 4) NULL CHECK (group_price_multiplier IS NULL OR group_price_multiplier > 0),
	training_access_when_in_debt   root.training_access_when_in_debt NOT NULL DEFAULT 'allow',
	round_tariff_to_hundreds       BOOLEAN     NOT NULL DEFAULT false,
	created_at                     TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at                     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX athlete_billing_profiles_pricing_group_idx
	ON root.athlete_billing_profiles (pricing_group_id);

CREATE TABLE root.billing_periods (
	id                   BIGSERIAL   PRIMARY KEY,
	athlete_id           BIGINT      NOT NULL REFERENCES root.athletes (id),
	period_start         DATE        NOT NULL,
	period_end           DATE        NOT NULL,
	due_cents            BIGINT      NOT NULL DEFAULT 0 CHECK (due_cents >= 0),
	paid_cents           BIGINT      NOT NULL DEFAULT 0 CHECK (paid_cents >= 0),
	carried_in_debt_cents BIGINT     NOT NULL DEFAULT 0 CHECK (carried_in_debt_cents >= 0),
	status               root.billing_period_status NOT NULL DEFAULT 'open',
	created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
	CONSTRAINT billing_periods_end_after_start CHECK (period_end >= period_start)
);

CREATE INDEX billing_periods_athlete_id_idx ON root.billing_periods (athlete_id, period_start DESC);

CREATE TABLE root.payment_records (
	id             BIGSERIAL   PRIMARY KEY,
	athlete_id     BIGINT      NOT NULL REFERENCES root.athletes (id),
	kind           root.payment_kind NOT NULL,
	amount_cents   BIGINT      NOT NULL CHECK (amount_cents > 0),
	paid_at        DATE        NOT NULL,
	method         root.payment_method NOT NULL,
	months_count   INTEGER     NULL CHECK (months_count IS NULL OR months_count > 0),
	sessions_count INTEGER     NULL CHECK (sessions_count IS NULL OR sessions_count > 0),
	note           TEXT        NULL CHECK (note IS NULL OR char_length(note) <= 2000),
	created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX payment_records_athlete_paid_at_idx ON root.payment_records (athlete_id, paid_at DESC);

CREATE TABLE root.session_packages (
	athlete_id            BIGINT      PRIMARY KEY REFERENCES root.athletes (id),
	sessions_total        INTEGER     NOT NULL CHECK (sessions_total > 0),
	sessions_remaining    INTEGER     NOT NULL CHECK (sessions_remaining >= 0),
	updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
	CONSTRAINT session_packages_remaining_lte_total CHECK (sessions_remaining <= sessions_total)
);

CREATE TABLE root.session_package_deductions (
	id            BIGSERIAL   PRIMARY KEY,
	athlete_id    BIGINT      NOT NULL REFERENCES root.athletes (id),
	group_id      BIGINT      NOT NULL REFERENCES root.groups (id),
	session_date  DATE        NOT NULL,
	created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
	CONSTRAINT session_package_deductions_unique UNIQUE (athlete_id, group_id, session_date)
);

-- Attendance upsert: marks + package warnings in one call (PAY-001 B009).
CREATE TYPE root.group_attendance_upsert_item_v1 AS (
	item_type        TEXT,
	athlete_id       BIGINT,
	status           root.attendance_status,
	updated_at       TIMESTAMPTZ,
	warning_code     TEXT,
	warning_message  TEXT
);

-- Composite rows returned by payments SQL functions.
CREATE TYPE root.group_pricing_row_v1 AS (
	group_id                      BIGINT,
	monthly_default_cents         BIGINT,
	session_default_cents         BIGINT,
	package_session_default_cents BIGINT,
	effective_from                DATE,
	updated_at                    TIMESTAMPTZ
);

CREATE TYPE root.athlete_billing_profile_row_v1 AS (
	athlete_id                   BIGINT,
	billing_mode                 root.billing_mode,
	pricing_group_id             BIGINT,
	tariff_override              root.tariff_override,
	monthly_amount_cents         BIGINT,
	session_amount_cents         BIGINT,
	is_exempt                    BOOLEAN,
	group_price_multiplier       NUMERIC(8, 4),
	training_access_when_in_debt root.training_access_when_in_debt,
	updated_at                   TIMESTAMPTZ,
	round_tariff_to_hundreds     BOOLEAN
);

CREATE TYPE root.payment_record_row_v1 AS (
	id             BIGINT,
	athlete_id     BIGINT,
	kind           root.payment_kind,
	amount_cents   BIGINT,
	paid_at        DATE,
	method         root.payment_method,
	months_count   INTEGER,
	sessions_count INTEGER,
	note           TEXT,
	created_at     TIMESTAMPTZ
);

CREATE TYPE root.payments_overview_row_v1 AS (
	segment                      TEXT,
	athlete_id                   BIGINT,
	last_name                    VARCHAR(100),
	first_name                   VARCHAR(100),
	patronymic                   VARCHAR(100),
	pricing_group_id             BIGINT,
	pricing_group_name           VARCHAR(120),
	billing_mode                 root.billing_mode,
	period_start                 DATE,
	period_end                   DATE,
	due_cents                    BIGINT,
	paid_cents                   BIGINT,
	carried_in_debt_cents        BIGINT,
	period_status                root.billing_period_status,
	sessions_remaining           INTEGER,
	training_access_when_in_debt root.training_access_when_in_debt,
	days_until_period_end        INTEGER
);

-- >>> 16_payment_alerts_v1.up.sql
CREATE TYPE root.athlete_payment_alert_row_v1 AS (
	athlete_id BIGINT,
	code       TEXT,
	label      TEXT,
	detail     TEXT
);

-- >>> 17_specializations_v1.up.sql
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
	('Каратэ'),
	('Кикбоксинг'),
	('ММА'),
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

-- >>> 18_replay_billing_periods.up.sql
-- Superseded by migration 19 (wallet greenfield). Intentionally empty.

-- >>> 19_athlete_wallet_subscriptions.up.sql
-- EPIC-WALLET-001: кошелёк, абонементы; удаление billing_periods / session_packages.

DROP TABLE IF EXISTS root.session_package_deductions CASCADE;
DROP TABLE IF EXISTS root.session_packages CASCADE;
DROP TABLE IF EXISTS root.billing_periods CASCADE;

DROP TYPE IF EXISTS root.billing_period_status CASCADE;

ALTER TYPE root.payment_kind ADD VALUE IF NOT EXISTS 'balance_top_up';

CREATE TYPE root.wallet_ledger_entry_kind AS ENUM (
	'payment_income',
	'balance_top_up',
	'session_debit',
	'session_debit_reversal'
);

CREATE TYPE root.athlete_subscription_type AS ENUM ('monthly', 'session_package');

CREATE TYPE root.athlete_subscription_status AS ENUM ('active', 'expired');

CREATE TYPE root.attendance_charge_coverage AS ENUM ('monthly', 'package', 'balance', 'none');

CREATE TABLE root.athlete_wallets (
	athlete_id     BIGINT      PRIMARY KEY REFERENCES root.athletes (id),
	balance_cents  BIGINT      NOT NULL DEFAULT 0,
	updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE root.wallet_ledger (
	id                   BIGSERIAL   PRIMARY KEY,
	athlete_id           BIGINT      NOT NULL REFERENCES root.athletes (id),
	entry_kind           root.wallet_ledger_entry_kind NOT NULL,
	amount_cents         BIGINT      NOT NULL,
	balance_after_cents  BIGINT      NOT NULL,
	payment_record_id    BIGINT      NULL REFERENCES root.payment_records (id),
	note                 TEXT        NULL CHECK (note IS NULL OR char_length(note) <= 2000),
	created_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX wallet_ledger_athlete_created_idx
	ON root.wallet_ledger (athlete_id, created_at DESC, id DESC);

CREATE TABLE root.athlete_subscriptions (
	id                  BIGSERIAL   PRIMARY KEY,
	athlete_id          BIGINT      NOT NULL REFERENCES root.athletes (id),
	subscription_type   root.athlete_subscription_type NOT NULL,
	status              root.athlete_subscription_status NOT NULL DEFAULT 'active',
	valid_from          DATE        NULL,
	valid_until         DATE        NULL,
	sessions_total      INTEGER     NULL CHECK (sessions_total IS NULL OR sessions_total > 0),
	sessions_remaining  INTEGER     NULL CHECK (sessions_remaining IS NULL OR sessions_remaining >= 0),
	payment_record_id   BIGINT      NULL REFERENCES root.payment_records (id),
	created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
	CONSTRAINT athlete_subscriptions_monthly_dates CHECK (
		subscription_type <> 'monthly'
		OR (valid_from IS NOT NULL AND valid_until IS NOT NULL AND valid_until >= valid_from)
	),
	CONSTRAINT athlete_subscriptions_package_sessions CHECK (
		subscription_type <> 'session_package'
		OR (sessions_total IS NOT NULL AND sessions_remaining IS NOT NULL AND sessions_remaining <= sessions_total)
	)
);

CREATE INDEX athlete_subscriptions_athlete_status_idx
	ON root.athlete_subscriptions (athlete_id, status, valid_until DESC);

CREATE TABLE root.attendance_charges (
	id               BIGSERIAL   PRIMARY KEY,
	athlete_id       BIGINT      NOT NULL REFERENCES root.athletes (id),
	group_id         BIGINT      NOT NULL REFERENCES root.groups (id),
	session_date     DATE        NOT NULL,
	coverage         root.attendance_charge_coverage NOT NULL,
	amount_cents     BIGINT      NOT NULL DEFAULT 0 CHECK (amount_cents >= 0),
	subscription_id  BIGINT      NULL REFERENCES root.athlete_subscriptions (id),
	ledger_entry_id  BIGINT      NULL REFERENCES root.wallet_ledger (id),
	created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
	CONSTRAINT attendance_charges_unique UNIQUE (athlete_id, group_id, session_date)
);

DROP TYPE IF EXISTS root.payments_overview_row_v1 CASCADE;

CREATE TYPE root.payments_overview_row_v1 AS (
	segment                      TEXT,
	athlete_id                   BIGINT,
	last_name                    VARCHAR(100),
	first_name                   VARCHAR(100),
	patronymic                   VARCHAR(100),
	pricing_group_id             BIGINT,
	pricing_group_name           VARCHAR(120),
	billing_mode                 root.billing_mode,
	balance_cents                BIGINT,
	monthly_valid_until          DATE,
	package_sessions_remaining   INTEGER,
	training_access_when_in_debt root.training_access_when_in_debt,
	days_until_monthly_end       INTEGER
);

CREATE TYPE root.wallet_ledger_row_v1 AS (
	id                   BIGINT,
	entry_kind           root.wallet_ledger_entry_kind,
	amount_cents         BIGINT,
	balance_after_cents  BIGINT,
	payment_record_id    BIGINT,
	note                 TEXT,
	created_at           TIMESTAMPTZ
);

CREATE TYPE root.athlete_subscription_row_v1 AS (
	id                  BIGINT,
	subscription_type   root.athlete_subscription_type,
	status              root.athlete_subscription_status,
	valid_from          DATE,
	valid_until         DATE,
	sessions_total      INTEGER,
	sessions_remaining  INTEGER,
	payment_record_id   BIGINT,
	created_at          TIMESTAMPTZ,
	updated_at          TIMESTAMPTZ
);

CREATE TYPE root.athlete_wallet_row_v1 AS (
	athlete_id      BIGINT,
	balance_cents   BIGINT
);

CREATE TYPE root.record_payment_result_v1 AS (
	id                   BIGINT,
	athlete_id           BIGINT,
	kind                 root.payment_kind,
	amount_cents         BIGINT,
	paid_at              DATE,
	method               root.payment_method,
	months_count         INTEGER,
	sessions_count       INTEGER,
	note                 TEXT,
	created_at           TIMESTAMPTZ,
	balance_cents_after  BIGINT,
	subscription_id      BIGINT
);

CREATE TYPE root.attendance_charge_result_v1 AS (
	action          TEXT,
	coverage        root.attendance_charge_coverage,
	warning_code    TEXT,
	warning_message TEXT
);

-- >>> 20_remove_session_package.up.sql
-- Удаление пакетных абонементов: оплата N разовых — только через balance_top_up + sessions_count.

DELETE FROM root.attendance_charges WHERE coverage = 'package';

DELETE FROM root.athlete_subscriptions WHERE subscription_type = 'session_package';

UPDATE root.athlete_billing_profiles
SET billing_mode = 'single_session'::root.billing_mode
WHERE billing_mode = 'session_package'::root.billing_mode;

ALTER TABLE root.group_pricing DROP COLUMN IF EXISTS package_session_default_cents;

DROP FUNCTION IF EXISTS root.set_group_pricing_v1(BIGINT, BIGINT, BIGINT, BIGINT, DATE);
DROP FUNCTION IF EXISTS root.get_group_pricing_v1(BIGINT);
DROP TYPE IF EXISTS root.group_pricing_row_v1 CASCADE;

CREATE TYPE root.group_pricing_row_v1 AS (
	group_id              BIGINT,
	monthly_default_cents BIGINT,
	session_default_cents BIGINT,
	effective_from        DATE,
	updated_at            TIMESTAMPTZ
);

-- >>> 21_normalize_session_package_billing_mode.up.sql
-- Пакетный режим снят с продукта: профили переводим на разовое.
UPDATE root.athlete_billing_profiles
SET billing_mode = 'single_session'::root.billing_mode,
    updated_at = now()
WHERE billing_mode = 'session_package'::root.billing_mode;

-- >>> 22_athlete_identity_documents.up.sql
ALTER TABLE root.athletes
	ADD COLUMN identity_document_kind TEXT NULL,
	ADD COLUMN identity_series VARCHAR(20) NULL,
	ADD COLUMN identity_number VARCHAR(20) NULL,
	ADD COLUMN identity_issued_on DATE NULL,
	ADD COLUMN identity_issued_by VARCHAR(500) NULL,
	ADD COLUMN identity_unit_code VARCHAR(7) NULL;

ALTER TABLE root.athletes
	ADD CONSTRAINT athletes_identity_document_kind_check CHECK (
		identity_document_kind IS NULL
		OR identity_document_kind IN ('passport', 'birth_certificate')
	),
	ADD CONSTRAINT athletes_identity_empty_when_no_kind_check CHECK (
		identity_document_kind IS NOT NULL
		OR (
			identity_series IS NULL
			AND identity_number IS NULL
			AND identity_issued_on IS NULL
			AND identity_issued_by IS NULL
			AND identity_unit_code IS NULL
		)
	),
	ADD CONSTRAINT athletes_identity_required_when_kind_set_check CHECK (
		identity_document_kind IS NULL
		OR (
			identity_series IS NOT NULL AND btrim(identity_series) <> ''
			AND identity_number IS NOT NULL AND btrim(identity_number) <> ''
			AND identity_issued_on IS NOT NULL
			AND identity_issued_by IS NOT NULL AND btrim(identity_issued_by) <> ''
		)
	),
	ADD CONSTRAINT athletes_identity_unit_code_kind_check CHECK (
		(
			identity_document_kind = 'passport'
			AND identity_unit_code IS NOT NULL
			AND identity_unit_code ~ '^\d{3}-\d{3}$'
		)
		OR (
			identity_document_kind = 'birth_certificate'
			AND identity_unit_code IS NULL
		)
		OR identity_document_kind IS NULL
	);

-- >>> 23_list_counts_v1.up.sql
CREATE TYPE root.coach_list_item_v1 AS (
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
	specialization_names character varying(120)[],
	groups_count bigint
);

CREATE TYPE root.branch_list_item_v1 AS (
	id bigint,
	name character varying(120),
	address character varying(300),
	note text,
	activity_status root.branch_activity_status,
	archived_at timestamptz,
	created_at timestamptz,
	updated_at timestamptz,
	halls_active bigint,
	halls_total bigint
);

CREATE TYPE root.hall_list_item_v1 AS (
	id bigint,
	branch_id bigint,
	name character varying(120),
	subtitle character varying(200),
	note text,
	activity_status root.hall_activity_status,
	archived_at timestamptz,
	created_at timestamptz,
	updated_at timestamptz,
	groups_count bigint
);

-- >>> 24_schedule_filter_options_v1.up.sql
CREATE TYPE root.schedule_filter_branch_option_v1 AS (
	id bigint,
	name character varying(120)
);

CREATE TYPE root.schedule_filter_hall_option_v1 AS (
	id bigint,
	branch_id bigint,
	name character varying(120),
	subtitle character varying(200),
	branch_name character varying(120)
);

CREATE TYPE root.schedule_filter_coach_option_v1 AS (
	id bigint,
	first_name character varying(100),
	last_name character varying(100),
	patronymic character varying(100)
);

CREATE TYPE root.schedule_filter_group_option_v1 AS (
	id bigint,
	name character varying(120),
	activity_status root.group_activity_status
);

CREATE TYPE root.schedule_filter_options_result_v1 AS (
	branches root.schedule_filter_branch_option_v1[],
	halls root.schedule_filter_hall_option_v1[],
	coaches root.schedule_filter_coach_option_v1[],
	groups root.schedule_filter_group_option_v1[]
);

-- >>> 25_athlete_second_parent.up.sql
ALTER TABLE root.athletes
	ADD COLUMN parent2_last_name VARCHAR(100) NULL,
	ADD COLUMN parent2_first_name VARCHAR(100) NULL,
	ADD COLUMN parent2_patronymic VARCHAR(100) NULL,
	ADD COLUMN parent2_birth_date DATE NULL,
	ADD COLUMN parent2_phone VARCHAR(16) NULL;

ALTER TABLE root.athletes
	ADD CONSTRAINT athletes_parent2_phone_e164_check CHECK (
		parent2_phone IS NULL OR parent2_phone ~ '^\+[1-9]\d{7,14}$'
	);

-- >>> 26_athlete_kyokushin_qualification.up.sql
ALTER TABLE root.athletes
	ADD COLUMN kyokushin_qualification_code TEXT NULL;

ALTER TABLE root.athletes
	ADD CONSTRAINT athletes_kyokushin_qualification_code_check CHECK (
		kyokushin_qualification_code IS NULL
		OR kyokushin_qualification_code IN (
			'kyu_10', 'kyu_9', 'kyu_8', 'kyu_7', 'kyu_6', 'kyu_5', 'kyu_4', 'kyu_3', 'kyu_2', 'kyu_1',
			'dan_1', 'dan_2', 'dan_3', 'dan_4', 'dan_5', 'dan_6', 'dan_7', 'dan_8', 'dan_9', 'dan_10'
		)
	);

-- >>> 27_coach_kyokushin_qualification.up.sql
ALTER TABLE root.coaches
	ADD COLUMN kyokushin_qualification_code TEXT NULL;

ALTER TABLE root.coaches
	ADD CONSTRAINT coaches_kyokushin_qualification_code_check CHECK (
		kyokushin_qualification_code IS NULL
		OR kyokushin_qualification_code IN (
			'kyu_10', 'kyu_9', 'kyu_8', 'kyu_7', 'kyu_6', 'kyu_5', 'kyu_4', 'kyu_3', 'kyu_2', 'kyu_1',
			'dan_1', 'dan_2', 'dan_3', 'dan_4', 'dan_5', 'dan_6', 'dan_7', 'dan_8', 'dan_9', 'dan_10'
		)
	);

-- >>> 28_coach_list_kyokushin_qualification.up.sql
DROP FUNCTION IF EXISTS root.get_coaches_v1(TEXT, INTEGER, INTEGER);

DROP TYPE IF EXISTS root.coach_list_item_v1;

CREATE TYPE root.coach_list_item_v1 AS (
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
	specialization_names character varying(120)[],
	groups_count bigint,
	kyokushin_qualification_code text
);
