ALTER TABLE root.athletes
	ADD COLUMN parent2_last_name VARCHAR(100) NULL,
	ADD COLUMN parent2_first_name VARCHAR(100) NULL,
	ADD COLUMN parent2_patronymic VARCHAR(100) NULL,
	ADD COLUMN parent2_birth_date DATE NULL,
	ADD COLUMN parent2_phone VARCHAR(16) NULL;

ALTER TABLE root.athletes
	ADD CONSTRAINT athletes_parent2_phone_e164_check CHECK (
		parent2_phone IS NULL OR parent2_phone ~ '^\+[1-9]\d{7,14}$'
	);