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
	updated_at                   TIMESTAMPTZ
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