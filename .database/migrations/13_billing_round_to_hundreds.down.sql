ALTER TYPE root.athlete_billing_profile_row_v1
	DROP ATTRIBUTE IF EXISTS round_tariff_to_hundreds;

ALTER TABLE root.athlete_billing_profiles
	DROP COLUMN IF EXISTS round_tariff_to_hundreds;