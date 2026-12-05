package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const maxRestoreExtractBytes = int64(32 << 30)

type runner struct {
	cfg     config
	baseCtx context.Context
	jobs    *jobStore
}

func (r *runner) startBackup(includeMedia, includeConfig, includeSecrets bool) *Job {
	id := newArtifactID(time.Now())
	job := r.jobs.create(id, "backup")
	go r.runBackup(id, includeMedia, includeConfig, includeSecrets)
	return job
}

func (r *runner) fail(id string, err error) {
	message := truncateText(sanitizeError(err, r.cfg), 1500)
	finished := time.Now().UTC()
	r.jobs.update(id, func(job *Job) {
		job.Status = "failed"
		job.Error = message
		job.FinishedAt = &finished
	})
}

func (r *runner) runBackup(id string, includeMedia, includeConfig, includeSecrets bool) {
	defer func() {
		if recovered := recover(); recovered != nil {
			r.fail(id, fmt.Errorf("panic saat backup: %v", recovered))
		}
	}()

	ctx, cancel := context.WithTimeout(r.baseCtx, 45*time.Minute)
	defer cancel()
	manifest, path, err := buildBackupArchive(ctx, r.cfg, id, includeMedia, includeConfig, includeSecrets)
	if err != nil {
		r.fail(id, err)
		return
	}
	checksum, size, err := sha256File(path)
	if err != nil {
		r.fail(id, err)
		return
	}
	artifact := Artifact{
		ID:             id,
		CreatedAt:      manifest.CreatedAt,
		SizeBytes:      size,
		SHA256:         checksum,
		IncludeMedia:   includeMedia,
		IncludeConfig:  includeConfig,
		IncludeSecrets: includeSecrets,
	}
	if err := writeArtifactMetadata(r.cfg.BackupDir, artifact); err != nil {
		r.fail(id, err)
		return
	}
	if _, err := cleanupRetention(r.cfg.BackupDir, r.cfg.Retention); err != nil {
		// Retensi gagal bukan alasan membuang backup yang baru berhasil dibuat.
		_ = err
	}
	finished := time.Now().UTC()
	r.jobs.update(id, func(job *Job) {
		job.Status = "completed"
		job.Backup = &artifact
		job.FinishedAt = &finished
	})
}

func (r *runner) startRestore(id string, source io.Reader) (*Job, error) {
	uploadPath := filepath.Join(r.cfg.BackupDir, ".upload-"+id+".zip")
	file, err := os.OpenFile(uploadPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	limited := io.LimitReader(source, r.cfg.MaxUploadBytes+1)
	written, copyErr := io.Copy(file, limited)
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(uploadPath)
		return nil, errors.Join(copyErr, closeErr)
	}
	if written > r.cfg.MaxUploadBytes {
		_ = os.Remove(uploadPath)
		return nil, fmt.Errorf("berkas backup melebihi batas %d byte", r.cfg.MaxUploadBytes)
	}
	job := r.jobs.create(id, "restore")
	go r.runRestore(id, uploadPath)
	return job, nil
}

func (r *runner) runRestore(id, uploadPath string) {
	defer func() {
		_ = os.Remove(uploadPath)
		if recovered := recover(); recovered != nil {
			r.fail(id, fmt.Errorf("panic saat restore: %v", recovered))
		}
	}()

	started := time.Now()
	ctx, cancel := context.WithTimeout(r.baseCtx, 90*time.Minute)
	defer cancel()

	manifest, dumpPath, cleanup, err := extractRestoreArchive(uploadPath)
	if err != nil {
		r.fail(id, err)
		return
	}
	defer cleanup()

	if err := runCommand(ctx, r.cfg.PgRestore, "--list", dumpPath); err != nil {
		r.fail(id, fmt.Errorf("dump tidak dapat dibaca: %w", err))
		return
	}

	recoveryName := "tka_recovery_" + time.Now().UTC().Format("20060102_150405") + "_" + randomHex(2)
	recoveryURL, err := withDatabase(r.cfg.DatabaseURL, recoveryName)
	if err != nil {
		r.fail(id, err)
		return
	}
	if err := runCommand(ctx, r.cfg.Psql, r.cfg.DatabaseURL, "-v", "ON_ERROR_STOP=1",
		"-c", `CREATE DATABASE "`+recoveryName+`"`); err != nil {
		r.fail(id, fmt.Errorf("gagal membuat database recovery: %w", err))
		return
	}

	if err := runCommand(ctx, r.cfg.PgRestore,
		"--dbname="+recoveryURL,
		"--exit-on-error",
		"--single-transaction",
		"--no-owner",
		"--no-privileges",
		dumpPath,
	); err != nil {
		_ = runCommand(context.Background(), r.cfg.Psql, r.cfg.DatabaseURL, "-v", "ON_ERROR_STOP=0",
			"-c", `DROP DATABASE IF EXISTS "`+recoveryName+`" WITH (FORCE)`)
		r.fail(id, err)
		return
	}

	tables, err := readTableCounts(ctx, r.cfg, recoveryURL)
	if err != nil {
		r.fail(id, err)
		return
	}

	result := &RestoreResult{
		RecoveryDatabase: recoveryName,
		Tables:           tables,
		DurationSeconds:  time.Since(started).Seconds(),
		UploadedBackupID: manifest.ID,
		BackupCreatedAt:  manifest.CreatedAt,
		MediaFiles:       manifest.MediaFiles,
		ConfigFiles:      manifest.ConfigFiles,
	}
	finished := time.Now().UTC()
	r.jobs.update(id, func(job *Job) {
		job.Status = "completed"
		job.Restore = result
		job.FinishedAt = &finished
	})
}

func extractRestoreArchive(path string) (Manifest, string, func(), error) {
	var manifest Manifest
	reader, err := zip.OpenReader(path)
	if err != nil {
		return manifest, "", func() {}, fmt.Errorf("berkas bukan ZIP yang valid: %w", err)
	}
	defer reader.Close()

	var manifestFile, dumpFile *zip.File
	for _, file := range reader.File {
		switch file.Name {
		case "manifest.json":
			manifestFile = file
		case "database.dump":
			dumpFile = file
		}
	}
	if manifestFile == nil || dumpFile == nil {
		return manifest, "", func() {}, errors.New("ZIP tidak berisi manifest.json dan database.dump")
	}
	manifestReader, err := manifestFile.Open()
	if err != nil {
		return manifest, "", func() {}, err
	}
	decodeErr := json.NewDecoder(io.LimitReader(manifestReader, 1<<20)).Decode(&manifest)
	_ = manifestReader.Close()
	if decodeErr != nil {
		return manifest, "", func() {}, fmt.Errorf("manifest.json tidak valid: %w", decodeErr)
	}
	if manifest.FormatVersion < 2 {
		return manifest, "", func() {}, fmt.Errorf("format backup %d tidak didukung", manifest.FormatVersion)
	}
	if !validArtifactID(manifest.ID) {
		return manifest, "", func() {}, errors.New("ID backup di manifest tidak valid")
	}
	if dumpFile.UncompressedSize64 > uint64(maxRestoreExtractBytes) {
		return manifest, "", func() {}, errors.New("dump di dalam ZIP terlalu besar")
	}

	workDir, err := os.MkdirTemp("", "tka-restore-")
	if err != nil {
		return manifest, "", func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(workDir) }
	dumpPath := filepath.Join(workDir, "database.dump")
	if err := extractVerifiedDump(dumpFile, dumpPath, manifest.DatabaseSHA256); err != nil {
		cleanup()
		return manifest, "", func() {}, err
	}
	return manifest, dumpPath, cleanup, nil
}

func extractVerifiedDump(file *zip.File, destination, expectedSHA string) error {
	source, err := file.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	target, err := os.OpenFile(destination, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	hasher := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(target, hasher), source)
	closeErr := target.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	actual := hex.EncodeToString(hasher.Sum(nil))
	if expectedSHA != "" && !strings.EqualFold(actual, expectedSHA) {
		return fmt.Errorf("checksum database tidak cocok (diharapkan %s, didapat %s)", expectedSHA, actual)
	}
	return nil
}

func withDatabase(rawURL, name string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("DATABASE_URL tidak valid: %w", err)
	}
	if parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" {
		return "", errors.New("DATABASE_URL bukan PostgreSQL")
	}
	parsed.Path = "/" + name
	return parsed.String(), nil
}

func readTableCounts(ctx context.Context, cfg config, databaseURL string) (map[string]int64, error) {
	query := `SELECT 'users', count(*) FROM users
UNION ALL SELECT 'packages', count(*) FROM packages
UNION ALL SELECT 'exams', count(*) FROM exams
UNION ALL SELECT 'user_exams', count(*) FROM user_exams
UNION ALL SELECT 'transactions', count(*) FROM transactions`
	cmd := exec.CommandContext(ctx, cfg.Psql, databaseURL, "-tA", "-F", "|", "-v", "ON_ERROR_STOP=1", "-c", query)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gagal menghitung tabel hasil restore: %w", err)
	}
	counts, err := parseCounts(string(output))
	if err != nil {
		return nil, err
	}
	return counts, nil
}

func parseCounts(output string) (map[string]int64, error) {
	counts := make(map[string]int64)
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 2)
		if len(parts) != 2 {
			continue
		}
		value, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("hasil hitung tabel tidak valid: %q", line)
		}
		counts[strings.TrimSpace(parts[0])] = value
	}
	return counts, nil
}

func sanitizeError(err error, cfg config) string {
	message := err.Error()
	for _, secret := range []string{cfg.DatabaseURL, cfg.Token} {
		if secret != "" {
			message = strings.ReplaceAll(message, secret, "***")
		}
	}
	return message
}
