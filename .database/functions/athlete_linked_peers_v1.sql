DROP FUNCTION IF EXISTS root.get_athlete_linked_peers_v1(BIGINT);
DROP FUNCTION IF EXISTS root.link_athlete_peer_v1(BIGINT, BIGINT);
DROP FUNCTION IF EXISTS root.unlink_athlete_peer_v1(BIGINT, BIGINT);
DROP FUNCTION IF EXISTS root.propagate_family_tariff_v1(BIGINT[]);
DROP FUNCTION IF EXISTS root.reset_athlete_tariff_inherit_v1(BIGINT);

-- EPIC-FAMILY-001 (B004): family tariff for all linked component members when any has family.
CREATE OR REPLACE FUNCTION root.propagate_family_tariff_v1(p_member_ids BIGINT[])
RETURNS VOID AS $$
BEGIN
	IF p_member_ids IS NULL OR cardinality(p_member_ids) = 0 THEN
		RETURN;
	END IF;

	INSERT INTO root.athlete_billing_profiles (
		athlete_id,
		billing_mode,
		pricing_group_id,
		tariff_override,
		monthly_amount_cents,
		session_amount_cents,
		is_exempt,
		group_price_multiplier,
		training_access_when_in_debt,
		round_tariff_to_hundreds,
		updated_at
	)
	SELECT
		m.aid,
		'monthly'::root.billing_mode,
		root.resolve_athlete_pricing_group_id_v1(m.aid),
		'family'::root.tariff_override,
		NULL::BIGINT,
		NULL::BIGINT,
		false,
		NULL::NUMERIC(8, 4),
		'allow'::root.training_access_when_in_debt,
		false,
		now()
	FROM unnest(p_member_ids) AS m(aid)
	WHERE NOT EXISTS (
		SELECT 1 FROM root.athlete_billing_profiles abp WHERE abp.athlete_id = m.aid
	);

	UPDATE root.athlete_billing_profiles abp
	SET
		billing_mode = 'monthly'::root.billing_mode,
		tariff_override = 'family'::root.tariff_override,
		is_exempt = false,
		monthly_amount_cents = NULL,
		session_amount_cents = NULL,
		group_price_multiplier = NULL,
		updated_at = now()
	WHERE abp.athlete_id = ANY(p_member_ids);
END;
$$ LANGUAGE plpgsql;

-- After unlink: only the peer loses forced family (→ inherit_group).
CREATE OR REPLACE FUNCTION root.reset_athlete_tariff_inherit_v1(p_athlete_id BIGINT)
RETURNS VOID AS $$
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RETURN;
	END IF;

	UPDATE root.athlete_billing_profiles abp
	SET
		tariff_override = 'inherit_group'::root.tariff_override,
		is_exempt = false,
		monthly_amount_cents = NULL,
		session_amount_cents = NULL,
		group_price_multiplier = NULL,
		updated_at = now()
	WHERE abp.athlete_id = p_athlete_id;
END;
$$ LANGUAGE plpgsql;

-- Solo athlete with forced family is invalid (N<2): reset to inherit_group.
CREATE OR REPLACE FUNCTION root.reconcile_solo_family_tariffs_v1()
RETURNS VOID AS $$
DECLARE
	v_id BIGINT;
BEGIN
	FOR v_id IN
		SELECT abp.athlete_id
		FROM root.athlete_billing_profiles abp
		WHERE abp.tariff_override = 'family'::root.tariff_override
	LOOP
		IF (root.resolve_family_member_ids_v1(v_id)).member_count < 2 THEN
			PERFORM root.reset_athlete_tariff_inherit_v1(v_id);
		END IF;
	END LOOP;
END;
$$ LANGUAGE plpgsql;

-- Transitive linked peers except the anchor athlete.
CREATE OR REPLACE FUNCTION root.get_athlete_linked_peers_v1(p_athlete_id BIGINT)
RETURNS TABLE (
	id             BIGINT,
	last_name      CHARACTER VARYING(120),
	first_name     CHARACTER VARYING(120),
	patronymic     CHARACTER VARYING(120),
	activity_status root.athlete_activity_status
) AS $$
DECLARE
	v_members BIGINT[];
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	PERFORM 1 FROM root.athletes a WHERE a.id = p_athlete_id AND a.archived_at IS NULL;
	IF NOT FOUND THEN
		RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
	END IF;

	v_members := (root.resolve_family_member_ids_v1(p_athlete_id)).member_ids;

	RETURN QUERY
	SELECT
		a.id,
		a.last_name,
		a.first_name,
		a.patronymic,
		a.activity_status
	FROM root.athletes a
	WHERE a.id = ANY(v_members)
		AND a.id <> p_athlete_id
		AND a.archived_at IS NULL
	ORDER BY a.last_name, a.first_name, a.id;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.link_athlete_peer_v1(
	p_athlete_id        BIGINT,
	p_linked_athlete_id BIGINT
)
RETURNS VOID AS $$
DECLARE
	v_anchor   root.athletes%ROWTYPE;
	v_linked   root.athletes%ROWTYPE;
	v_low      BIGINT;
	v_high     BIGINT;
	v_resolve  root.family_resolve_row_v1;
	v_members  BIGINT[];
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0
		OR p_linked_athlete_id IS NULL OR p_linked_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	IF p_athlete_id = p_linked_athlete_id THEN
		RAISE EXCEPTION 'cannot link athlete to self' USING ERRCODE = '22023';
	END IF;

	SELECT * INTO v_anchor FROM root.athletes WHERE id = p_athlete_id;
	IF NOT FOUND OR v_anchor.archived_at IS NOT NULL THEN
		RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
	END IF;
	IF v_anchor.activity_status::text <> 'active' THEN
		RAISE EXCEPTION 'athlete must be active' USING ERRCODE = '22023';
	END IF;

	SELECT * INTO v_linked FROM root.athletes WHERE id = p_linked_athlete_id;
	IF NOT FOUND OR v_linked.archived_at IS NOT NULL THEN
		RAISE EXCEPTION 'linked athlete not found' USING ERRCODE = 'P0002';
	END IF;
	IF v_linked.activity_status::text <> 'active' THEN
		RAISE EXCEPTION 'linked athlete must be active' USING ERRCODE = '22023';
	END IF;

	v_low := LEAST(p_athlete_id, p_linked_athlete_id);
	v_high := GREATEST(p_athlete_id, p_linked_athlete_id);

	BEGIN
		INSERT INTO root.athlete_linked_peers (athlete_id_low, athlete_id_high)
		VALUES (v_low, v_high);
	EXCEPTION
		WHEN unique_violation THEN
			RAISE EXCEPTION 'athletes already linked' USING ERRCODE = '23505';
	END;

	v_resolve := root.resolve_family_member_ids_v1(p_athlete_id);
	v_members := v_resolve.member_ids;

	IF EXISTS (
		SELECT 1
		FROM root.athlete_billing_profiles abp
		WHERE abp.athlete_id = ANY(v_members)
			AND abp.tariff_override = 'family'::root.tariff_override
	) THEN
		PERFORM root.propagate_family_tariff_v1(v_members);
	END IF;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.unlink_athlete_peer_v1(
	p_athlete_id        BIGINT,
	p_linked_athlete_id BIGINT
)
RETURNS VOID AS $$
DECLARE
	v_deleted INTEGER;
	v_low     BIGINT;
	v_high    BIGINT;
	v_members BIGINT[];
BEGIN
	IF p_athlete_id IS NULL OR p_athlete_id <= 0
		OR p_linked_athlete_id IS NULL OR p_linked_athlete_id <= 0 THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	IF p_athlete_id = p_linked_athlete_id THEN
		RAISE EXCEPTION 'invalid athlete_id' USING ERRCODE = '22023';
	END IF;

	PERFORM 1 FROM root.athletes a WHERE a.id = p_athlete_id AND a.archived_at IS NULL;
	IF NOT FOUND THEN
		RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
	END IF;

	PERFORM 1 FROM root.athletes a WHERE a.id = p_linked_athlete_id AND a.archived_at IS NULL;
	IF NOT FOUND THEN
		RAISE EXCEPTION 'linked peer not found' USING ERRCODE = 'P0002';
	END IF;

	v_members := (root.resolve_family_member_ids_v1(p_athlete_id)).member_ids;
	IF NOT (p_linked_athlete_id = ANY(v_members)) THEN
		RAISE EXCEPTION 'linked peer not found' USING ERRCODE = 'P0002';
	END IF;

	v_low := LEAST(p_athlete_id, p_linked_athlete_id);
	v_high := GREATEST(p_athlete_id, p_linked_athlete_id);

	DELETE FROM root.athlete_linked_peers
	WHERE athlete_id_low = v_low AND athlete_id_high = v_high;

	GET DIAGNOSTICS v_deleted = ROW_COUNT;
	IF v_deleted = 0 THEN
		-- Transitive peer (e.g. A—B—C): убрать linked из графа полностью, остальные рёбра сохранить.
		DELETE FROM root.athlete_linked_peers
		WHERE athlete_id_low = p_linked_athlete_id OR athlete_id_high = p_linked_athlete_id;

		GET DIAGNOSTICS v_deleted = ROW_COUNT;
		IF v_deleted = 0 THEN
			RAISE EXCEPTION 'linked peer not found' USING ERRCODE = 'P0002';
		END IF;
	END IF;

	PERFORM root.reset_athlete_tariff_inherit_v1(p_linked_athlete_id);
	PERFORM root.reconcile_solo_family_tariffs_v1();
END;
$$ LANGUAGE plpgsql;