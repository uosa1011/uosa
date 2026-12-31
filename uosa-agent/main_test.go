package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAgentUsesConfiguredStableNodeID(t *testing.T) {
	config := Config{NodeID: "stable-node", AgentPort: 8443, PAIRPort: 11434}
	a := NewAgent(config)
	if a.Identity.NodeID != "stable-node" {
		t.Fatalf("node id = %q, want stable-node", a.Identity.NodeID)
	}
}

func TestAgentJobStatusReturnsStoredResult(t *testing.T) {
	a := NewAgent(Config{NodeID: "node-1", AgentPort: 8443, PAIRPort: 11434})
	a.jobs["job-1"] = JobStatus{JobID: "job-1", Status: "completed", Output: "done", TokensOut: 3}
	req := httptest.NewRequest(http.MethodGet, "/v1/jobs/job-1", nil)
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if body == "" || !contains(body, `"status":"completed"`) || !contains(body, `"output":"done"`) {
		t.Fatalf("unexpected body: %s", body)
	}
}

func contains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
