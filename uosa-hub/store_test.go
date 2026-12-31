package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestPersistentHubRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hub.json")
	h, err := NewHubWithConfig(path, "secret")
	if err != nil {
		t.Fatal(err)
	}
	h.RegisterNode(&Node{NodeID: "node-1", Models: []string{"model-a"}, Endpoint: "http://127.0.0.1:1"})
	if _, err := h.SubmitJob(Job{JobID: "job-1", Model: "model-a", Prompt: "hello"}); err != nil {
		t.Fatal(err)
	}
	if !h.CompleteJob("job-1", JobResult{Output: "done", TokensOut: 2}) {
		t.Fatal("CompleteJob returned false")
	}

	restarted, err := NewHubWithConfig(path, "secret")
	if err != nil {
		t.Fatal(err)
	}
	node, ok := restarted.GetNode("node-1")
	if !ok || node.Status != "offline" || node.TotalJobs != 1 || node.TotalTokens != 2 {
		t.Fatalf("unexpected restored node: %+v", node)
	}
	job, ok := restarted.GetJob("job-1")
	if !ok || job.Status != "completed" || job.Result != "done" {
		t.Fatalf("unexpected restored job: %+v", job)
	}
}

func TestHubAPIKeyProtectsV1ButNotHealth(t *testing.T) {
	h, err := NewHubWithConfig("", "secret")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/v1/nodes", nil)
	rec := httptest.NewRecorder()
	h.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d, want 401", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/nodes", nil)
	req.Header.Set("Authorization", "Bearer secret")
	rec = httptest.NewRecorder()
	h.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("authorized status = %d, want 200", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/health", nil)
	rec = httptest.NewRecorder()
	h.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health status = %d, want 200", rec.Code)
	}
}

func TestRecoveredJobWaitsForNodeHeartbeat(t *testing.T) {
	dispatched := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dispatched <- struct{}{}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	path := filepath.Join(t.TempDir(), "hub.json")
	h, err := NewHubWithConfig(path, "")
	if err != nil {
		t.Fatal(err)
	}
	h.RegisterNode(&Node{NodeID: "node-1", Models: []string{"model-a"}, Endpoint: server.URL})
	if _, err := h.SubmitJob(Job{JobID: "job-1", Model: "model-a", Prompt: "hello"}); err != nil {
		t.Fatal(err)
	}
	h.Mu.Lock()
	job := h.Jobs["job-1"]
	job.Status = "processing"
	h.Jobs["job-1"] = job
	if err := h.persistLocked(); err != nil {
		h.Mu.Unlock()
		t.Fatal(err)
	}
	h.Mu.Unlock()

	restarted, err := NewHubWithConfig(path, "")
	if err != nil {
		t.Fatal(err)
	}
	go restarted.ProcessJobs()
	time.Sleep(100 * time.Millisecond)
	job, _ = restarted.GetJob("job-1")
	if job.Status != "pending" {
		t.Fatalf("restored job status = %q, want pending while node is offline", job.Status)
	}

	restarted.RegisterNode(&Node{NodeID: "node-1", Models: []string{"model-a"}, Endpoint: server.URL})
	select {
	case <-dispatched:
	case <-time.After(5 * time.Second):
		t.Fatal("restored job was not dispatched after node heartbeat")
	}
	if !restarted.CompleteJob("job-1", JobResult{Output: "recovered"}) {
		t.Fatal("could not complete recovered job")
	}
	job, _ = restarted.GetJob("job-1")
	if job.Status != "completed" || job.Result != "recovered" {
		t.Fatalf("unexpected recovered job: %+v", job)
	}
}
