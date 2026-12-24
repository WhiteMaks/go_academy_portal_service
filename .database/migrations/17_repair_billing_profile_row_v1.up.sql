-- Repair composite types after migration 15 down (DROP TYPE tariff_override CASCADE dropped tariff_override attributes).

DO $migrate$
BEGIN
	IF NOT EXISTS (
		SELECT 1
		FROM pg_attribute a
		INNER JOIN pg_class c ON c.oid = a.attrelid AND c.relkind = 'c'
		INNER JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'root'
		  AND c.relname = 'athlete_billing_profile_row_v1'
		  AND a.attname = 'tariff_override'
		  AND a.attnum > 0
		  AND NOT a.attisdropped
	) THEN
		DROP TYPE IF EXISTS root.athlete_billing_profile_row_v1 CASCADE;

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
	END IF;

	IF NOT EXISTS (
		SELECT 1
		FROM pg_attribute a
		INNER JOIN pg_class c ON c.oid = a.attrelid AND c.relkind = 'c'
		INNER JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'root'
		  AND c.relname = 'athlete_list_row_v1'
		  AND a.attname = 'tariff_override'
		  AND a.attnum > 0
		  AND NOT a.attisdropped
	) THEN
		DROP TYPE IF EXISTS root.athlete_list_row_v1 CASCADE;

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
	END IF;
END;
$migrate$;