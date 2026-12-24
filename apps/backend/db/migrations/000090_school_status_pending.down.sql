ALTER TABLE schools DROP CONSTRAINT schools_status_check;
ALTER TABLE schools ADD CONSTRAINT schools_status_check
    CHECK (status IN ('active', 'suspended', 'archived'));
