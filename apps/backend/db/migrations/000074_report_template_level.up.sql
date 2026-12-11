BEGIN;

ALTER TABLE issued_documents
    ADD COLUMN school_level VARCHAR(8) NOT NULL DEFAULT 'SD'
        CONSTRAINT issued_documents_school_level_check CHECK (school_level IN ('SD', 'SMP', 'SMA', 'SMK'));

COMMIT;
