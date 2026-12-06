CREATE OR REPLACE FUNCTION root.get_specialization_v1(p_id BIGINT)
RETURNS root.specializations AS $$
DECLARE
	found_row root.specializations;
BEGIN
	SELECT * INTO found_row
	FROM root.specializations
	WHERE id = p_id AND archived_at IS NULL;

	IF NOT FOUND THEN
		RAISE EXCEPTION 'specialization not found' USING ERRCODE = 'P0002';
	END IF;

	RETURN found_row;
END;
$$ LANGUAGE plpgsql STABLE;