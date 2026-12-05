package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

type server struct {
	cfg    config
	logger *slog.Logger
	runner *runner
	jobs   *jobStore
}

func newServer(cfg config, logger *slog.Logger, baseCtx context.Context) *server {
	jobs := newJobStore()
	return &server{
		cfg:    cfg,
		logger: logger,
		jobs:   jobs,
		runner: &runner{cfg: cfg, baseCtx: baseCtx, jobs: jobs},
	}
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	protected := http.NewServeMux()
	protected.HandleFunc("GET /v1/status", s.handleStatus)
	protected.HandleFunc("GET /v1/backups", s.handleList)
	protected.HandleFunc("POST /v1/backups", s.handleCreate)
	protected.HandleFunc("GET /v1/backups/{id}/download", s.handleDownload)
	protected.HandleFunc("DELETE /v1/backups/{id}", s.handleDelete)
	protected.HandleFunc("POST /v1/restore", s.handleRestore)
	protected.HandleFunc("GET /v1/jobs/{id}", s.handleJob)

	mux.Handle("/v1/", s.requireToken(protected))
	return s.logRequests(mux)
}

func (s *server) requireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		given := r.Header.Get("X-Backup-Token")
		if subtle.ConstantTimeCompare([]byte(given), []byte(s.cfg.Token)) != 1 {
			writeError(w, http.StatusUnauthorized, "token backup tidak valid")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	items, err := listArtifacts(s.cfg.BackupDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	response := statusResponse{
		Available:         true,
		Retention:         s.cfg.Retention,
		BackupDirSizeByte: directorySize(s.cfg.BackupDir),
		Backups:           items,
	}
	if len(items) > 0 {
		response.LastBackup = &items[0]
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *server) handleList(w http.ResponseWriter, _ *http.Request) {
	items, err := listArtifacts(s.cfg.BackupDir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"backups": items})
}

func (s *server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var input createBackupRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "permintaan backup tidak valid")
		return
	}
	includeMedia := true
	if input.IncludeMedia != nil {
		includeMedia = *input.IncludeMedia
	}
	includeConfig := true
	if input.IncludeConfig != nil {
		includeConfig = *input.IncludeConfig
	}
	includeSecrets := false
	if input.IncludeSecrets != nil {
		includeSecrets = *input.IncludeSecrets
	}
	job := s.runner.startBackup(includeMedia, includeConfig, includeSecrets)
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job})
}

func (s *server) handleDownload(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validArtifactID(id) {
		writeError(w, http.StatusBadRequest, "id backup tidak valid")
		return
	}
	path := artifactPath(s.cfg.BackupDir, id)
	info, err := os.Stat(path)
	if err != nil {
		writeError(w, http.StatusNotFound, "backup tidak ditemukan")
		return
	}
	file, err := os.Open(path)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "backup tidak dapat dibuka")
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", id+".zip"))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, id+".zip", info.ModTime(), file)
}

func (s *server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !validArtifactID(id) {
		writeError(w, http.StatusBadRequest, "id backup tidak valid")
		return
	}
	if _, err := os.Stat(artifactPath(s.cfg.BackupDir, id)); err != nil {
		writeError(w, http.StatusNotFound, "backup tidak ditemukan")
		return
	}
	if err := deleteArtifact(s.cfg.BackupDir, id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) handleRestore(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength > s.cfg.MaxUploadBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "berkas backup terlalu besar")
		return
	}
	id := "restore-" + time.Now().UTC().Format("20060102T150405Z") + "-" + randomHex(3)
	job, err := s.runner.startRestore(id, r.Body)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, os.ErrPermission) {
			status = http.StatusInternalServerError
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job})
}

func (s *server) handleJob(w http.ResponseWriter, r *http.Request) {
	job, ok := s.jobs.get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "pekerjaan tidak ditemukan")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"job": job})
}

// logRequests memberi log ringkas tanpa mencatat body atau header rahasia.
func (s *server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		s.logger.Info("backup request", "method", r.Method, "path", r.URL.Path, "status", recorder.status, "duration_ms", time.Since(started).Milliseconds())
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": strings.TrimSpace(message)})
}
