ALTER TABLE payment_provider_settings
    ADD COLUMN payment_environment VARCHAR(20) NOT NULL DEFAULT 'sandbox'
    CHECK (payment_environment IN ('sandbox', 'production'));