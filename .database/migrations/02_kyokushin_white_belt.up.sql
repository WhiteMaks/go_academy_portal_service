ALTER TABLE root.athletes
	DROP CONSTRAINT athletes_kyokushin_qualification_code_check;

ALTER TABLE root.athletes
	ADD CONSTRAINT athletes_kyokushin_qualification_code_check CHECK (
		kyokushin_qualification_code IS NULL
		OR kyokushin_qualification_code IN (
			'kyu_white',
			'kyu_10', 'kyu_9', 'kyu_8', 'kyu_7', 'kyu_6', 'kyu_5', 'kyu_4', 'kyu_3', 'kyu_2', 'kyu_1',
			'dan_1', 'dan_2', 'dan_3', 'dan_4', 'dan_5', 'dan_6', 'dan_7', 'dan_8', 'dan_9', 'dan_10'
		)
	);

ALTER TABLE root.coaches
	DROP CONSTRAINT coaches_kyokushin_qualification_code_check;

ALTER TABLE root.coaches
	ADD CONSTRAINT coaches_kyokushin_qualification_code_check CHECK (
		kyokushin_qualification_code IS NULL
		OR kyokushin_qualification_code IN (
			'kyu_white',
			'kyu_10', 'kyu_9', 'kyu_8', 'kyu_7', 'kyu_6', 'kyu_5', 'kyu_4', 'kyu_3', 'kyu_2', 'kyu_1',
			'dan_1', 'dan_2', 'dan_3', 'dan_4', 'dan_5', 'dan_6', 'dan_7', 'dan_8', 'dan_9', 'dan_10'
		)
	);