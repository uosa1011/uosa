package main

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// hubSnapshot is the on-disk representation of the Hub state. The file is
// written atomically so a crash cannot leave a partially written JSON document.
type hubSnapshot struct {
	Nodes map[string]Node `json:"nodes"`
	Jobs  map[string]Job  `json:"jobs"`
}

func newHub(statePath, apiKey string) (*Hub, error) {
	h := &Hub{
		Nodes:     make(map[string]Node),
		Jobs:      make(map[string]Job),
		JobQueue:  make(chan Job, 1000),
		client:    &http.Client{Timeout: 30 * time.Second},
		StatePath: statePath,
		APIKey:    apiKey,
	}
	if statePath != "" {
		if err := h.loadState(); err != nil {
			return nil, err
		}
	}
	return h, nil
}

func (h *Hub) loadState() error {
	data, err := os.ReadFile(h.StatePath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read Hub state: %w", err)
	}
	var snapshot hubSnapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return fmt.Errorf("decode Hub state %s: %w", h.StatePath, err)
	}
	if snapshot.Nodes == nil {
		snapshot.Nodes = make(map[string]Node)
	}
	if snapshot.Jobs == nil {
		snapshot.Jobs = make(map[string]Job)
	}
	h.Nodes = snapshot.Nodes
	h.Jobs = snapshot.Jobs

	// A node must prove that it is alive again after a Hub restart.
	for id, node := range h.Nodes {
		node.Status = "offline"
		h.Nodes[id] = node
	}
	// Pending and processing jobs are retried when ProcessJobs starts.
	for id, job := range h.Jobs {
		if job.Status != "pending" && job.Status != "processing" {
			continue
		}
		job.Status = "pending"
		job.UpdatedAt = time.Now().UTC()
		h.Jobs[id] = job
		select {
		case h.JobQueue <- job:
		default:
			log.Printf("WARNING: could not requeue job %s; queue is full", id)
		}
	}
	log.Printf("Loaded Hub state from %s: %d nodes, %d jobs", h.StatePath, len(h.Nodes), len(h.Jobs))
	return nil
}

// persistLocked writes a snapshot while h.Mu is held by the caller.
func (h *Hub) persistLocked() error {
	if h.StatePath == "" {
		return nil
	}
	data, err := json.Marshal(hubSnapshot{Nodes: h.Nodes, Jobs: h.Jobs})
	if err != nil {
		return err
	}
	return writeAtomic(h.StatePath, data, 0600)
}

func writeAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".uosa-state-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	defer tmp.Close()
	if err := tmp.Chmod(mode); err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func (h *Hub) authorized(r *http.Request) bool {
	if h.APIKey == "" {
		return true
	}
	bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	key := r.Header.Get("X-API-Key")
	return subtle.ConstantTimeCompare([]byte(bearer), []byte(h.APIKey)) == 1 ||
		subtle.ConstantTimeCompare([]byte(key), []byte(h.APIKey)) == 1
}
