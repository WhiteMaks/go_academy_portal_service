-- Снимок начисленных занятий в истории monthly (spm × months), в т.ч. для старых записей.

UPDATE root.payment_records pr
SET sessions_count = s.sessions_total
FROM root.athlete_subscriptions s
WHERE s.payment_record_id = pr.id
	AND pr.kind = 'monthly'::root.payment_kind
	AND pr.sessions_count IS NULL
	AND s.sessions_total IS NOT NULL;

UPDATE root.payment_records pr
SET sessions_count = root.resolve_group_sessions_per_month_v1(
		root.resolve_athlete_pricing_group_id_v1(pr.athlete_id)
	) * COALESCE(pr.months_count, 1)
WHERE pr.kind = 'monthly'::root.payment_kind
	AND pr.sessions_count IS NULL
	AND COALESCE(pr.months_count, 1) > 0;