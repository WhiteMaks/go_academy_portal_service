-- Пакетный режим снят с продукта: профили переводим на разовое.
UPDATE root.athlete_billing_profiles
SET billing_mode = 'single_session'::root.billing_mode,
    updated_at = now()
WHERE billing_mode = 'session_package'::root.billing_mode;