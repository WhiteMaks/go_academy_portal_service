-- EPIC-ALT-001: list athletes с billing summary и фильтр tariff_override.

DROP FUNCTION IF EXISTS root.get_athletes_v1(TEXT, INTEGER, INTEGER);
DROP FUNCTION IF EXISTS root.count_athletes_v1(TEXT);

CREATE TYPE root.athlete_list_row_v1 AS (
	id                           BIGINT,
	last_name                    VARCHAR(100),
	first_name                   VARCHAR(100),
	patronymic                   VARCHAR(100),
	birth_date                   DATE,
	phone                        VARCHAR(16),
	parent_last_name             VARCHAR(100),
	parent_first_name            VARCHAR(100),
	parent_patronymic            VARCHAR(100),
	parent_birth_date            DATE,
	parent_phone                 VARCHAR(16),
	note                         TEXT,
	activity_status              root.athlete_activity_status,
	archived_at                  TIMESTAMPTZ,
	created_at                   TIMESTAMPTZ,
	updated_at                   TIMESTAMPTZ,
	identity_document_kind       TEXT,
	identity_series              VARCHAR(20),
	identity_number              VARCHAR(20),
	identity_issued_on           DATE,
	identity_issued_by           VARCHAR(500),
	identity_unit_code           VARCHAR(7),
	parent2_last_name            VARCHAR(100),
	parent2_first_name           VARCHAR(100),
	parent2_patronymic           VARCHAR(100),
	parent2_birth_date           DATE,
	parent2_phone                VARCHAR(16),
	kyokushin_qualification_code TEXT,
	sessions_remaining           INTEGER,
	billing_mode                 root.billing_mode,
	billing_mode_normalized      root.billing_mode,
	tariff_override              root.tariff_override,
	pricing_group_id             BIGINT,
	pricing_group_name           VARCHAR(120),
	unit_amount_cents            BIGINT,
	amount_label                 TEXT
);