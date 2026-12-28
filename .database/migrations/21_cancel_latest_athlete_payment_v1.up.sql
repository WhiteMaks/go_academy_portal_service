-- EPIC-CANCEL-BILL-001: отмена последней оплаты (root.cancel_latest_athlete_payment_v1).
-- Тело функции: .database/functions/cancel_latest_athlete_payment_v1.sql (cmd/migration после golang-migrate).

DO $$
BEGIN
	CREATE TYPE root.cancel_latest_athlete_payment_result_v1 AS (
		athlete_id               BIGINT,
		sessions_remaining       INTEGER,
		cancelled_payment_id     BIGINT,
		cancelled_kind           root.payment_kind,
		sessions_delta           INTEGER,
		occurred_at              TIMESTAMPTZ
	);
EXCEPTION
	WHEN duplicate_object THEN NULL;
END
$$;