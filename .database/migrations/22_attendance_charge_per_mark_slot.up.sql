-- Family fan-out: several members on the same training session each trigger debit.
-- Idempotency key: (session_id, attendance_mark_athlete_id) per charge row.

ALTER TABLE root.attendance_charges
	ADD COLUMN IF NOT EXISTS session_id BIGINT NULL REFERENCES root.training_sessions (id),
	ADD COLUMN IF NOT EXISTS attendance_mark_athlete_id BIGINT NULL REFERENCES root.athletes (id);

ALTER TABLE root.attendance_charges
	DROP CONSTRAINT IF EXISTS attendance_charges_unique;

CREATE UNIQUE INDEX IF NOT EXISTS attendance_charges_session_mark_unique
	ON root.attendance_charges (athlete_id, session_id, attendance_mark_athlete_id)
	WHERE session_id IS NOT NULL AND attendance_mark_athlete_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS attendance_charges_legacy_day_unique
	ON root.attendance_charges (athlete_id, group_id, session_date)
	WHERE session_id IS NULL;