ALTER TABLE root.athletes
	DROP CONSTRAINT athletes_phone_e164_check;

ALTER TABLE root.athletes
	ALTER COLUMN phone DROP NOT NULL;

ALTER TABLE root.athletes
	ADD CONSTRAINT athletes_phone_e164_check CHECK (
		phone IS NULL OR phone ~ '^\+[1-9]\d{7,14}$'
	);