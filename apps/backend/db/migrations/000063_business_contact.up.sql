ALTER TABLE site_settings
    ADD COLUMN support_phone VARCHAR(40) NOT NULL DEFAULT '',
    ADD COLUMN business_address VARCHAR(500) NOT NULL DEFAULT '';
