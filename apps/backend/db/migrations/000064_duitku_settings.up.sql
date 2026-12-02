ALTER TABLE payment_provider_settings
    ADD COLUMN merchant_code VARCHAR(40) NOT NULL DEFAULT '',
    ADD COLUMN callback_url VARCHAR(600) NOT NULL DEFAULT '';
