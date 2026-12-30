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
			COALESCE(a.sessions_remaining, 0) AS sessions_remaining
		FROM ids
		INNER JOIN root.athletes a ON a.id = ids.athlete_id
		WHERE a.archived_at IS NULL
	)
	SELECT
		b.athlete_id,
		CASE
			WHEN b.sessions_remaining < 0 THEN 'sessions_debt'
			WHEN b.sessions_remaining = 0 THEN 'sessions_depleted'
			WHEN b.sessions_remaining > 0 AND b.sessions_remaining <= 2 THEN 'sessions_low'
		END::TEXT,
		CASE
			WHEN b.sessions_remaining < 0 THEN 'Долг по посещениям'
			WHEN b.sessions_remaining = 0 THEN 'Нет посещений'
			WHEN b.sessions_remaining > 0 AND b.sessions_remaining <= 2 THEN 'Мало посещений'
		END::TEXT,
		CASE
			WHEN b.sessions_remaining < 0 THEN
				('Долг: ' || b.sessions_remaining::TEXT || ' посещ.')
			WHEN b.sessions_remaining = 0 THEN 'Осталось 0 посещений'
			WHEN b.sessions_remaining > 0 AND b.sessions_remaining <= 2 THEN
				('Осталось ' || b.sessions_remaining::TEXT || ' посещ.')
		END::TEXT
	FROM base b
	WHERE b.sessions_remaining <= 2;
END;
$$ LANGUAGE plpgsql STABLE;