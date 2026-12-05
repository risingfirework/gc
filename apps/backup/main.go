package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg, err := loadConfig()
	if err != nil {
		logger.Error("konfigurasi backup tidak valid", "error", err)
		os.Exit(1)
	}
	for _, binary := range []string{cfg.PgDump, cfg.PgRestore, cfg.Psql} {
		if _, err := exec.LookPath(binary); err != nil {
			logger.Error("perintah PostgreSQL tidak ditemukan", "command", binary, "error", err)
			os.Exit(1)
		}
	}
	if err := os.MkdirAll(cfg.BackupDir, 0o700); err != nil {
		logger.Error("gagal menyiapkan folder backup", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	service := newServer(cfg, logger, ctx)
	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           service.handler(),
		ReadHeaderTimeout: 10 * time.Second,
		// Unggah ZIP restore bisa berukuran besar; batas baca mengikuti
		// ukuran maksimum unggahan. Batas tulis dinonaktifkan agar unduh
		// backup tidak terputus di tengah.
		ReadTimeout:  cfg.uploadTimeout(),
		WriteTimeout: 0,
		IdleTimeout:  60 * time.Second,
	}
	go func() {
		logger.Info("backup service berjalan", "addr", cfg.Addr, "retention", cfg.Retention)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server backup berhenti", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Warn("shutdown backup service tidak bersih", "error", err)
	}
}
