package main

import "time"

// Artifact adalah metadata satu berkas backup yang tersimpan di server.
type Artifact struct {
	ID             string    `json:"id"`
	CreatedAt      time.Time `json:"created_at"`
	SizeBytes      int64     `json:"size_bytes"`
	SHA256         string    `json:"sha256"`
	IncludeMedia   bool      `json:"include_media"`
	IncludeConfig  bool      `json:"include_config"`
	IncludeSecrets bool      `json:"include_secrets"`
}

// Manifest ikut disimpan di dalam ZIP agar backup bisa diverifikasi saat diunggah
// kembali, termasuk ketika berkas metadata di server hilang.
type Manifest struct {
	FormatVersion  int       `json:"format_version"`
	ID             string    `json:"id"`
	CreatedAt      time.Time `json:"created_at"`
	AppRelease     string    `json:"app_release,omitempty"`
	AppDomain      string    `json:"app_domain,omitempty"`
	DatabaseSHA256 string    `json:"database_sha256"`
	DatabaseBytes  int64     `json:"database_bytes"`
	MediaFiles     int       `json:"media_files"`
	MediaBytes     int64     `json:"media_bytes"`
	ConfigFiles    int       `json:"config_files"`
	IncludeMedia   bool      `json:"include_media"`
	IncludeConfig  bool      `json:"include_config"`
	IncludeSecrets bool      `json:"include_secrets"`
}

// RestoreResult menjelaskan hasil restore ke database recovery.
type RestoreResult struct {
	RecoveryDatabase string           `json:"recovery_database"`
	Tables           map[string]int64 `json:"tables"`
	DurationSeconds  float64          `json:"duration_seconds"`
	UploadedBackupID string           `json:"uploaded_backup_id"`
	BackupCreatedAt  time.Time        `json:"backup_created_at"`
	MediaFiles       int              `json:"media_files"`
	ConfigFiles      int              `json:"config_files"`
}

// Job melacak pekerjaan backup/restore yang berjalan di latar belakang.
type Job struct {
	ID         string         `json:"id"`
	Kind       string         `json:"kind"`
	Status     string         `json:"status"`
	Error      string         `json:"error,omitempty"`
	Backup     *Artifact      `json:"backup,omitempty"`
	Restore    *RestoreResult `json:"restore,omitempty"`
	StartedAt  time.Time      `json:"started_at"`
	FinishedAt *time.Time     `json:"finished_at,omitempty"`
}

type createBackupRequest struct {
	IncludeMedia   *bool `json:"include_media"`
	IncludeConfig  *bool `json:"include_config"`
	IncludeSecrets *bool `json:"include_secrets"`
}

type statusResponse struct {
	Available         bool       `json:"available"`
	Retention         int        `json:"retention"`
	BackupDirSizeByte int64      `json:"backup_dir_size_bytes"`
	LastBackup        *Artifact  `json:"last_backup,omitempty"`
	Backups           []Artifact `json:"backups"`
}
