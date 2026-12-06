ALTER TABLE site_settings
    ADD COLUMN minimum_sell_package_price INTEGER NOT NULL DEFAULT 5000
    CHECK (minimum_sell_package_price >= 0);
