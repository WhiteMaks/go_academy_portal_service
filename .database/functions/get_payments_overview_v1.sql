DROP FUNCTION IF EXISTS root.get_payments_overview_v1(TEXT, root.billing_mode, BOOLEAN);

CREATE OR REPLACE FUNCTION root.get_payments_overview_v1(
	p_q                TEXT,
	p_billing_mode     root.billing_mode,
	p_include_inactive BOOLEAN
)
RETURNS SETOF root.payments_overview_row_v1 AS $$
BEGIN
	RETURN QUERY
	WITH base AS (
		SELECT
			a.id AS athlete_id,
			a.last_name,
			a.first_name,
			a.patronymic,
			CASE
				WHEN COALESCE(abp.billing_mode, 'monthly') = 'session_package'::root.billing_mode
					THEN 'single_session'::root.billing_mode
				ELSE COALESCE(abp.billing_mode, 'monthly'::root.billing_mode)
			END AS billing_mode,
			COALESCE(abp.pricing_group_id, root.resolve_athlete_pricing_group_id_v1(a.id)) AS pricing_group_id,
			g.name AS pricing_group_name,
			COALESCE(abp.training_access_when_in_debt, 'allow'::root.training_access_when_in_debt) AS access_flag,
			COALESCE(a.sessions_remaining, 0) AS sessions_remaining,
			COALESCE(batch_cnt.cnt, 0)::INTEGER AS active_batches_count,
			a.activity_status,
			head_batch.subscription_type AS head_subscription_type,
			head_batch.sessions_remaining AS head_sessions_remaining,
			head_batch.sessions_total AS head_sessions_total
		FROM root.athletes a
		LEFT JOIN root.athlete_billing_profiles abp ON abp.athlete_id = a.id
		LEFT JOIN root.groups g ON g.id = COALESCE(abp.pricing_group_id, root.resolve_athlete_pricing_group_id_v1(a.id))
		LEFT JOIN LATERAL (
			SELECT COUNT(*)::BIGINT AS cnt
			FROM root.athlete_subscriptions s
			WHERE s.athlete_id = a.id
				AND s.status = 'active'
				AND s.sessions_remaining > 0
		) batch_cnt ON true
		LEFT JOIN LATERAL (
			SELECT
				s.subscription_type,
				s.sessions_remaining,
				s.sessions_total
			FROM root.athlete_subscriptions s
			WHERE s.athlete_id = a.id
				AND s.status = 'active'
				AND s.sessions_remaining > 0
			ORDER BY s.created_at ASC, s.id ASC
			LIMIT 1
		) head_batch ON true
		WHERE a.archived_at IS NULL
			AND (p_include_inactive OR a.activity_status = 'active')
			AND NOT (
				COALESCE(abp.is_exempt, false)
				OR COALESCE(abp.tariff_override = 'exempt'::root.tariff_override, false)
			)
			AND (
				p_billing_mode IS NULL
				OR CASE
					WHEN COALESCE(abp.billing_mode, 'monthly') = 'session_package'::root.billing_mode
						THEN 'single_session'::root.billing_mode
					ELSE COALESCE(abp.billing_mode, 'monthly'::root.billing_mode)
				END = p_billing_mode
			)
			AND (
				p_q IS NULL OR btrim(p_q) = ''
				OR root.person_search_query_matches_v1(
					a.last_name,
					a.first_name,
					a.patronymic,
					a.phone,
					a.birth_date,
					NULL,
					btrim(p_q)
				)
			)
	),
	segments AS (
		SELECT
			b.*,
			CASE
				WHEN COALESCE(b.sessions_remaining, 0) = 0 THEN 'no_sessions'
				WHEN COALESCE(b.sessions_remaining, 0) <= 2 THEN 'sessions_low'
				ELSE NULL
			END AS segment
		FROM base b
	)
	SELECT
		s.segment,
		s.athlete_id,
		s.last_name,
		s.first_name,
		s.patronymic,
		s.pricing_group_id,
		s.pricing_group_name,
		s.billing_mode,
		s.sessions_remaining,
		s.access_flag,
		s.active_batches_count,
		s.activity_status,
		s.head_subscription_type,
		s.head_sessions_remaining,
		s.head_sessions_total
	FROM segments s
	WHERE s.segment IS NOT NULL
	ORDER BY
		CASE s.segment
			WHEN 'no_sessions' THEN 1
			WHEN 'sessions_low' THEN 2
			ELSE 3
		END,
		s.sessions_remaining,
		s.last_name,
		s.first_name,
		s.athlete_id;
END;
$$ LANGUAGE plpgsql STABLE;