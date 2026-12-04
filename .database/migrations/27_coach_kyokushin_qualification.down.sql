ALTER TABLE root.coaches
	DROP CONSTRAINT IF EXISTS coaches_kyokushin_qualification_code_check;

ALTER TABLE root.coaches
	DROP COLUMN IF EXISTS kyokushin_qualification_code;