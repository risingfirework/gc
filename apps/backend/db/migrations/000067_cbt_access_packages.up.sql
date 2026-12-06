BEGIN;

-- Paket akses dipisahkan dari kebijakan global agar admin dapat menawarkan
-- beberapa pilihan masa berlaku dengan harga masing-masing.
CREATE TABLE cbt_access_packages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price_amount BIGINT NOT NULL CHECK (price_amount > 0),
    currency CHAR(3) NOT NULL DEFAULT 'IDR',
    validity_days INTEGER NOT NULL CHECK (validity_days BETWEEN 1 AND 3650),
    sort_order INTEGER NOT NULL DEFAULT 0,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Pertahankan tarif lama sebagai paket awal agar upgrade tidak menghapus
-- konfigurasi yang telah digunakan.
INSERT INTO cbt_access_packages (name, price_amount, currency, validity_days, active)
SELECT 'Akses CBT', price_amount, currency, validity_days, TRUE
FROM cbt_access_settings
WHERE price_amount > 0;

ALTER TABLE teacher_cbt_payments
    ADD COLUMN package_id UUID REFERENCES cbt_access_packages(id) ON DELETE SET NULL,
    ADD COLUMN invoice_number VARCHAR(100),
    ADD COLUMN payment_url TEXT,
    ADD COLUMN provider_session_id VARCHAR(255),
    ADD COLUMN expires_at TIMESTAMPTZ,
    ADD COLUMN paid_at TIMESTAMPTZ;

CREATE UNIQUE INDEX teacher_cbt_payments_invoice_uidx ON teacher_cbt_payments(invoice_number) WHERE invoice_number IS NOT NULL;
CREATE UNIQUE INDEX teacher_cbt_payments_provider_session_uidx ON teacher_cbt_payments(provider_session_id) WHERE provider_session_id IS NOT NULL;

COMMIT;
