BEGIN;

-- "Akun" dalam model harga sekolah = akun GURU; siswa tidak dibatasi.
-- Add-on menambah kuota guru/memperpanjang masa berlaku di atas paket dasar.
ALTER TABLE school_packages
    ADD COLUMN package_kind VARCHAR(10) NOT NULL DEFAULT 'base'
        CHECK (package_kind IN ('base', 'addon'));

ALTER TABLE school_orders
    ADD COLUMN package_kind VARCHAR(10) NOT NULL DEFAULT 'base'
        CHECK (package_kind IN ('base', 'addon'));

-- Ganti paket contoh nonaktif dengan katalog komersial sesungguhnya.
DELETE FROM school_packages;

INSERT INTO school_packages (name, description, price_amount, validity_days, student_limit, teacher_limit, package_kind, active, sort_order) VALUES
    ('Sekolah 12 Guru - 6 Bulan', 'Portal sekolah dengan 12 akun guru, siswa tidak dibatasi, berlaku 6 bulan.', 1000000, 182, 999999, 12, 'base', TRUE, 10),
    ('Sekolah 24 Guru - 12 Bulan', 'Portal sekolah dengan 24 akun guru, siswa tidak dibatasi, berlaku 12 bulan.', 2000000, 365, 999999, 24, 'base', TRUE, 20),
    ('Add-on 10 Guru - 6 Bulan', 'Tambahan 10 akun guru selama 6 bulan di atas paket aktif.', 500000, 182, 0, 10, 'addon', TRUE, 30),
    ('Add-on 10 Guru - 12 Bulan', 'Tambahan 10 akun guru selama 12 bulan di atas paket aktif.', 1000000, 365, 0, 10, 'addon', TRUE, 40);

COMMIT;
