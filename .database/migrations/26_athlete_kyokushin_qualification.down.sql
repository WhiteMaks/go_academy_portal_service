ALTER TABLE root.athletes
	DROP CONSTRAINT IF EXISTS athletes_kyokushin_qualification_code_check;

ALTER TABLE root.athletes
	DROP COLUMN IF EXISTS kyokushin_qualification_code;