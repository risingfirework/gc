-- Pendaftaran sekolah mandiri (self-service) memakai status awal 'pending'
-- sampai disetujui owner/admin lewat panel langganan sekolah.
ALTER TABLE schools DROP CONSTRAINT schools_status_check;
ALTER TABLE schools ADD CONSTRAINT schools_status_check
    CHECK (status IN ('pending', 'active', 'suspended', 'archived'));
