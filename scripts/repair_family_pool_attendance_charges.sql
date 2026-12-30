-- Family pool repair: сверка с журналом через root.apply_attendance_charge_v1 (без ручного debit).
--
-- Сначала на старых строках выставляем session_id + attendance_mark_athlete_id — иначе
-- apply снова начислит на уже списанные слоты (ключ идемпотентности не совпадёт).
--
-- Порядок:
--   1) sick: present → sick (откат fan-out, если отметка сейчас sick)
--   2) недостающие: sick → present|absent (как «первое» списание по этому mark slot)
--
-- Нужны миграция 22 + актуальный apply_attendance_charge_v1 на проде.
--
-- psql: \set payment_record_id 6
-- После прогона замените ROLLBACK на COMMIT.

\set ON_ERROR_STOP on
\set payment_record_id 6

-- --- Просмотр: что дозапишем -----------------------------------------------
WITH members AS (
	SELECT DISTINCT s.athlete_id
	FROM root.athlete_subscriptions s
	WHERE s.payment_record_id = :payment_record_id
),
billable AS (
	SELECT gam.session_id, gam.athlete_id AS mark_athlete_id, gam.status AS new_status,
		ts.group_id, ts.occurrence_date AS session_date
	FROM root.group_attendance_marks gam
	JOIN root.training_sessions ts ON ts.id = gam.session_id
	WHERE gam.athlete_id IN (SELECT athlete_id FROM members)
		AND gam.status IN ('present', 'absent')
)
SELECT b.*,
	EXISTS (
		SELECT 1 FROM root.attendance_charges ac
		WHERE ac.coverage = 'session_pool'
			AND ac.session_id = b.session_id
			AND ac.attendance_mark_athlete_id = b.mark_athlete_id
	) AS already_charged
FROM billable b
ORDER BY session_date, group_id, mark_athlete_id;

-- --- Починка ---------------------------------------------------------------
BEGIN;

DO $$
DECLARE
	v_payment_id BIGINT := 6; -- как :payment_record_id
	v_members    BIGINT[];
	v_member_id  BIGINT;
	v_row        RECORD;
	v_action     TEXT;
BEGIN
	SELECT ARRAY_AGG(DISTINCT s.athlete_id ORDER BY s.athlete_id)
	INTO v_members
	FROM root.athlete_subscriptions s
	WHERE s.payment_record_id = v_payment_id;

	-- Backfill ключей на legacy charges (один session на group+day у вас на проде).
	UPDATE root.attendance_charges ac
	SET session_id = ts.id
	FROM root.training_sessions ts
	WHERE ac.session_id IS NULL
		AND ac.coverage = 'session_pool'
		AND ac.athlete_id = ANY(v_members)
		AND ts.group_id = ac.group_id
		AND ts.occurrence_date = ac.session_date
		AND NOT EXISTS (
			SELECT 1 FROM root.training_sessions t2
			WHERE t2.group_id = ac.group_id AND t2.occurrence_date = ac.session_date AND t2.id <> ts.id
		);

	FOR v_row IN
		SELECT DISTINCT ac.family_attendance_event_id AS eid, ac.session_id
		FROM root.attendance_charges ac
		WHERE ac.family_attendance_event_id IS NOT NULL
			AND ac.athlete_id = ANY(v_members)
			AND ac.attendance_mark_athlete_id IS NULL
			AND ac.session_id IS NOT NULL
	LOOP
		UPDATE root.attendance_charges ac
		SET attendance_mark_athlete_id = sub.mark_athlete_id
		FROM (
			SELECT gam.athlete_id AS mark_athlete_id
			FROM root.group_attendance_marks gam
			WHERE gam.session_id = v_row.session_id
				AND gam.athlete_id = ANY(v_members)
				AND gam.status IN ('present', 'absent')
			ORDER BY gam.created_at, gam.athlete_id
			LIMIT 1
		) sub
		WHERE ac.family_attendance_event_id = v_row.eid
			AND ac.attendance_mark_athlete_id IS NULL;
	END LOOP;

	-- sick сейчас → откат (как в UI: было present, стало sick).
	FOR v_row IN
		SELECT gam.athlete_id AS mark_athlete_id, gam.session_id,
			ts.group_id, ts.occurrence_date AS session_date
		FROM root.group_attendance_marks gam
		JOIN root.training_sessions ts ON ts.id = gam.session_id
		WHERE gam.athlete_id = ANY(v_members)
			AND gam.status = 'sick'
			AND EXISTS (
				SELECT 1 FROM root.attendance_charges ac
				WHERE ac.coverage = 'session_pool'
					AND ac.session_id = gam.session_id
					AND ac.attendance_mark_athlete_id = gam.athlete_id
			)
	LOOP
		SELECT r.action INTO v_action
		FROM root.apply_attendance_charge_v1(
			v_row.mark_athlete_id, v_row.group_id, v_row.session_date, v_row.session_id,
			'sick'::root.attendance_status, 'present'::root.attendance_status
		) r
		LIMIT 1;
		RAISE NOTICE 'sick revert session % athlete % → %', v_row.session_id, v_row.mark_athlete_id, v_action;
	END LOOP;

	-- Недостающие списания: «как будто» mark slot ещё не списывали (prev = sick).
	FOR v_row IN
		SELECT gam.athlete_id AS mark_athlete_id, gam.session_id, gam.status AS new_status,
			ts.group_id, ts.occurrence_date AS session_date
		FROM root.group_attendance_marks gam
		JOIN root.training_sessions ts ON ts.id = gam.session_id
		WHERE gam.athlete_id = ANY(v_members)
			AND gam.status IN ('present', 'absent')
			AND NOT EXISTS (
				SELECT 1 FROM root.attendance_charges ac
				WHERE ac.coverage = 'session_pool'
					AND ac.session_id = gam.session_id
					AND ac.attendance_mark_athlete_id = gam.athlete_id
			)
		ORDER BY ts.occurrence_date, ts.group_id, gam.created_at
	LOOP
		SELECT r.action INTO v_action
		FROM root.apply_attendance_charge_v1(
			v_row.mark_athlete_id, v_row.group_id, v_row.session_date, v_row.session_id,
			v_row.new_status, 'sick'::root.attendance_status
		) r
		LIMIT 1;
		RAISE NOTICE 'debit session % athlete % % → %', v_row.session_id, v_row.mark_athlete_id, v_row.new_status, v_action;
	END LOOP;

	FOREACH v_member_id IN ARRAY v_members LOOP
		PERFORM root.sync_athlete_sessions_remaining_v1(v_member_id);
	END LOOP;

	-- История в UI сортируется по дате занятия/оплаты; apply ставит created_at = now().
	UPDATE root.attendance_charges ac
	SET created_at = gam.updated_at
	FROM root.group_attendance_marks gam
	WHERE ac.coverage = 'session_pool'
		AND ac.athlete_id = ANY(v_members)
		AND gam.session_id = ac.session_id
		AND gam.athlete_id = ac.attendance_mark_athlete_id
		AND gam.status IN ('present', 'absent');
END $$;

SELECT a.id, a.sessions_remaining
FROM root.athletes a
WHERE a.id IN (
	SELECT DISTINCT athlete_id FROM root.athlete_subscriptions
	WHERE payment_record_id = :payment_record_id
)
ORDER BY a.id;

ROLLBACK;
-- COMMIT;