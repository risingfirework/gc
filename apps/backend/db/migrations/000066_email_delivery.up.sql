ALTER TABLE users
    ADD COLUMN email_verified_at TIMESTAMPTZ;

-- Akun yang sudah ada sebelum fitur verifikasi dianggap terverifikasi agar
-- tidak menerima pengingat yang tidak relevan.
UPDATE users
SET email_verified_at = COALESCE(created_at, NOW())
WHERE email_verified_at IS NULL;

CREATE TABLE email_verification_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash BYTEA NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX email_verification_tokens_user_idx ON email_verification_tokens(user_id, created_at DESC);
CREATE INDEX email_verification_tokens_active_idx ON email_verification_tokens(expires_at) WHERE used_at IS NULL;

CREATE TABLE email_settings (
    singleton BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (singleton),
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    provider VARCHAR(20) NOT NULL DEFAULT 'resend' CHECK (provider IN ('resend', 'smtp')),
    from_email VARCHAR(320) NOT NULL DEFAULT '',
    from_name VARCHAR(120) NOT NULL DEFAULT '',
    resend_api_key_encrypted BYTEA NOT NULL DEFAULT '',
    smtp_host VARCHAR(255) NOT NULL DEFAULT '',
    smtp_port VARCHAR(10) NOT NULL DEFAULT '587',
    smtp_username VARCHAR(320) NOT NULL DEFAULT '',
    smtp_password_encrypted BYTEA NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO email_settings(singleton) VALUES (TRUE) ON CONFLICT DO NOTHING;
