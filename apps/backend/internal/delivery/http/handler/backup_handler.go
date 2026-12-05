package handler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"

	"tka/apps/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

const maxBackupUploadBytes = int64(8 << 30)

// BackupHandler meneruskan operasi backup/restore ke service backup internal.
// Semua endpoint hanya dipasang pada grup owner.
type BackupHandler struct {
	service domain.BackupService
	admin   domain.AdminService
	logger  *slog.Logger
}

func NewBackupHandler(service domain.BackupService, admin domain.AdminService, logger *slog.Logger) *BackupHandler {
	return &BackupHandler{service: service, admin: admin, logger: logger}
}

func (h *BackupHandler) Status(w http.ResponseWriter, r *http.Request) {
	status, err := h.service.Status(r.Context())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": status})
}

func (h *BackupHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.BackupCreateRequest
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "permintaan backup tidak valid")
		return
	}
	job, err := h.service.Create(r.Context(), input)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	actorID, actorEmail := actorFromContext(r)
	h.admin.RecordAudit(r.Context(), actorID, actorEmail, "create_backup", "backup", job.ID, map[string]any{
		"include_media":   input.IncludeMedia,
		"include_config":  input.IncludeConfig,
		"include_secrets": input.IncludeSecrets,
	})
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job})
}

func (h *BackupHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.service.Delete(r.Context(), id); err != nil {
		h.writeError(w, r, err)
		return
	}
	actorID, actorEmail := actorFromContext(r)
	h.admin.RecordAudit(r.Context(), actorID, actorEmail, "delete_backup", "backup", id, nil)
	w.WriteHeader(http.StatusNoContent)
}

func (h *BackupHandler) Download(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	body, err := h.service.Download(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	defer func() { _ = body.Close() }()
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+id+`.zip"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	buffer := make([]byte, 256<<10)
	if _, err := io.CopyBuffer(w, body, buffer); err != nil {
		h.logger.WarnContext(r.Context(), "unduh backup terputus", "id", id, "error", err)
	}
}

func (h *BackupHandler) Restore(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBackupUploadBytes)
	reader, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "unggah backup harus berupa multipart/form-data")
		return
	}
	var filePart *multipart.Part
	for {
		part, nextErr := reader.NextPart()
		if errors.Is(nextErr, io.EOF) {
			break
		}
		if nextErr != nil {
			writeError(w, http.StatusBadRequest, "berkas backup tidak dapat dibaca")
			return
		}
		if part.FormName() == "file" {
			filePart = part
			break
		}
		_ = part.Close()
	}
	if filePart == nil {
		writeError(w, http.StatusBadRequest, "berkas backup (field 'file') wajib diunggah")
		return
	}
	defer func() { _ = filePart.Close() }()

	job, err := h.service.Restore(r.Context(), filePart.FileName(), filePart)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	actorID, actorEmail := actorFromContext(r)
	h.admin.RecordAudit(r.Context(), actorID, actorEmail, "restore_backup", "backup", job.ID, map[string]any{
		"filename": filePart.FileName(),
	})
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job})
}

func (h *BackupHandler) Job(w http.ResponseWriter, r *http.Request) {
	job, err := h.service.Job(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"job": job})
}

func (h *BackupHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	actorID, actorEmail := actorFromContext(r)
	switch {
	case errors.Is(err, domain.ErrBackupUnavailable):
		writeError(w, http.StatusServiceUnavailable, "Layanan backup belum dikonfigurasi di server.")
	case errors.Is(err, domain.ErrBackupNotFound):
		writeError(w, http.StatusNotFound, "Backup tidak ditemukan.")
	case errors.Is(err, domain.ErrBackupTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "Berkas backup terlalu besar.")
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusUnprocessableEntity, "Permintaan backup tidak valid.")
	default:
		h.logger.ErrorContext(r.Context(), "operasi backup gagal", "actor", actorEmail, "id", actorID, "error", err)
		status := http.StatusBadGateway
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		writeError(w, status, "Operasi backup gagal. Periksa log layanan backup.")
	}
}
