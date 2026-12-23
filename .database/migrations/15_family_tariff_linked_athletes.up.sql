-- EPIC-FAMILY-001 (TASK-FAMILY-001-B001): enum family, group family discount, symmetric link edges, attendance fan-out correlation.

ALTER TYPE root.tariff_override ADD VALUE IF NOT EXISTS 'family';

ALTER TABLE root.group_pricing
	ADD COLUMN IF NOT EXISTS family_discount_cents BIGINT NOT NULL DEFAULT 100000
		CHECK (family_discount_cents >= 0);

-- Model A (undirected edges): one row per athlete pair with athlete_id_low < athlete_id_high.
-- Connected components for family size N are resolved in SQL (TASK-FAMILY-001-B002).
CREATE TABLE IF NOT EXISTS root.athlete_linked_peers (
	athlete_id_low  BIGINT      NOT NULL REFERENCES root.athletes (id) ON DELETE CASCADE,
	athlete_id_high BIGINT      NOT NULL REFERENCES root.athletes (id) ON DELETE CASCADE,
	created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
	CONSTRAINT athlete_linked_peers_pkey PRIMARY KEY (athlete_id_low, athlete_id_high),
	CONSTRAINT athlete_linked_peers_ordered CHECK (athlete_id_low < athlete_id_high)
);

CREATE INDEX IF NOT EXISTS athlete_linked_peers_low_idx
	ON root.athlete_linked_peers (athlete_id_low);

CREATE INDEX IF NOT EXISTS athlete_linked_peers_high_idx
	ON root.athlete_linked_peers (athlete_id_high);

COMMENT ON TABLE root.athlete_linked_peers IS
	'EPIC-FAMILY-001: model A (edges). Symmetric peer links; component traversal via both indexes.';

-- TASK-FAMILY-001-B002: connected component + max_g pricing for family tariff.
CREATE TYPE root.family_resolve_row_v1 AS (
	member_ids                   BIGINT[],
	member_count                 INTEGER,
	pricing_group_id_for_family  BIGINT,
	monthly_default_cents        BIGINT,
	family_discount_cents        BIGINT,
	sessions_per_month           INTEGER
);

-- Shared UUID for all session_pool debits from one family attendance fan-out (B7 timeline without N+1).
ALTER TABLE root.attendance_charges
	ADD COLUMN IF NOT EXISTS family_attendance_event_id UUID NULL;

CREATE INDEX IF NOT EXISTS attendance_charges_family_attendance_event_id_idx
	ON root.attendance_charges (family_attendance_event_id)
	WHERE family_attendance_event_id IS NOT NULL;