BEGIN;
DROP INDEX IF EXISTS teacher_cbt_payments_provider_session_uidx;
DROP INDEX IF EXISTS teacher_cbt_payments_invoice_uidx;
ALTER TABLE teacher_cbt_payments DROP COLUMN IF EXISTS paid_at, DROP COLUMN IF EXISTS expires_at, DROP COLUMN IF EXISTS provider_session_id, DROP COLUMN IF EXISTS payment_url, DROP COLUMN IF EXISTS invoice_number, DROP COLUMN IF EXISTS package_id;
DROP TABLE IF EXISTS cbt_access_packages;
COMMIT;
