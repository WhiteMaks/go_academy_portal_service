-- name: GetDashboardBirthdaysV1 :many
SELECT
	(row).person_kind::text AS person_kind,
	(row).id::bigint AS id,
	(row).last_name::varchar AS last_name,
	(row).first_name::varchar AS first_name,
	COALESCE((row).patronymic::varchar, '') AS patronymic,
	(row).birth_date::date AS birth_date,
	(row).occurrence_date::date AS occurrence_date,
	(row).day_offset::integer AS day_offset,
	COALESCE((row).relative_label::text, '') AS relative_label,
	(row).turning_age::integer AS turning_age
FROM (
	SELECT unnest
	FROM root.get_dashboard_birthdays_v1(
		sqlc.arg('p_anchor_date'),
		sqlc.arg('p_window_days')
	) AS unnest
) AS source(row);