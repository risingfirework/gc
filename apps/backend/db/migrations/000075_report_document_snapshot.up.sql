BEGIN;

ALTER TABLE issued_documents
    ADD COLUMN payload_json JSONB NOT NULL DEFAULT '{}'::jsonb;

COMMIT;
