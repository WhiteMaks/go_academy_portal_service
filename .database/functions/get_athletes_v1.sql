DROP FUNCTION IF EXISTS root.get_athletes_v1(TEXT, INTEGER, INTEGER);
DROP FUNCTION IF EXISTS root.get_athletes_v1(TEXT, INTEGER, INTEGER, root.tariff_override);
DROP FUNCTION IF EXISTS root.count_athletes_v1(TEXT);
DROP FUNCTION IF EXISTS root.count_athletes_v1(TEXT, root.tariff_override);

CREATE OR REPLACE FUNCTION root.athletes_list_tariff_override_matches_v1(
	p_effective_override root.tariff_override,
	p_filter           root.tariff_override
)
RETURNS BOOLEAN AS $$
BEGIN
	RETURN p_filter IS NULL OR p_effective_override = p_filter;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

CREATE OR REPLACE FUNCTION root.count_athletes_v1(
	p_q               TEXT,
	p_tariff_override root.tariff_override DEFAULT NULL
)
RETURNS BIGINT AS $$
DECLARE
	v_q TEXT;
BEGIN
	v_q := NULLIF(btrim(coalesce(p_q, '')), '');
	RETURN (
		SELECT count(*)::BIGINT
		FROM root.athletes a
		LEFT JOIN root.athlete_billing_profiles abp ON abp.athlete_id = a.id
		WHERE a.archived_at IS NULL
			AND root.athletes_search_matches_v1(a, coalesce(v_q, ''))
			AND root.athletes_list_tariff_override_matches_v1(
				COALESCE(abp.tariff_override, 'inherit_group'::root.tariff_override),
				p_tariff_override
			)
	);
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.get_athletes_v1(
	p_q               TEXT,
	p_limit           INTEGER,
	p_offset          INTEGER,
	p_tariff_override root.tariff_override DEFAULT NULL
)
RETURNS SETOF root.athlete_list_row_v1 AS $$
DECLARE
	v_q TEXT;
	v_limit INTEGER;
	v_offset INTEGER;
BEGIN
	v_q := NULLIF(btrim(coalesce(p_q, '')), '');
	-- default/max must match Go model.ListQueryDefaultLimit / ListQueryMaxLimit (20)
	v_limit := coalesce(p_limit, 20);
	IF v_limit <= 0 THEN
		v_limit := 20;
	ELSIF v_limit > 20 THEN
		RAISE EXCEPTION 'invalid limit' USING ERRCODE = '22023';
	END IF;
	v_offset := greatest(coalesce(p_offset, 0), 0);

	RETURN QUERY
	SELECT
		a.id,
		a.last_name,
		a.first_name,
		a.patronymic,
		a.birth_date,
		a.phone,
		a.parent_last_name,
		a.parent_first_name,
		a.parent_patronymic,
		a.parent_birth_date,
		a.parent_phone,
		a.note,
		a.activity_status,
		a.archived_at,
		a.created_at,
		a.updated_at,
		a.identity_document_kind,
		a.identity_series,
		a.identity_number,
		a.identity_issued_on,
		a.identity_issued_by,
		a.identity_unit_code,
		a.parent2_last_name,
		a.parent2_first_name,
		a.parent2_patronymic,
		a.parent2_birth_date,
		a.parent2_phone,
		a.kyokushin_qualification_code,
		a.sessions_remaining,
		COALESCE(abp.billing_mode, 'monthly'::root.billing_mode) AS billing_mode,
		CASE
			WHEN COALESCE(abp.billing_mode, 'monthly') = 'session_package'::root.billing_mode
				THEN 'single_session'::root.billing_mode
			ELSE COALESCE(abp.billing_mode, 'monthly'::root.billing_mode)
		END AS billing_mode_normalized,
		COALESCE(abp.tariff_override, 'inherit_group'::root.tariff_override) AS tariff_override,
		COALESCE(
			COALESCE(abp.pricing_group_id, root.resolve_athlete_pricing_group_id_v1(a.id)),
			0::BIGINT
		)::BIGINT AS pricing_group_id,
		COALESCE(g.name, ''::VARCHAR(120))::VARCHAR(120) AS pricing_group_name,
		CASE
			WHEN CASE
				WHEN COALESCE(abp.billing_mode, 'monthly') = 'session_package'::root.billing_mode
					THEN 'single_session'::root.billing_mode
				ELSE COALESCE(abp.billing_mode, 'monthly'::root.billing_mode)
			END = 'single_session'::root.billing_mode
				THEN root.compute_session_unit_cents_v1(
					a.id,
					COALESCE(abp.pricing_group_id, root.resolve_athlete_pricing_group_id_v1(a.id))
				)
			WHEN COALESCE(abp.tariff_override, 'inherit_group'::root.tariff_override) = 'family'::root.tariff_override
				AND (root.resolve_family_member_ids_v1(a.id)).member_count >= 2
				THEN root.compute_family_monthly_due_cents_v1(a.id, 1)
			WHEN COALESCE(abp.tariff_override, 'inherit_group'::root.tariff_override) = 'family'::root.tariff_override
				THEN root.compute_monthly_due_cents_v1(a.id, 1)
			ELSE root.compute_monthly_due_cents_v1(a.id, 1)
		END AS unit_amount_cents,
		CASE
			WHEN CASE
				WHEN COALESCE(abp.billing_mode, 'monthly') = 'session_package'::root.billing_mode
					THEN 'single_session'::root.billing_mode
				ELSE COALESCE(abp.billing_mode, 'monthly'::root.billing_mode)
			END = 'single_session'::root.billing_mode
				THEN 'per_session'
			ELSE 'per_month'
		END AS amount_label
	FROM root.athletes a
	LEFT JOIN root.athlete_billing_profiles abp ON abp.athlete_id = a.id
	LEFT JOIN root.groups g ON g.id = COALESCE(abp.pricing_group_id, root.resolve_athlete_pricing_group_id_v1(a.id))
	WHERE a.archived_at IS NULL
		AND root.athletes_search_matches_v1(a, coalesce(v_q, ''))
		AND root.athletes_list_tariff_override_matches_v1(
			COALESCE(abp.tariff_override, 'inherit_group'::root.tariff_override),
			p_tariff_override
		)
	ORDER BY a.last_name, a.first_name, a.id
	LIMIT v_limit
	OFFSET v_offset;
END;
$$ LANGUAGE plpgsql STABLE;