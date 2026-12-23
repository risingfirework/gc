BEGIN;

DROP TABLE school_subscription_events;
ALTER TABLE site_settings DROP COLUMN help_content;

COMMIT;
