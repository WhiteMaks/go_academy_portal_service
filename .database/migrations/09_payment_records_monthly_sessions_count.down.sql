UPDATE root.payment_records
SET sessions_count = NULL
WHERE kind = 'monthly'::root.payment_kind;