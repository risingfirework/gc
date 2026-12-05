package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const maxConfigFileBytes = 64 << 20

func runCommand(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s gagal: %w: %s", filepath.Base(name), err, truncateText(strings.TrimSpace(stderr.String()), 4000))
	}
	return nil
}

func dumpDatabase(ctx context.Context, cfg config, destination string) error {
	if err := runCommand(ctx, cfg.PgDump,
		"--dbname="+cfg.DatabaseURL,
		"--format=custom",
		"--compress=zstd:9",
		"--no-owner",
		"--no-privileges",
		"--file="+destination,
	); err != nil {
		return err
	}
	if err := runCommand(ctx, cfg.PgRestore, "--list", destination); err != nil {
		return fmt.Errorf("validasi dump gagal: %w", err)
	}
	return nil
}

// archiveMedia membuat media.tar.gz dari folder unggahan. Simbolik dan direktori
// dilewati; hanya berkas biasa yang disalin ke dalam arsip.
func archiveMedia(mediaDir, destination string) (files int, bytes int64, err error) {
	file, err := os.Create(destination)
	if err != nil {
		return 0, 0, err
	}
	defer func() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}()
	compressor := gzip.NewWriter(file)
	defer compressor.Close()
	writer := tar.NewWriter(compressor)
	defer writer.Close()

	walkErr := filepath.WalkDir(mediaDir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			if os.IsNotExist(walkErr) {
				return nil
			}
			return walkErr
		}
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			return nil
		}
		relative, err := filepath.Rel(mediaDir, path)
		if err != nil || strings.HasPrefix(relative, "..") {
			return nil
		}
		header := &tar.Header{
			Name:    "media/" + filepath.ToSlash(relative),
			Mode:    0o644,
			Size:    info.Size(),
			ModTime: info.ModTime().UTC(),
		}
		if err := writer.WriteHeader(header); err != nil {
			return err
		}
		source, err := os.Open(path)
		if err != nil {
			return err
		}
		written, copyErr := io.Copy(writer, source)
		closeErr := source.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		files++
		bytes += written
		return nil
	})
	if walkErr != nil && !os.IsNotExist(walkErr) {
		err = walkErr
	}
	return files, bytes, err
}

type configEntry struct {
	name string
	path string
}

func configEntries(cfg config, includeSecrets bool) ([]configEntry, error) {
	root := cfg.ProjectDir
	files := []string{
		".env.production",
		".env.production.example",
		"docker-compose.prod.yml",
		"docker-compose.yml",
		"README.md",
	}
	directories := []string{"deploy", "scripts", "docs"}
	if includeSecrets {
		directories = append(directories, "secrets")
	}

	entries := make([]configEntry, 0, 64)
	appendFile := func(relative string) {
		absolute := filepath.Join(root, filepath.FromSlash(relative))
		info, err := os.Stat(absolute)
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxConfigFileBytes {
			return
		}
		entries = append(entries, configEntry{name: "config/" + relative, path: absolute})
	}

	for _, relative := range files {
		appendFile(relative)
	}
	for _, directory := range directories {
		base := filepath.Join(root, directory)
		walkErr := filepath.WalkDir(base, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				if os.IsNotExist(walkErr) {
					return nil
				}
				return walkErr
			}
			if entry.IsDir() {
				name := entry.Name()
				if name == ".git" || name == "node_modules" || name == ".cache" {
					return filepath.SkipDir
				}
				relative, relErr := filepath.Rel(root, path)
				if relErr != nil {
					return nil
				}
				slash := filepath.ToSlash(relative)
				if !includeSecrets && strings.HasPrefix(slash, "deploy/nginx/certs") {
					return filepath.SkipDir
				}
				return nil
			}
			if entry.Type()&os.ModeSymlink != 0 {
				return nil
			}
			info, err := entry.Info()
			if err != nil || !info.Mode().IsRegular() || info.Size() > maxConfigFileBytes {
				return nil
			}
			relative, relErr := filepath.Rel(root, path)
			if relErr != nil {
				return nil
			}
			slash := filepath.ToSlash(relative)
			if !includeSecrets && (strings.HasPrefix(slash, "secrets/") || strings.HasPrefix(slash, "deploy/nginx/certs/")) {
				return nil
			}
			entries = append(entries, configEntry{name: "config/" + slash, path: path})
			return nil
		})
		if walkErr != nil && !os.IsNotExist(walkErr) {
			return nil, walkErr
		}
	}
	return entries, nil
}

func addFileToZip(writer *zip.Writer, name, path string, method uint16) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return 0, err
	}
	header.Name = name
	header.Method = method
	header.Modified = info.ModTime().UTC()
	header.SetMode(0o600)
	target, err := writer.CreateHeader(header)
	if err != nil {
		return 0, err
	}
	source, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer source.Close()
	return io.Copy(target, source)
}

// buildBackupArchive menghasilkan satu ZIP lengkap dan mengembalikan manifest-nya.
// ZIP ditulis ke berkas sementara lalu di-rename agar tidak pernah tampil setengah jadi.
func buildBackupArchive(ctx context.Context, cfg config, id string, includeMedia, includeConfig, includeSecrets bool) (Manifest, string, error) {
	manifest := Manifest{
		FormatVersion:  2,
		ID:             id,
		CreatedAt:      time.Now().UTC(),
		AppRelease:     cfg.AppRelease,
		AppDomain:      cfg.AppDomain,
		IncludeMedia:   includeMedia,
		IncludeConfig:  includeConfig,
		IncludeSecrets: includeSecrets,
	}
	workDir, err := os.MkdirTemp(cfg.BackupDir, ".work-"+id+"-")
	if err != nil {
		return manifest, "", err
	}
	defer os.RemoveAll(workDir)

	dumpPath := filepath.Join(workDir, "database.dump")
	dumpCtx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	if err := dumpDatabase(dumpCtx, cfg, dumpPath); err != nil {
		return manifest, "", err
	}
	if manifest.DatabaseSHA256, manifest.DatabaseBytes, err = sha256File(dumpPath); err != nil {
		return manifest, "", err
	}

	var mediaPath string
	if includeMedia {
		mediaPath = filepath.Join(workDir, "media.tar.gz")
		files, bytes, err := archiveMedia(cfg.MediaDir, mediaPath)
		if err != nil {
			return manifest, "", err
		}
		manifest.MediaFiles = files
		manifest.MediaBytes = bytes
	}

	tempZip, err := os.CreateTemp(cfg.BackupDir, ".backup-"+id+"-*.partial")
	if err != nil {
		return manifest, "", err
	}
	tempZipPath := tempZip.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tempZipPath)
		}
	}()

	zipWriter := zip.NewWriter(tempZip)
	if _, err := addFileToZip(zipWriter, "database.dump", dumpPath, zip.Store); err != nil {
		_ = zipWriter.Close()
		_ = tempZip.Close()
		return manifest, "", err
	}
	if includeMedia {
		if _, err := addFileToZip(zipWriter, "media.tar.gz", mediaPath, zip.Store); err != nil {
			_ = zipWriter.Close()
			_ = tempZip.Close()
			return manifest, "", err
		}
	}
	if includeConfig {
		entries, err := configEntries(cfg, includeSecrets)
		if err != nil {
			_ = zipWriter.Close()
			_ = tempZip.Close()
			return manifest, "", err
		}
		for _, entry := range entries {
			if _, err := addFileToZip(zipWriter, entry.name, entry.path, zip.Deflate); err != nil {
				_ = zipWriter.Close()
				_ = tempZip.Close()
				return manifest, "", err
			}
		}
		manifest.ConfigFiles = len(entries)
	}
	manifestPayload, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		_ = zipWriter.Close()
		_ = tempZip.Close()
		return manifest, "", err
	}
	manifestEntry, err := zipWriter.Create("manifest.json")
	if err != nil {
		_ = zipWriter.Close()
		_ = tempZip.Close()
		return manifest, "", err
	}
	if _, err := manifestEntry.Write(manifestPayload); err != nil {
		_ = zipWriter.Close()
		_ = tempZip.Close()
		return manifest, "", err
	}
	if err := zipWriter.Close(); err != nil {
		_ = tempZip.Close()
		return manifest, "", err
	}
	if err := tempZip.Sync(); err != nil {
		_ = tempZip.Close()
		return manifest, "", err
	}
	if err := tempZip.Close(); err != nil {
		return manifest, "", err
	}
	finalPath := artifactPath(cfg.BackupDir, id)
	if err := os.Rename(tempZipPath, finalPath); err != nil {
		return manifest, "", err
	}
	committed = true
	return manifest, finalPath, nil
}
