DROP INDEX IF EXISTS root.attendance_charges_legacy_day_unique;
DROP INDEX IF EXISTS root.attendance_charges_session_mark_unique;

ALTER TABLE root.attendance_charges
	DROP COLUMN IF EXISTS attendance_mark_athlete_id,
	DROP COLUMN IF EXISTS session_id;

ALTER TABLE root.attendance_charges
	ADD CONSTRAINT attendance_charges_unique UNIQUE (athlete_id, group_id, session_date);