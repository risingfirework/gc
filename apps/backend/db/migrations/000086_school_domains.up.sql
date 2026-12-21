BEGIN;

ALTER TABLE schools ADD COLUMN slug VARCHAR(63) UNIQUE;

CREATE TABLE school_domains (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON UPDATE CASCADE ON DELETE CASCADE,
    domain VARCHAR(253) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX school_domains_school_idx ON school_domains (school_id);

COMMIT;
