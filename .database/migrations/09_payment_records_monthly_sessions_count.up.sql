-- Снимок начисленных занятий в истории monthly (spm × months), в т.ч. для старых записей.
-- Без вызова root.* functions: на этом шаге golang-migrate ещё не применяет .database/functions/.

UPDATE root.payment_records pr
SET sessions_count = s.sessions_total
FROM root.athlete_subscriptions s
WHERE s.payment_record_id = pr.id
	AND pr.kind = 'monthly'::root.payment_kind
	AND pr.sessions_count IS NULL
	AND s.sessions_total IS NOT NULL;

UPDATE root.payment_records pr
SET sessions_count = (
	COALESCE(
		(
			SELECT gp.sessions_per_month
			FROM root.athlete_billing_profiles abp
			INNER JOIN root.groups g ON g.id = abp.pricing_group_id AND g.archived_at IS NULL
			INNER JOIN root.group_pricing gp ON gp.group_id = g.id
			WHERE abp.athlete_id = pr.athlete_id
				AND abp.pricing_group_id IS NOT NULL
			LIMIT 1
		),
		(
			SELECT gp.sessions_per_month
			FROM root.group_members gm
			INNER JOIN root.groups g ON g.id = gm.group_id
				AND g.archived_at IS NULL
				AND g.activity_status = 'active'
			INNER JOIN root.group_pricing gp ON gp.group_id = g.id
			WHERE gm.athlete_id = pr.athlete_id
			ORDER BY gm.created_at ASC, gm.group_id ASC
			LIMIT 1
		),
		12
	) * COALESCE(pr.months_count, 1)
)
WHERE pr.kind = 'monthly'::root.payment_kind
	AND pr.sessions_count IS NULL
	AND COALESCE(pr.months_count, 1) > 0;