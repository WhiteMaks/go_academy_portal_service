-- Revert group_pricing_row_v1 without family_discount_cents (column on group_pricing stays).

DROP TYPE IF EXISTS root.group_pricing_row_v1 CASCADE;

CREATE TYPE root.group_pricing_row_v1 AS (
	group_id              BIGINT,
	monthly_default_cents BIGINT,
	session_default_cents BIGINT,
	sessions_per_month    INTEGER,
	effective_from        DATE,
	updated_at            TIMESTAMPTZ
);