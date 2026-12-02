-- Greenfield: полный откат legacy billing_periods не поддерживается.

DROP TABLE IF EXISTS root.attendance_charges CASCADE;
DROP TABLE IF EXISTS root.athlete_subscriptions CASCADE;
DROP TABLE IF EXISTS root.wallet_ledger CASCADE;
DROP TABLE IF EXISTS root.athlete_wallets CASCADE;

DROP TYPE IF EXISTS root.attendance_charge_result_v1 CASCADE;
DROP TYPE IF EXISTS root.record_payment_result_v1 CASCADE;
DROP TYPE IF EXISTS root.athlete_wallet_row_v1 CASCADE;
DROP TYPE IF EXISTS root.athlete_subscription_row_v1 CASCADE;
DROP TYPE IF EXISTS root.wallet_ledger_row_v1 CASCADE;
DROP TYPE IF EXISTS root.payments_overview_row_v1 CASCADE;

DROP TYPE IF EXISTS root.attendance_charge_coverage CASCADE;
DROP TYPE IF EXISTS root.athlete_subscription_status CASCADE;
DROP TYPE IF EXISTS root.athlete_subscription_type CASCADE;
DROP TYPE IF EXISTS root.wallet_ledger_entry_kind CASCADE;