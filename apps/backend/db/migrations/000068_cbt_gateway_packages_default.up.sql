BEGIN;

-- Pastikan mode berbayar selalu memiliki setidaknya satu paket yang dapat dibeli.
-- Paket ini hanya dibuat bila nama tersebut belum dipakai agar migration aman
-- terhadap database yang sudah lebih dahulu dikonfigurasi admin.
INSERT INTO cbt_access_packages (name, description, price_amount, currency, validity_days, sort_order, active)
SELECT 'Paket CBT 3 Bulan', 'Akses CBT selama 90 hari.', 35000, 'IDR', 90,
       COALESCE((SELECT MAX(sort_order) + 1 FROM cbt_access_packages), 0), TRUE
WHERE NOT EXISTS (
    SELECT 1
    FROM cbt_access_packages
    WHERE name = 'Paket CBT 3 Bulan' AND active = TRUE
);

-- CBT guru dijual sebagai paket gateway; konfigurasi transfer/manual lama tidak
-- lagi menjadi alur utama pada panel admin.
UPDATE cbt_access_settings
SET access_mode='paid', payment_mode='gateway', price_amount=0, validity_days=0, updated_at=now()
WHERE id=1;
COMMIT;
