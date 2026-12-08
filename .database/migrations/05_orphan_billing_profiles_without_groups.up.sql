-- EPIC-RMCB-001: спортсмены без групп не должны иметь billing-profile (исторический мусор после remove_group_member).
-- Исключение: осознанный exempt без группы (is_exempt + pricing_group_id IS NULL) — не трогаем.
DELETE FROM root.athlete_billing_profiles abp
WHERE NOT EXISTS (
	SELECT 1 FROM root.group_members gm WHERE gm.athlete_id = abp.athlete_id
)
AND NOT (abp.is_exempt AND abp.pricing_group_id IS NULL);