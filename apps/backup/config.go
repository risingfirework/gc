package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type config struct {
	Addr           string
	BackupDir      string
	DatabaseURL    string
	Token          string
	MediaDir       string
	ProjectDir     string
	AppRelease     string
	AppDomain      string
	Retention      int
	MaxUploadBytes int64
	PgDump         string
	PgRestore      string
	Psql           string
}

func loadConfig() (config, error) {
	cfg := config{
		Addr:        env("BACKUP_ADDR", ":8080"),
		BackupDir:   env("BACKUP_DIR", "/var/backups/tka"),
		MediaDir:    env("MEDIA_DIR", "/data/media"),
		ProjectDir:  env("PROJECT_DIR", "/project"),
		AppRelease:  strings.TrimSpace(os.Getenv("APP_RELEASE")),
		AppDomain:   strings.TrimSpace(os.Getenv("APP_DOMAIN")),
		Retention:   14,
		PgDump:      env("PG_DUMP", "pg_dump"),
		PgRestore:   env("PG_RESTORE", "pg_restore"),
		Psql:        env("PSQL", "psql"),
		DatabaseURL: "",
		Token:       "",
	}

	var err error
	if cfg.DatabaseURL, err = secretValue("DATABASE_URL"); err != nil {
		return config{}, err
	}
	if cfg.Token, err = secretValue("BACKUP_TOKEN"); err != nil {
		return config{}, err
	}
	if raw := strings.TrimSpace(os.Getenv("BACKUP_RETENTION")); raw != "" {
		value, parseErr := strconv.Atoi(raw)
		if parseErr != nil || value < 1 || value > 365 {
			return config{}, fmt.Errorf("BACKUP_RETENTION harus antara 1 dan 365")
		}
		cfg.Retention = value
	}
	cfg.MaxUploadBytes = 8 << 30
	if raw := strings.TrimSpace(os.Getenv("BACKUP_MAX_UPLOAD_BYTES")); raw != "" {
		value, parseErr := strconv.ParseInt(raw, 10, 64)
		if parseErr != nil || value < 1<<20 {
			return config{}, fmt.Errorf("BACKUP_MAX_UPLOAD_BYTES tidak valid")
		}
		cfg.MaxUploadBytes = value
	}
	if cfg.DatabaseURL == "" {
		return config{}, fmt.Errorf("DATABASE_URL wajib diisi")
	}
	if len(cfg.Token) < 32 {
		return config{}, fmt.Errorf("BACKUP_TOKEN minimal 32 karakter")
	}
	return cfg, nil
}

// uploadTimeout memberi cukup waktu untuk mengunggah berkas sebesar batas
// maksimum dengan asumsi koneksi internal minimal 1 MB/detik, plus cadangan.
func (c config) uploadTimeout() time.Duration {
	seconds := c.MaxUploadBytes / (1 << 20)
	if seconds < 300 {
		seconds = 300
	}
	if seconds > 6*3600 {
		seconds = 6 * 3600
	}
	return time.Duration(seconds+120) * time.Second
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

// secretValue mendukung Docker secret (KEY_FILE) dan environment biasa (KEY).
func secretValue(key string) (string, error) {
	if path := strings.TrimSpace(os.Getenv(key + "_FILE")); path != "" {
		contents, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("baca %s_FILE: %w", key, err)
		}
		return strings.TrimSpace(string(contents)), nil
	}
	return strings.TrimSpace(os.Getenv(key)), nil
}
