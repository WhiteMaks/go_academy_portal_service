-- Восстановление колонки пакета (без данных и без функций v1 — только схема для отката миграции).
ALTER TABLE root.group_pricing
	ADD COLUMN IF NOT EXISTS package_session_default_cents BIGINT NULL;

DROP TYPE IF EXISTS root.group_pricing_row_v1 CASCADE;

CREATE TYPE root.group_pricing_row_v1 AS (
	group_id                      BIGINT,
	monthly_default_cents         BIGINT,
	session_default_cents         BIGINT,
	package_session_default_cents BIGINT,
	effective_from                DATE,
	updated_at                    TIMESTAMPTZ
);