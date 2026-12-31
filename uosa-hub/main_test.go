package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHeartbeatRouteUpdatesNode(t *testing.T) {
	h := NewHub()
	h.RegisterNode(&Node{NodeID: "node-1", NodeName: "test", Endpoint: "http://127.0.0.1:1"})
	before, _ := h.GetNode("node-1")
	time.Sleep(time.Millisecond)

	req := httptest.NewRequest(http.MethodPost, "/v1/nodes/node-1/heartbeat", nil)
	rec := httptest.NewRecorder()
	h.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("heartbeat status = %d, want 200", rec.Code)
	}
	after, _ := h.GetNode("node-1")
	if !after.LastSeen.After(before.LastSeen) {
		t.Fatal("heartbeat did not update last_seen")
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/nodes/missing/heartbeat", nil)
	rec = httptest.NewRecorder()
	h.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown heartbeat status = %d, want 404", rec.Code)
	}
}

func TestSubmitJobReturnsAssignedNode(t *testing.T) {
	h := NewHub()
	h.RegisterNode(&Node{NodeID: "node-1", Models: []string{"model-a"}, Endpoint: "http://127.0.0.1:1"})
	job, err := h.SubmitJob(Job{JobID: "job-1", Model: "model-a", Prompt: "hello"})
	if err != nil {
		t.Fatalf("SubmitJob error: %v", err)
	}
	if job.NodeID != "node-1" {
		t.Fatalf("assigned node = %q, want node-1", job.NodeID)
	}
}

func TestCompleteJobStoresResult(t *testing.T) {
	h := NewHub()
	h.RegisterNode(&Node{NodeID: "node-1", Models: []string{"model-a"}, Endpoint: "http://127.0.0.1:1"})
	if _, err := h.SubmitJob(Job{JobID: "job-1", Model: "model-a", Prompt: "hello"}); err != nil {
		t.Fatal(err)
	}
	if !h.CompleteJob("job-1", JobResult{Output: "done", TokensOut: 2, LatencyMs: 12}) {
		t.Fatal("CompleteJob returned false")
	}
	job, ok := h.GetJob("job-1")
	if !ok || job.Status != "completed" || job.Result != "done" || job.TokensOut != 2 {
		t.Fatalf("unexpected job: %+v", job)
	}
	// A duplicate callback must not increment node counters twice.
	if !h.CompleteJob("job-1", JobResult{Output: "done", TokensOut: 2, LatencyMs: 12}) {
		t.Fatal("duplicate CompleteJob returned false")
	}
	node, _ := h.GetNode("node-1")
	if node.TotalJobs != 1 || node.TotalTokens != 2 {
		t.Fatalf("node counters = %+v", node)
	}
}
