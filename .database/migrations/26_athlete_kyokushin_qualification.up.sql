ALTER TABLE root.athletes
	ADD COLUMN kyokushin_qualification_code TEXT NULL;

ALTER TABLE root.athletes
	ADD CONSTRAINT athletes_kyokushin_qualification_code_check CHECK (
		kyokushin_qualification_code IS NULL
		OR kyokushin_qualification_code IN (
			'kyu_10', 'kyu_9', 'kyu_8', 'kyu_7', 'kyu_6', 'kyu_5', 'kyu_4', 'kyu_3', 'kyu_2', 'kyu_1',
			'dan_1', 'dan_2', 'dan_3', 'dan_4', 'dan_5', 'dan_6', 'dan_7', 'dan_8', 'dan_9', 'dan_10'
		)
	);