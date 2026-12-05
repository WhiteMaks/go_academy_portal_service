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
			COALESCE(w.balance_cents, 0) AS balance_cents,
			ms.valid_until AS monthly_valid_until,
			CASE WHEN ms.valid_until IS NOT NULL THEN (ms.valid_until - CURRENT_DATE) ELSE NULL END AS days_until_monthly_end,
			root.compute_session_unit_cents_v1(
				a.id,
				COALESCE(abp.pricing_group_id, root.resolve_athlete_pricing_group_id_v1(a.id))
			) AS session_unit_cents
		FROM root.athletes a
		LEFT JOIN root.athlete_billing_profiles abp ON abp.athlete_id = a.id
		LEFT JOIN root.athlete_wallets w ON w.athlete_id = a.id
		LEFT JOIN LATERAL (
			SELECT s.valid_until
			FROM root.athlete_subscriptions s
			WHERE s.athlete_id = a.id
				AND s.subscription_type = 'monthly'
				AND s.status = 'active'
				AND s.valid_until >= CURRENT_DATE
			ORDER BY s.valid_until DESC, s.id DESC
			LIMIT 1
		) ms ON true
		LEFT JOIN root.groups g ON g.id = COALESCE(abp.pricing_group_id, root.resolve_athlete_pricing_group_id_v1(a.id))
		WHERE a.archived_at IS NULL
			AND (p_include_inactive OR a.activity_status = 'active')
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
				WHEN COALESCE(b.balance_cents, 0) < 0 THEN 'negative_balance'
				WHEN b.monthly_valid_until IS NOT NULL
					AND (b.monthly_valid_until - CURRENT_DATE) <= 5 THEN 'subscription_expiring'
				WHEN b.monthly_valid_until IS NULL
					AND COALESCE(b.balance_cents, 0) < COALESCE(b.session_unit_cents, 0)
					AND COALESCE(b.session_unit_cents, 0) > 0 THEN 'no_coverage'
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
		s.balance_cents,
		s.monthly_valid_until,
		NULL::INTEGER,
		s.access_flag,
		s.days_until_monthly_end
	FROM segments s
	WHERE s.segment IS NOT NULL
	ORDER BY
		CASE s.segment
			WHEN 'negative_balance' THEN 1
			WHEN 'subscription_expiring' THEN 2
			ELSE 3
		END,
		s.last_name,
		s.first_name,
		s.athlete_id;
END;
$$ LANGUAGE plpgsql STABLE;