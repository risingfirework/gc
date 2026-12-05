package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var artifactIDPattern = regexp.MustCompile(`^tka-[0-9TZ-]+-[a-f0-9]{6}$`)

func validArtifactID(id string) bool { return artifactIDPattern.MatchString(id) }

func artifactPath(dir, id string) string { return filepath.Join(dir, id+".zip") }
func metadataPath(dir, id string) string { return filepath.Join(dir, id+".json") }

func newArtifactID(now time.Time) string {
	return fmt.Sprintf("tka-%s-%s", now.UTC().Format("20060102T150405Z"), randomHex(3))
}

func writeArtifactMetadata(dir string, artifact Artifact) error {
	payload, err := json.MarshalIndent(artifact, "", "  ")
	if err != nil {
		return err
	}
	path := metadataPath(dir, artifact.ID)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, payload, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readArtifactMetadata(dir, id string) (Artifact, error) {
	var artifact Artifact
	payload, err := os.ReadFile(metadataPath(dir, id))
	if err != nil {
		return artifact, err
	}
	if err := json.Unmarshal(payload, &artifact); err != nil {
		return artifact, err
	}
	if artifact.ID != id {
		return artifact, fmt.Errorf("metadata tidak cocok dengan nama berkas")
	}
	return artifact, nil
}

// listArtifacts membaca sidecar JSON dan memastikan berkas ZIP-nya ada.
func listArtifacts(dir string) ([]Artifact, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	items := make([]Artifact, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		if !validArtifactID(id) {
			continue
		}
		artifact, err := readArtifactMetadata(dir, id)
		if err != nil {
			continue
		}
		info, err := os.Stat(artifactPath(dir, id))
		if err != nil || info.IsDir() {
			continue
		}
		artifact.SizeBytes = info.Size()
		items = append(items, artifact)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	return items, nil
}

func deleteArtifact(dir, id string) error {
	if !validArtifactID(id) {
		return fmt.Errorf("id backup tidak valid")
	}
	var firstErr error
	for _, path := range []string{artifactPath(dir, id), metadataPath(dir, id)} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// cleanupRetention menyisakan sejumlah backup terbaru dan menghapus sisanya.
func cleanupRetention(dir string, keep int) (int, error) {
	items, err := listArtifacts(dir)
	if err != nil {
		return 0, err
	}
	removed := 0
	for index := keep; index < len(items); index++ {
		if err := deleteArtifact(dir, items[index].ID); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}

func directorySize(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		if info, statErr := entry.Info(); statErr == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

type jobStore struct {
	mu    sync.Mutex
	jobs  map[string]*Job
	order []string
}

func newJobStore() *jobStore {
	return &jobStore{jobs: make(map[string]*Job)}
}

func (s *jobStore) create(id, kind string) *Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	job := &Job{ID: id, Kind: kind, Status: "running", StartedAt: time.Now().UTC()}
	s.jobs[id] = job
	s.order = append(s.order, id)
	for len(s.order) > 60 {
		oldest := s.order[0]
		s.order = s.order[1:]
		if existing, ok := s.jobs[oldest]; ok && existing.Status != "running" {
			delete(s.jobs, oldest)
		}
	}
	copy := *job
	return &copy
}

func (s *jobStore) update(id string, mutate func(*Job)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if job, ok := s.jobs[id]; ok {
		mutate(job)
	}
}

func (s *jobStore) get(id string) (Job, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	job, ok := s.jobs[id]
	if !ok {
		return Job{}, false
	}
	return *job, true
}
