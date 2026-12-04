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

type PaymentSettingsRepository struct{ db *pgxpool.Pool }

func NewPaymentSettingsRepository(db *pgxpool.Pool) *PaymentSettingsRepository {
	return &PaymentSettingsRepository{db: db}
}

func (r *PaymentSettingsRepository) GetPaymentSettings(ctx context.Context) (*domain.EncryptedPaymentSettings, error) {
	var item domain.EncryptedPaymentSettings
	err := r.db.QueryRow(ctx, `SELECT provider,merchant_code,secret_key_encrypted,webhook_token_encrypted,base_url,callback_url,success_redirect_url,failure_redirect_url,payment_environment,updated_at
		FROM payment_provider_settings WHERE singleton=TRUE`).Scan(
		&item.Provider, &item.MerchantCode, &item.SecretKeyCiphertext, &item.WebhookTokenCiphertext, &item.BaseURL,
		&item.CallbackURL, &item.SuccessRedirectURL, &item.FailureRedirectURL, &item.PaymentEnvironment, &item.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrPaymentSettingsNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("payment settings: %w", err)
	}
	return &item, nil
}

func (r *PaymentSettingsRepository) UpsertPaymentSettings(ctx context.Context, settings *domain.EncryptedPaymentSettings) error {
	var updatedAt time.Time
	err := r.db.QueryRow(ctx, `UPDATE payment_provider_settings
		SET provider=$1,merchant_code=$2,secret_key_encrypted=$3,webhook_token_encrypted=$4,
			base_url=$5,callback_url=$6,success_redirect_url=$7,failure_redirect_url=$8,payment_environment=$9,updated_at=NOW()
		WHERE singleton=TRUE RETURNING updated_at`,
		settings.Provider, settings.MerchantCode, nonNullBytes(settings.SecretKeyCiphertext), nonNullBytes(settings.WebhookTokenCiphertext), settings.BaseURL,
		settings.CallbackURL, settings.SuccessRedirectURL, settings.FailureRedirectURL, settings.PaymentEnvironment).Scan(&updatedAt)
	if err != nil {
		return fmt.Errorf("upsert payment settings: %w", err)
	}
	settings.UpdatedAt = updatedAt
	return nil
}

// nonNullBytes memetakan ciphertext nil ke bytea kosong. Kolom *_encrypted
// bersifat NOT NULL, sedangkan provider seperti Duitku tidak memakai webhook
// token sehingga nilai terenkripsinya memang kosong.
func nonNullBytes(value []byte) []byte {
	if value == nil {
		return []byte{}
	}
	return value
}
