DROP FUNCTION IF EXISTS root.is_family_pool_payment_record_v1(BIGINT);

-- Family monthly payment: one payment_record_id shared by subscriptions on >= 2 athletes.
CREATE OR REPLACE FUNCTION root.is_family_pool_payment_record_v1(p_payment_record_id BIGINT)
RETURNS BOOLEAN AS $$
BEGIN
	IF p_payment_record_id IS NULL OR p_payment_record_id <= 0 THEN
		RETURN false;
	END IF;

	RETURN (
		SELECT COUNT(DISTINCT s.athlete_id) >= 2
		FROM root.athlete_subscriptions s
		WHERE s.payment_record_id = p_payment_record_id
	);
END;
$$ LANGUAGE plpgsql STABLE;

DROP FUNCTION IF EXISTS root.peek_athlete_session_fifo_subscription_v1(BIGINT);

-- Next subscription to debit: individual (non-family-pool) packs before family-pool packs, then FIFO.
CREATE OR REPLACE FUNCTION root.peek_athlete_session_fifo_subscription_v1(p_athlete_id BIGINT)
RETURNS TABLE(subscription_id BIGINT, payment_record_id BIGINT) AS $$
	SELECT
		s.id,
		s.payment_record_id
	FROM root.athlete_subscriptions s
	WHERE s.athlete_id = p_athlete_id
		AND s.status = 'active'
		AND s.sessions_remaining > 0
	ORDER BY
		CASE WHEN root.is_family_pool_payment_record_v1(s.payment_record_id) THEN 1 ELSE 0 END,
		s.created_at ASC,
		s.id ASC
	LIMIT 1;
$$ LANGUAGE sql STABLE;