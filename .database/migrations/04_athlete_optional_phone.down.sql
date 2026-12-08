-- NOT NULL is restored only when every athlete row has a phone.
DO $$
BEGIN
	IF EXISTS (SELECT 1 FROM root.athletes WHERE phone IS NULL) THEN
		RAISE EXCEPTION 'cannot revert 04_athlete_optional_phone: athletes with NULL phone exist';
	END IF;
END $$;

ALTER TABLE root.athletes
	DROP CONSTRAINT athletes_phone_e164_check;

ALTER TABLE root.athletes
	ADD CONSTRAINT athletes_phone_e164_check CHECK (phone ~ '^\+[1-9]\d{7,14}$');

ALTER TABLE root.athletes
	ALTER COLUMN phone SET NOT NULL;