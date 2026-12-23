-- name: ResolveFamilyMemberIdsV1 :one
SELECT
	(row).member_ids::bigint[] AS member_ids,
	(row).member_count::integer AS member_count,
	COALESCE((row).pricing_group_id_for_family, 0)::bigint AS pricing_group_id_for_family,
	(row).monthly_default_cents::bigint AS monthly_default_cents,
	(row).family_discount_cents::bigint AS family_discount_cents,
	COALESCE((row).sessions_per_month, 12)::integer AS sessions_per_month
FROM (
	SELECT root.resolve_family_member_ids_v1(sqlc.arg('p_athlete_id')) AS row
) AS source;

-- name: GetAthleteLinkedPeersV1 :many
SELECT
	linked_peer.id::bigint AS id,
	linked_peer.last_name::varchar AS last_name,
	linked_peer.first_name::varchar AS first_name,
	COALESCE(linked_peer.patronymic, '')::varchar AS patronymic,
	linked_peer.activity_status::root.athlete_activity_status AS activity_status
FROM root.get_athlete_linked_peers_v1(sqlc.arg('p_athlete_id')) AS linked_peer(
	id,
	last_name,
	first_name,
	patronymic,
	activity_status
);

-- name: LinkAthletePeerV1 :exec
SELECT root.link_athlete_peer_v1(
	sqlc.arg('p_athlete_id'),
	sqlc.arg('p_linked_athlete_id')
);

-- name: UnlinkAthletePeerV1 :exec
SELECT root.unlink_athlete_peer_v1(
	sqlc.arg('p_athlete_id'),
	sqlc.arg('p_linked_athlete_id')
);

-- name: ComputeFamilyMonthlyDueCentsV1 :one
SELECT
	root.compute_family_monthly_due_cents_v1(
		sqlc.arg('p_athlete_id'),
		sqlc.arg('p_months')
	)::bigint AS cents;

-- name: IsFamilyPoolPaymentRecordV1 :one
SELECT root.is_family_pool_payment_record_v1(sqlc.arg('p_payment_record_id'))::boolean AS is_family_pool;

-- name: GetAthleteFamilyContextV1 :one
SELECT
	(row).member_ids::bigint[] AS member_ids,
	(row).member_count::integer AS member_count,
	(row).family_tariff_active::boolean AS family_tariff_active,
	COALESCE((row).monthly_preview_cents, 0)::bigint AS monthly_preview_cents
FROM (
	SELECT root.get_athlete_family_context_v1(sqlc.arg('p_athlete_id')) AS row
) AS source;