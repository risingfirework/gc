package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"tka/apps/backend/internal/domain"
)

var backupIDPattern = regexp.MustCompile(`^(tka|restore)-[0-9A-Za-z-]+$`)

// BackupClient berkomunikasi dengan service backup internal yang memiliki
// pg_dump/pg_restore. Backend sendiri berjalan di image distroless.
type BackupClient struct {
	baseURL string
	token   string
	json    *http.Client
	stream  *http.Client
}

func NewBackupClient(baseURL, token string) *BackupClient {
	return &BackupClient{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		token:   strings.TrimSpace(token),
		json: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        4,
				IdleConnTimeout:     30 * time.Second,
				DisableCompression:  true,
				TLSHandshakeTimeout: 10 * time.Second,
			},
		},
		stream: &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:          4,
				IdleConnTimeout:       30 * time.Second,
				DisableCompression:    true,
				TLSHandshakeTimeout:   10 * time.Second,
				ResponseHeaderTimeout: 30 * time.Second,
			},
		},
	}
}

func ValidBackupID(id string) bool {
	return len(id) <= 80 && backupIDPattern.MatchString(id)
}

func (c *BackupClient) configured() bool { return c.baseURL != "" && c.token != "" }

func (c *BackupClient) Status(ctx context.Context) (*domain.BackupStatus, error) {
	if !c.configured() {
		return &domain.BackupStatus{Available: false, Reason: domain.ErrBackupUnavailable.Error(), Backups: []domain.BackupArtifact{}}, nil
	}
	var status domain.BackupStatus
	if err := c.doJSON(ctx, http.MethodGet, "/v1/status", nil, &status); err != nil {
		return nil, err
	}
	status.Available = true
	if status.Backups == nil {
		status.Backups = []domain.BackupArtifact{}
	}
	return &status, nil
}

func (c *BackupClient) Create(ctx context.Context, input domain.BackupCreateRequest) (*domain.BackupJob, error) {
	if !c.configured() {
		return nil, domain.ErrBackupUnavailable
	}
	var envelope struct {
		Job domain.BackupJob `json:"job"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/v1/backups", input, &envelope); err != nil {
		return nil, err
	}
	return &envelope.Job, nil
}

func (c *BackupClient) Delete(ctx context.Context, id string) error {
	if !c.configured() {
		return domain.ErrBackupUnavailable
	}
	if !ValidBackupID(id) {
		return domain.ErrInvalidInput
	}
	request, err := c.request(ctx, http.MethodDelete, "/v1/backups/"+url.PathEscape(id))
	if err != nil {
		return err
	}
	response, err := c.json.Do(request)
	if err != nil {
		return fmt.Errorf("layanan backup tidak dapat dihubungi: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusNoContent {
		return nil
	}
	if response.StatusCode == http.StatusNotFound {
		return domain.ErrBackupNotFound
	}
	return upstreamError(response)
}

func (c *BackupClient) Download(ctx context.Context, id string) (io.ReadCloser, error) {
	if !c.configured() {
		return nil, domain.ErrBackupUnavailable
	}
	if !ValidBackupID(id) {
		return nil, domain.ErrInvalidInput
	}
	request, err := c.request(ctx, http.MethodGet, "/v1/backups/"+url.PathEscape(id)+"/download")
	if err != nil {
		return nil, err
	}
	response, err := c.stream.Do(request)
	if err != nil {
		return nil, fmt.Errorf("layanan backup tidak dapat dihubungi: %w", err)
	}
	if response.StatusCode == http.StatusNotFound {
		_ = response.Body.Close()
		return nil, domain.ErrBackupNotFound
	}
	if response.StatusCode != http.StatusOK {
		defer func() { _ = response.Body.Close() }()
		return nil, upstreamError(response)
	}
	return response.Body, nil
}

func (c *BackupClient) Restore(ctx context.Context, filename string, body io.Reader) (*domain.BackupJob, error) {
	if !c.configured() {
		return nil, domain.ErrBackupUnavailable
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/restore", body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("X-Backup-Token", c.token)
	request.Header.Set("Content-Type", "application/zip")
	request.Header.Set("Accept", "application/json")
	if name := strings.TrimSpace(filename); name != "" {
		request.Header.Set("X-Backup-Filename", name)
	}
	response, err := c.stream.Do(request)
	if err != nil {
		return nil, fmt.Errorf("layanan backup tidak dapat dihubungi: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusRequestEntityTooLarge {
		return nil, domain.ErrBackupTooLarge
	}
	if response.StatusCode == http.StatusBadRequest || response.StatusCode == http.StatusNotFound {
		return nil, upstreamError(response)
	}
	if response.StatusCode != http.StatusAccepted {
		return nil, upstreamError(response)
	}
	var envelope struct {
		Job domain.BackupJob `json:"job"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		return nil, fmt.Errorf("respons layanan backup tidak valid: %w", err)
	}
	return &envelope.Job, nil
}

func (c *BackupClient) Job(ctx context.Context, id string) (*domain.BackupJob, error) {
	if !c.configured() {
		return nil, domain.ErrBackupUnavailable
	}
	if !ValidBackupID(id) {
		return nil, domain.ErrInvalidInput
	}
	var envelope struct {
		Job domain.BackupJob `json:"job"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/v1/jobs/"+url.PathEscape(id), nil, &envelope); err != nil {
		return nil, err
	}
	return &envelope.Job, nil
}

func (c *BackupClient) doJSON(ctx context.Context, method, path string, input, output any) error {
	var payload []byte
	var err error
	if input != nil {
		if payload, err = json.Marshal(input); err != nil {
			return err
		}
	}
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	request.Header.Set("X-Backup-Token", c.token)
	request.Header.Set("Accept", "application/json")
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.json.Do(request)
	if err != nil {
		return fmt.Errorf("layanan backup tidak dapat dihubungi: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		if response.StatusCode == http.StatusNotFound {
			return domain.ErrBackupNotFound
		}
		if response.StatusCode == http.StatusRequestEntityTooLarge {
			return domain.ErrBackupTooLarge
		}
		return upstreamError(response)
	}
	if output == nil {
		return nil
	}
	if err := json.NewDecoder(response.Body).Decode(output); err != nil {
		return fmt.Errorf("respons layanan backup tidak valid: %w", err)
	}
	return nil
}

func (c *BackupClient) request(ctx context.Context, method, path string) (*http.Request, error) {
	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("X-Backup-Token", c.token)
	request.Header.Set("Accept", "application/json")
	return request, nil
}

func upstreamError(response *http.Response) error {
	payload, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
	var parsed struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(payload, &parsed) == nil && parsed.Error != "" {
		return fmt.Errorf("layanan backup: %s", parsed.Error)
	}
	return fmt.Errorf("layanan backup merespons HTTP %d", response.StatusCode)
}

var _ domain.BackupService = (*BackupClient)(nil)
