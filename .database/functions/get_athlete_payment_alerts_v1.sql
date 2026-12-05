DROP FUNCTION IF EXISTS root.get_athlete_payment_alerts_v1(BIGINT[]);

CREATE OR REPLACE FUNCTION root.get_athlete_payment_alerts_v1(p_athlete_ids BIGINT[])
RETURNS SETOF root.athlete_payment_alert_row_v1 AS $$
BEGIN
	IF p_athlete_ids IS NULL OR cardinality(p_athlete_ids) = 0 THEN
		RETURN;
	END IF;

	RETURN QUERY
	WITH ids AS (
		SELECT DISTINCT unnest(p_athlete_ids) AS athlete_id
	),
	base AS (
		SELECT
			a.id AS athlete_id,
			COALESCE(w.balance_cents, 0) AS balance_cents,
			ms.valid_until AS monthly_valid_until,
			root.compute_session_unit_cents_v1(a.id, NULL) AS session_unit_cents
		FROM ids
		INNER JOIN root.athletes a ON a.id = ids.athlete_id
		LEFT JOIN root.athlete_wallets w ON w.athlete_id = a.id
		LEFT JOIN LATERAL (
			SELECT s.valid_until
			FROM root.athlete_subscriptions s
			WHERE s.athlete_id = a.id
				AND s.subscription_type = 'monthly'
				AND s.status = 'active'
				AND s.valid_until >= CURRENT_DATE
			ORDER BY s.valid_until DESC
			LIMIT 1
		) ms ON true
		WHERE a.archived_at IS NULL
	)
	SELECT
		b.athlete_id,
		CASE
			WHEN b.balance_cents < 0 THEN 'wallet_negative'
			WHEN b.monthly_valid_until IS NOT NULL AND (b.monthly_valid_until - CURRENT_DATE) <= 5 THEN 'subscription_expiring'
			WHEN b.monthly_valid_until IS NULL
				AND COALESCE(b.session_unit_cents, 0) > 0
				AND b.balance_cents < b.session_unit_cents THEN 'wallet_no_coverage'
		END::TEXT,
		CASE
			WHEN b.balance_cents < 0 THEN 'Минус на балансе'
			WHEN b.monthly_valid_until IS NOT NULL AND (b.monthly_valid_until - CURRENT_DATE) <= 5 THEN 'Скоро конец абонемента'
			WHEN b.monthly_valid_until IS NULL
				AND COALESCE(b.session_unit_cents, 0) > 0
				AND b.balance_cents < b.session_unit_cents THEN 'Нет покрытия'
		END::TEXT,
		CASE
			WHEN b.balance_cents < 0 THEN ('Баланс: ' || (b.balance_cents / 100)::TEXT || ' ₽')
			WHEN b.monthly_valid_until IS NOT NULL AND (b.monthly_valid_until - CURRENT_DATE) <= 5 THEN
				('До ' || to_char(b.monthly_valid_until, 'DD.MM.YYYY'))
			ELSE NULL
		END::TEXT
	FROM base b
	WHERE
		b.balance_cents < 0
		OR (b.monthly_valid_until IS NOT NULL AND (b.monthly_valid_until - CURRENT_DATE) <= 5)
		OR (
			b.monthly_valid_until IS NULL
			AND COALESCE(b.session_unit_cents, 0) > 0
			AND b.balance_cents < b.session_unit_cents
		);
END;
$$ LANGUAGE plpgsql STABLE;