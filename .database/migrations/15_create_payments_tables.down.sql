DROP TYPE IF EXISTS root.payments_overview_row_v1;
DROP TYPE IF EXISTS root.payment_record_row_v1;
DROP TYPE IF EXISTS root.athlete_billing_profile_row_v1;
DROP TYPE IF EXISTS root.group_pricing_row_v1;
DROP TYPE IF EXISTS root.group_attendance_upsert_item_v1;

DROP TABLE IF EXISTS root.session_package_deductions;
DROP TABLE IF EXISTS root.session_packages;
DROP TABLE IF EXISTS root.payment_records;
DROP TABLE IF EXISTS root.billing_periods;
DROP TABLE IF EXISTS root.athlete_billing_profiles;
DROP TABLE IF EXISTS root.group_pricing;

DROP TYPE IF EXISTS root.payment_kind;
DROP TYPE IF EXISTS root.payment_method;
DROP TYPE IF EXISTS root.billing_period_status;
DROP TYPE IF EXISTS root.training_access_when_in_debt;
DROP TYPE IF EXISTS root.tariff_override;
DROP TYPE IF EXISTS root.billing_mode;