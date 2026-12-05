package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidArtifactID(t *testing.T) {
	if !validArtifactID("tka-20261205T120000Z-ab12cd") {
		t.Fatal("id yang sah ditolak")
	}
	for _, id := range []string{"", "tka-20261205T120000Z-ab12c", "../etc/passwd", "tka-20261205T120000Z-AB12CD", "restore-20261205T120000Z-ab12cd"} {
		if validArtifactID(id) {
			t.Fatalf("id tidak sah diterima: %q", id)
		}
	}
}

func TestRetentionKeepsNewest(t *testing.T) {
	dir := t.TempDir()
	older := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	newer := older.Add(24 * time.Hour)
	for _, item := range []Artifact{
		{ID: "tka-20261201T000000Z-aaaaaa", CreatedAt: older},
		{ID: "tka-20261202T000000Z-bbbbbb", CreatedAt: newer},
	} {
		if err := os.WriteFile(artifactPath(dir, item.ID), []byte("zip"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := writeArtifactMetadata(dir, item); err != nil {
			t.Fatal(err)
		}
	}
	removed, err := cleanupRetention(dir, 1)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("yang dihapus = %d, ingin 1", removed)
	}
	if _, err := os.Stat(artifactPath(dir, "tka-20261202T000000Z-bbbbbb")); err != nil {
		t.Fatalf("backup terbaru ikut terhapus: %v", err)
	}
	if _, err := os.Stat(artifactPath(dir, "tka-20261201T000000Z-aaaaaa")); !os.IsNotExist(err) {
		t.Fatal("backup lama masih ada")
	}
}

func TestConfigEntriesSkipSecretsByDefault(t *testing.T) {
	root := t.TempDir()
	for _, relative := range []string{"docker-compose.prod.yml", "secrets/jwt_secret.txt", "deploy/nginx/certs/privkey.pem", "scripts/backup-db.sh"} {
		path := filepath.Join(root, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("isi"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := config{ProjectDir: root}

	without, err := configEntries(cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, entry := range without {
		names[entry.name] = true
	}
	if !names["config/docker-compose.prod.yml"] || !names["config/scripts/backup-db.sh"] {
		t.Fatalf("konfigurasi biasa hilang: %#v", names)
	}
	if names["config/secrets/jwt_secret.txt"] || names["config/deploy/nginx/certs/privkey.pem"] {
		t.Fatalf("rahasia ikut tanpa diminta: %#v", names)
	}

	withSecrets, err := configEntries(cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	foundSecret := false
	for _, entry := range withSecrets {
		if entry.name == "config/secrets/jwt_secret.txt" {
			foundSecret = true
		}
	}
	if !foundSecret {
		t.Fatal("rahasia tidak ikut saat diminta")
	}
}

func TestArchiveMediaSkipsSymlinks(t *testing.T) {
	media := t.TempDir()
	if err := os.WriteFile(filepath.Join(media, "gambar.png"), []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(media, "gambar.png"), filepath.Join(media, "tautan.png")); err != nil {
		t.Skip("symlink tidak didukung di lingkungan ini")
	}
	destination := filepath.Join(t.TempDir(), "media.tar.gz")
	files, size, err := archiveMedia(media, destination)
	if err != nil {
		t.Fatal(err)
	}
	if files != 1 || size != 3 {
		t.Fatalf("files=%d size=%d, ingin hanya berkas biasa", files, size)
	}
}

func TestParseCounts(t *testing.T) {
	counts, err := parseCounts("users|12\npackages|3\n\n")
	if err != nil {
		t.Fatal(err)
	}
	if counts["users"] != 12 || counts["packages"] != 3 {
		t.Fatalf("hasil tidak sesuai: %#v", counts)
	}
	if _, err := parseCounts("users|bukan-angka"); err == nil {
		t.Fatal("angka tidak valid harus ditolak")
	}
}

func TestWithDatabaseReplacesName(t *testing.T) {
	got, err := withDatabase("postgres://tka:rahasia@postgres:5432/tka?sslmode=disable", "tka_recovery_1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "/tka_recovery_1?") || strings.Contains(got, "/tka?") {
		t.Fatalf("nama database tidak terganti: %s", got)
	}
	if _, err := withDatabase("mysql://localhost/tka", "lain"); err == nil {
		t.Fatal("skema selain postgres harus ditolak")
	}
}

func TestSanitizeErrorRedactsSecrets(t *testing.T) {
	cfg := config{DatabaseURL: "postgres://tka:sangat-rahasia@postgres:5432/tka", Token: "token-rahasia-yang-panjang"}
	message := sanitizeError(os.ErrInvalid, cfg)
	if strings.Contains(message, "sangat-rahasia") || strings.Contains(message, "token-rahasia") {
		t.Fatalf("rahasia bocor di pesan error: %s", message)
	}
}

func TestUploadTimeoutBounds(t *testing.T) {
	small := config{MaxUploadBytes: 1 << 20}
	if got := small.uploadTimeout(); got != 420*time.Second {
		t.Fatalf("batas bawah = %s", got)
	}
	huge := config{MaxUploadBytes: 1 << 40}
	if got := huge.uploadTimeout(); got > 7*time.Hour {
		t.Fatalf("batas atas terlalu longgar: %s", got)
	}
}

func TestJobStoreDropsFinishedJobs(t *testing.T) {
	store := newJobStore()
	first := store.create("pertama", "backup")
	store.update(first.ID, func(job *Job) { job.Status = "completed" })
	for index := 0; index < 70; index++ {
		store.create(newArtifactID(time.Now().Add(time.Duration(index)*time.Second)), "backup")
	}
	if _, ok := store.get(first.ID); ok {
		t.Fatal("pekerjaan lama yang sudah selesai seharusnya dibuang")
	}
	_ = context.Background()
}
