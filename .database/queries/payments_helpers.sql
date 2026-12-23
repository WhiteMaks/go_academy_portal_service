-- name: RoundScaledTariffUnitCentsV1 :one
SELECT
    root.round_scaled_tariff_unit_cents_v1(
        sqlc.arg('p_unit_cents'),
        sqlc.arg('p_round_to_hundreds')
    )::bigint AS cents;

-- name: ComputeMonthlyDueCentsV1 :one
SELECT
    root.compute_monthly_due_cents_v1(
        sqlc.arg('p_athlete_id'),
        sqlc.arg('p_months')
    )::bigint AS cents;

-- name: ComputeSessionUnitCentsV1 :one
SELECT
    root.compute_session_unit_cents_v1(
        sqlc.arg('p_athlete_id'),
        COALESCE(sqlc.narg('p_group_id'), 0)
    )::bigint AS cents;