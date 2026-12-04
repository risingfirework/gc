package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tka/apps/backend/internal/domain"
)

type EmailSettingsRepository struct{ db *pgxpool.Pool }

func NewEmailSettingsRepository(db *pgxpool.Pool) *EmailSettingsRepository {
	return &EmailSettingsRepository{db: db}
}

func (r *EmailSettingsRepository) GetEmailSettings(ctx context.Context) (*domain.EncryptedEmailSettings, error) {
	var item domain.EncryptedEmailSettings
	err := r.db.QueryRow(ctx, `SELECT enabled,provider,from_email,from_name,resend_api_key_encrypted,
			smtp_host,smtp_port,smtp_username,smtp_password_encrypted,updated_at
		FROM email_settings WHERE singleton=TRUE`).Scan(
		&item.Enabled, &item.Provider, &item.FromEmail, &item.FromName, &item.ResendAPIKeyCiphertext,
		&item.SMTPHost, &item.SMTPPort, &item.SMTPUsername, &item.SMTPPasswordCiphertext, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrEmailSettingsNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("email settings: %w", err)
	}
	return &item, nil
}

func (r *EmailSettingsRepository) UpsertEmailSettings(ctx context.Context, settings *domain.EncryptedEmailSettings) error {
	var updatedAt time.Time
	err := r.db.QueryRow(ctx, `UPDATE email_settings
		SET enabled=$1,provider=$2,from_email=$3,from_name=$4,resend_api_key_encrypted=$5,
			smtp_host=$6,smtp_port=$7,smtp_username=$8,smtp_password_encrypted=$9,updated_at=NOW()
		WHERE singleton=TRUE RETURNING updated_at`,
		settings.Enabled, settings.Provider, settings.FromEmail, settings.FromName, nonNullBytes(settings.ResendAPIKeyCiphertext),
		settings.SMTPHost, settings.SMTPPort, settings.SMTPUsername, nonNullBytes(settings.SMTPPasswordCiphertext)).Scan(&updatedAt)
	if err != nil {
		return fmt.Errorf("upsert email settings: %w", err)
	}
	settings.UpdatedAt = updatedAt
	return nil
}

var _ domain.EmailSettingsStore = (*EmailSettingsRepository)(nil)
