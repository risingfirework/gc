BEGIN;

ALTER TABLE issued_documents DROP COLUMN payload_json;

COMMIT;
