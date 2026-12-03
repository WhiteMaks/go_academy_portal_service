ALTER TABLE root.athletes
	DROP CONSTRAINT IF EXISTS athletes_parent2_phone_e164_check;

ALTER TABLE root.athletes
	DROP COLUMN IF EXISTS parent2_phone,
	DROP COLUMN IF EXISTS parent2_birth_date,
	DROP COLUMN IF EXISTS parent2_patronymic,
	DROP COLUMN IF EXISTS parent2_first_name,
	DROP COLUMN IF EXISTS parent2_last_name;