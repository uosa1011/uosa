package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestAgentPostUsesBearerToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	a := NewAgent(Config{HubURL: server.URL, HubAPIKey: "secret"})
	resp, err := a.post(server.URL, []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}

func TestAgentOutboxSurvivesRestart(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "temporarily unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "outbox.json")
	a := NewAgent(Config{HubURL: server.URL, HubAPIKey: "secret", OutboxPath: path})
	a.reportResult(JobResult{JobID: "job-1", Output: "done"})
	a.outboxMu.Lock()
	pending := len(a.outbox)
	a.outboxMu.Unlock()
	if pending != 1 {
		t.Fatalf("pending results = %d, want 1", pending)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("outbox file was not written: %v", err)
	}

	restarted := NewAgent(Config{HubURL: server.URL, HubAPIKey: "secret", OutboxPath: path})
	restarted.outboxMu.Lock()
	pending = len(restarted.outbox)
	restarted.outboxMu.Unlock()
	if pending != 1 {
		t.Fatalf("restored pending results = %d, want 1", pending)
	}
}
