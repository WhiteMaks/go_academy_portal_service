DROP FUNCTION IF EXISTS root.get_group_members_v1(BIGINT);

CREATE OR REPLACE FUNCTION root.get_group_members_v1(p_group_id BIGINT)
RETURNS SETOF root.group_member_row_v1 AS $$
BEGIN
	PERFORM root.assert_group_membership_group_v1(p_group_id);

	RETURN QUERY
	SELECT
		a.id,
		a.last_name,
		a.first_name,
		a.patronymic,
		a.phone,
		a.activity_status,
		a.birth_date,
		gm.created_at
	FROM root.group_members gm
	INNER JOIN root.athletes a ON a.id = gm.athlete_id
	WHERE gm.group_id = p_group_id
	ORDER BY a.last_name, a.first_name, a.id;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION root.add_group_member_v1(p_group_id BIGINT, p_athlete_id BIGINT)
RETURNS root.group_members AS $$
DECLARE
	v_athlete root.athletes;
	new_member root.group_members;
BEGIN
	PERFORM root.assert_group_membership_group_v1(p_group_id);

	SELECT * INTO v_athlete
	FROM root.athletes
	WHERE id = p_athlete_id;

	IF NOT FOUND OR v_athlete.archived_at IS NOT NULL THEN
		RAISE EXCEPTION 'athlete not found' USING ERRCODE = 'P0002';
	END IF;

	IF v_athlete.activity_status::text <> 'active' THEN
		RAISE EXCEPTION 'athlete must be active' USING ERRCODE = '22023';
	END IF;

	BEGIN
		INSERT INTO root.group_members (group_id, athlete_id)
		VALUES (p_group_id, p_athlete_id)
		RETURNING * INTO new_member;
	EXCEPTION
		WHEN unique_violation THEN
			RAISE EXCEPTION 'athlete already in group' USING ERRCODE = '23505';
	END;

	RETURN new_member;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION root.remove_group_member_v1(p_group_id BIGINT, p_athlete_id BIGINT)
RETURNS VOID AS $$
DECLARE
	v_deleted BIGINT;
BEGIN
	PERFORM root.assert_group_membership_group_v1(p_group_id);

	DELETE FROM root.group_members
	WHERE group_id = p_group_id AND athlete_id = p_athlete_id;

	GET DIAGNOSTICS v_deleted = ROW_COUNT;
	IF v_deleted = 0 THEN
		RAISE EXCEPTION 'athlete is not in group' USING ERRCODE = 'P0002';
	END IF;
END;
$$ LANGUAGE plpgsql;