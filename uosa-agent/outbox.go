package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// post sends a Hub request with the configured API key.
func (a *Agent) post(url string, body []byte) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if a.Config.HubAPIKey != "" {
		req.Header.Set("Authorization", "Bearer "+a.Config.HubAPIKey)
	}
	return a.Client.Do(req)
}

func (a *Agent) loadOutbox() {
	if a.OutboxPath == "" {
		return
	}
	data, err := os.ReadFile(a.OutboxPath)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		log.Printf("WARNING: could not read Agent outbox: %v", err)
		return
	}
	var pending map[string]JobResult
	if err := json.Unmarshal(data, &pending); err != nil {
		log.Printf("WARNING: could not decode Agent outbox: %v", err)
		return
	}
	a.outboxMu.Lock()
	a.outbox = pending
	a.outboxMu.Unlock()
	log.Printf("Loaded %d pending results from %s", len(pending), a.OutboxPath)
}

// persistOutboxLocked writes the outbox while outboxMu is held.
func (a *Agent) persistOutboxLocked() error {
	if a.OutboxPath == "" {
		return nil
	}
	data, err := json.Marshal(a.outbox)
	if err != nil {
		return err
	}
	return writeOutboxAtomic(a.OutboxPath, data)
}

func writeOutboxAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".uosa-outbox-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	defer tmp.Close()
	if err := tmp.Chmod(0600); err != nil {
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

func (a *Agent) enqueueResult(result JobResult) {
	a.outboxMu.Lock()
	a.outbox[result.JobID] = result
	if err := a.persistOutboxLocked(); err != nil {
		log.Printf("WARNING: could not persist result %s: %v", result.JobID, err)
	}
	a.outboxMu.Unlock()
	a.flushOutbox()
}

// flushOutbox retries every result that has not been acknowledged by Hub.
// The outbox lock is held during network writes to prevent duplicate flushes.
func (a *Agent) flushOutbox() {
	a.outboxMu.Lock()
	defer a.outboxMu.Unlock()
	for jobID, result := range a.outbox {
		if !a.sendResult(result) {
			continue
		}
		delete(a.outbox, jobID)
		if err := a.persistOutboxLocked(); err != nil {
			log.Printf("WARNING: could not persist outbox after job %s: %v", jobID, err)
		}
	}
}

func (a *Agent) sendResult(result JobResult) bool {
	body, err := json.Marshal(result)
	if err != nil {
		log.Printf("Could not encode result for job %s: %v", result.JobID, err)
		return false
	}
	url := strings.TrimRight(a.Config.HubURL, "/") + "/v1/jobs/" + result.JobID + "/result"
	for attempt := 1; attempt <= 3; attempt++ {
		resp, err := a.post(url, body)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return true
			}
			err = fmt.Errorf("hub returned HTTP %d", resp.StatusCode)
		}
		log.Printf("WARNING: result report attempt %d for job %s failed: %v", attempt, result.JobID, err)
		if attempt < 3 {
			time.Sleep(500 * time.Millisecond)
		}
	}
	return false
}

func (a *Agent) outboxLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		a.flushOutbox()
	}
}
