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