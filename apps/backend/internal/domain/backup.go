package domain

import (
	"context"
	"errors"
	"io"
	"time"
)

var (
	// ErrBackupUnavailable dikembalikan bila BACKUP_SERVICE_URL belum diatur.
	ErrBackupUnavailable = errors.New("layanan backup belum dikonfigurasi")
	ErrBackupNotFound    = errors.New("backup tidak ditemukan")
	ErrBackupTooLarge    = errors.New("berkas backup terlalu besar")
)

// BackupArtifact adalah metadata satu berkas backup di server.
type BackupArtifact struct {
	ID             string    `json:"id"`
	CreatedAt      time.Time `json:"created_at"`
	SizeBytes      int64     `json:"size_bytes"`
	SHA256         string    `json:"sha256"`
	IncludeMedia   bool      `json:"include_media"`
	IncludeConfig  bool      `json:"include_config"`
	IncludeSecrets bool      `json:"include_secrets"`
}

type BackupRestoreResult struct {
	RecoveryDatabase string           `json:"recovery_database"`
	Tables           map[string]int64 `json:"tables"`
	DurationSeconds  float64          `json:"duration_seconds"`
	UploadedBackupID string           `json:"uploaded_backup_id"`
	BackupCreatedAt  time.Time        `json:"backup_created_at"`
	MediaFiles       int              `json:"media_files"`
	ConfigFiles      int              `json:"config_files"`
}

type BackupJob struct {
	ID         string               `json:"id"`
	Kind       string               `json:"kind"`
	Status     string               `json:"status"`
	Error      string               `json:"error,omitempty"`
	Backup     *BackupArtifact      `json:"backup,omitempty"`
	Restore    *BackupRestoreResult `json:"restore,omitempty"`
	StartedAt  time.Time            `json:"started_at"`
	FinishedAt *time.Time           `json:"finished_at,omitempty"`
}

type BackupStatus struct {
	Available         bool             `json:"available"`
	Reason            string           `json:"reason,omitempty"`
	Retention         int              `json:"retention"`
	BackupDirSizeByte int64            `json:"backup_dir_size_bytes"`
	LastBackup        *BackupArtifact  `json:"last_backup,omitempty"`
	Backups           []BackupArtifact `json:"backups"`
}

type BackupCreateRequest struct {
	IncludeMedia   bool `json:"include_media"`
	IncludeConfig  bool `json:"include_config"`
	IncludeSecrets bool `json:"include_secrets"`
}

type BackupService interface {
	Status(ctx context.Context) (*BackupStatus, error)
	Create(ctx context.Context, input BackupCreateRequest) (*BackupJob, error)
	Delete(ctx context.Context, id string) error
	Download(ctx context.Context, id string) (io.ReadCloser, error)
	Restore(ctx context.Context, filename string, body io.Reader) (*BackupJob, error)
	Job(ctx context.Context, id string) (*BackupJob, error)
}
