-- Расширение overview для бейджей головной FIFO-пачки (frontend M12S).

DROP TYPE IF EXISTS root.payments_overview_row_v1 CASCADE;

CREATE TYPE root.payments_overview_row_v1 AS (
	segment                      TEXT,
	athlete_id                   BIGINT,
	last_name                    VARCHAR(100),
	first_name                   VARCHAR(100),
	patronymic                   VARCHAR(100),
	pricing_group_id             BIGINT,
	pricing_group_name           VARCHAR(120),
	billing_mode                 root.billing_mode,
	sessions_remaining           INTEGER,
	training_access_when_in_debt root.training_access_when_in_debt,
	active_batches_count         INTEGER,
	activity_status              root.athlete_activity_status,
	head_subscription_type       root.athlete_subscription_type,
	head_sessions_remaining      INTEGER,
	head_sessions_total          INTEGER
);