BEGIN;

-- Katalog paket langganan sekolah yang dapat dibeli sendiri oleh operator
-- setelah sekolahnya disetujui admin (alur B2C penuh).
CREATE TABLE school_packages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(120) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price_amount BIGINT NOT NULL CHECK (price_amount > 0),
    currency CHAR(3) NOT NULL DEFAULT 'IDR' CHECK (char_length(currency) = 3),
    validity_days INTEGER NOT NULL CHECK (validity_days BETWEEN 1 AND 3650),
    student_limit INTEGER NOT NULL CHECK (student_limit >= 0),
    teacher_limit INTEGER NOT NULL CHECK (teacher_limit >= 0),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_school_packages_active ON school_packages (active, sort_order, name);

-- Order pembelian/perpanjangan langganan oleh sekolah. Tiru pola
-- teacher_cbt_payments: invoice prefix SCH- dirutekan webhook payment ke
-- layanan billing sekolah, bukan ke tabel transaksi paket siswa.
CREATE TABLE school_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id UUID NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    package_id UUID REFERENCES school_packages(id) ON DELETE SET NULL,
    actor_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    package_name VARCHAR(120) NOT NULL,
    invoice_number VARCHAR(60) NOT NULL UNIQUE,
    amount BIGINT NOT NULL CHECK (amount >= 0),
    currency CHAR(3) NOT NULL DEFAULT 'IDR' CHECK (char_length(currency) = 3),
    validity_days INTEGER NOT NULL CHECK (validity_days BETWEEN 1 AND 3650),
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'paid', 'cancelled', 'expired')),
    payment_url TEXT NOT NULL DEFAULT '',
    provider_session_id VARCHAR(120) NOT NULL DEFAULT '',
    payment_method VARCHAR(30) NOT NULL DEFAULT '',
    expires_at TIMESTAMPTZ,
    paid_at TIMESTAMPTZ,
    period_start TIMESTAMPTZ,
    period_end TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_school_orders_school ON school_orders (school_id, created_at DESC);
CREATE INDEX idx_school_orders_pending ON school_orders (status, expires_at);

-- Jejak webhook untuk idempotensi order sekolah (payment_webhook_events milik
-- transaksi siswa tidak dapat dipakai karena FK-nya ke tabel transactions).
CREATE TABLE school_order_events (
    event_id VARCHAR(120) PRIMARY KEY,
    order_id UUID REFERENCES school_orders(id) ON DELETE SET NULL,
    invoice_number VARCHAR(60) NOT NULL,
    payload_sha256 CHAR(64) NOT NULL,
    status VARCHAR(30) NOT NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Katalog contoh (nonaktif): administrator cukup mengedit harga/batas lalu
-- mengaktifkannya, tanpa harus mengisi formulir dari nol.
INSERT INTO school_packages (name, description, price_amount, validity_days, student_limit, teacher_limit, active, sort_order) VALUES
    ('Basic Sekolah', 'Paket awal untuk sekolah kecil: hingga 200 siswa dan 20 guru selama 1 tahun. Aktifkan setelah harga disesuaikan.', 1250000, 365, 200, 20, FALSE, 10),
    ('Standard Sekolah', 'Paket menengah: hingga 600 siswa dan 60 guru selama 1 tahun. Aktifkan setelah harga disesuaikan.', 3500000, 365, 600, 60, FALSE, 20),
    ('Premium Sekolah', 'Paket besar: hingga 2000 siswa dan 150 guru selama 1 tahun. Aktifkan setelah harga disesuaikan.', 9000000, 365, 2000, 150, FALSE, 30);

COMMIT;
