package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
)

// Node represents a registered node in the network.
type Node struct {
	NodeID      string    `json:"node_id"`
	NodeName    string    `json:"node_name"`
	GPUs        []GPUInfo `json:"gpus"`
	Models      []string  `json:"models"`
	Status      string    `json:"status"` // online, offline
	LastSeen    time.Time `json:"last_seen"`
	Endpoint    string    `json:"endpoint"`
	TotalJobs   int64     `json:"total_jobs"`
	TotalTokens int64     `json:"total_tokens"`
}

// GPUInfo represents a GPU on a node. Memory values are bytes.
type GPUInfo struct {
	Name        string  `json:"name"`
	MemTotal    int64   `json:"mem_total"`
	MemUsed     int64   `json:"mem_used"`
	Utilization float64 `json:"utilization"`
}

// Job represents an inference job.
type Job struct {
	JobID       string    `json:"job_id"`
	NodeID      string    `json:"node_id,omitempty"`
	Model       string    `json:"model"`
	Prompt      string    `json:"prompt"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	Status      string    `json:"status"` // pending, processing, completed, failed
	Result      string    `json:"result,omitempty"`
	Error       string    `json:"error,omitempty"`
	TokensIn    int       `json:"tokens_in,omitempty"`
	TokensOut   int       `json:"tokens_out,omitempty"`
	LatencyMs   int64     `json:"latency_ms,omitempty"`
	Timestamp   time.Time `json:"timestamp"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// JobResult is sent by an agent when a job finishes.
type JobResult struct {
	JobID     string `json:"job_id"`
	Output    string `json:"output,omitempty"`
	Error     string `json:"error,omitempty"`
	TokensIn  int    `json:"tokens_in,omitempty"`
	TokensOut int    `json:"tokens_out,omitempty"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
}

// Hub is the UOSA coordination server. StatePath enables atomic JSON
// persistence; an empty APIKey keeps the local preview open.
type Hub struct {
	Nodes     map[string]Node
	Jobs      map[string]Job
	Mu        sync.RWMutex
	JobQueue  chan Job
	StatePath string
	APIKey    string
	client    *http.Client
}

func NewHub() *Hub {
	h, err := newHub("", "")
	if err != nil {
		panic(err)
	}
	return h
}

// NewHubWithConfig creates a Hub with optional persistent state and API key.
func NewHubWithConfig(statePath, apiKey string) (*Hub, error) {
	return newHub(statePath, apiKey)
}

// RegisterNode registers or refreshes a node while preserving its counters.
func (h *Hub) RegisterNode(node *Node) {
	if node == nil {
		return
	}
	h.Mu.Lock()
	defer h.Mu.Unlock()

	existing := h.Nodes[node.NodeID]
	node.Status = "online"
	node.LastSeen = time.Now().UTC()
	node.TotalJobs = existing.TotalJobs
	node.TotalTokens = existing.TotalTokens
	h.Nodes[node.NodeID] = *node
	if err := h.persistLocked(); err != nil {
		log.Printf("WARNING: could not persist node registration: %v", err)
	}
	log.Printf("Node registered: %s (%s), GPUs: %d, Models: %d", node.NodeID, node.NodeName, len(node.GPUs), len(node.Models))
}

// Heartbeat updates node's last-seen timestamp. It returns false for unknown nodes.
func (h *Hub) Heartbeat(nodeID string) bool {
	h.Mu.Lock()
	defer h.Mu.Unlock()

	node, ok := h.Nodes[nodeID]
	if !ok {
		return false
	}
	node.LastSeen = time.Now().UTC()
	node.Status = "online"
	h.Nodes[nodeID] = node
	if err := h.persistLocked(); err != nil {
		log.Printf("WARNING: could not persist heartbeat: %v", err)
	}
	return true
}

func hasModel(models []string, wanted string) bool {
	for _, model := range models {
		if model == wanted {
			return true
		}
	}
	return false
}

// SubmitJob assigns a job to the least-loaded online node with the model.
func (h *Hub) SubmitJob(job Job) (Job, error) {
	if job.JobID == "" {
		job.JobID = uuid.New().String()
	}
	if job.Model == "" {
		return job, fmt.Errorf("model is required")
	}

	h.Mu.Lock()
	defer h.Mu.Unlock()

	var target Node
	found := false
	for _, node := range h.Nodes {
		if node.Status != "online" || node.Endpoint == "" || !hasModel(node.Models, job.Model) {
			continue
		}
		if !found || node.TotalJobs < target.TotalJobs || (node.TotalJobs == target.TotalJobs && node.NodeID < target.NodeID) {
			target = node
			found = true
		}
	}
	if !found {
		return job, fmt.Errorf("no online node available with model %s", job.Model)
	}

	now := time.Now().UTC()
	job.NodeID = target.NodeID
	job.Status = "pending"
	job.Timestamp = now
	job.UpdatedAt = now
	h.Jobs[job.JobID] = job
	if err := h.persistLocked(); err != nil {
		delete(h.Jobs, job.JobID)
		return job, fmt.Errorf("persist job: %w", err)
	}

	select {
	case h.JobQueue <- job:
		return job, nil
	default:
		delete(h.Jobs, job.JobID)
		if err := h.persistLocked(); err != nil {
			log.Printf("WARNING: could not persist queue rollback: %v", err)
		}
		return job, fmt.Errorf("job queue full")
	}
}

// requeueLater retries an offline node's job without failing it prematurely.
func (h *Hub) requeueLater(job Job) {
	time.AfterFunc(2*time.Second, func() {
		select {
		case h.JobQueue <- job:
		default:
			log.Printf("WARNING: job queue full while retrying job %s", job.JobID)
			h.requeueLater(job)
		}
	})
}

// ProcessJobs dispatches queued jobs to the assigned agent. Completion arrives
// asynchronously through POST /v1/jobs/{id}/result.
func (h *Hub) ProcessJobs() {
	for job := range h.JobQueue {
		current, exists := h.GetJob(job.JobID)
		if !exists || (current.Status != "pending" && current.Status != "processing") {
			continue
		}
		node, ok := h.GetNode(job.NodeID)
		if !ok || node.Status != "online" || node.Endpoint == "" {
			// Keep the job pending until the assigned node proves itself again.
			// This is especially important for jobs restored from disk.
			h.requeueLater(job)
			continue
		}

		h.Mu.Lock()
		if current, exists := h.Jobs[job.JobID]; exists {
			current.Status = "processing"
			current.UpdatedAt = time.Now().UTC()
			h.Jobs[job.JobID] = current
		}
		if err := h.persistLocked(); err != nil {
			log.Printf("WARNING: could not persist processing state: %v", err)
		}
		h.Mu.Unlock()

		payload, err := json.Marshal(map[string]interface{}{
			"job_id":      job.JobID,
			"model":       job.Model,
			"prompt":      job.Prompt,
			"max_tokens":  job.MaxTokens,
			"temperature": job.Temperature,
		})
		if err != nil {
			h.CompleteJob(job.JobID, JobResult{Error: err.Error()})
			continue
		}
		req, err := http.NewRequest(http.MethodPost, strings.TrimRight(node.Endpoint, "/")+"/v1/chat/completions", strings.NewReader(string(payload)))
		if err != nil {
			h.CompleteJob(job.JobID, JobResult{Error: err.Error()})
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := h.client.Do(req)
		if err != nil {
			h.CompleteJob(job.JobID, JobResult{Error: "agent dispatch failed: " + err.Error()})
			continue
		}
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			h.CompleteJob(job.JobID, JobResult{Error: fmt.Sprintf("agent returned HTTP %d", resp.StatusCode)})
		}
	}
}

// CompleteJob stores an agent result and updates node counters.
func (h *Hub) CompleteJob(jobID string, result JobResult) bool {
	h.Mu.Lock()
	defer h.Mu.Unlock()

	job, ok := h.Jobs[jobID]
	if !ok {
		return false
	}
	previousStatus := job.Status
	job.Result = result.Output
	job.Error = result.Error
	job.TokensIn = result.TokensIn
	job.TokensOut = result.TokensOut
	job.LatencyMs = result.LatencyMs
	job.UpdatedAt = time.Now().UTC()
	job.Status = "completed"
	if result.Error != "" {
		job.Status = "failed"
	}
	h.Jobs[jobID] = job

	if job.Status == "completed" && previousStatus != "completed" {
		if node, exists := h.Nodes[job.NodeID]; exists {
			node.TotalJobs++
			node.TotalTokens += int64(result.TokensOut)
			h.Nodes[job.NodeID] = node
		}
	}
	if err := h.persistLocked(); err != nil {
		log.Printf("WARNING: could not persist job result: %v", err)
	}
	return true
}

// GetNode returns a snapshot by ID.
func (h *Hub) GetNode(nodeID string) (Node, bool) {
	h.Mu.RLock()
	defer h.Mu.RUnlock()
	node, ok := h.Nodes[nodeID]
	return node, ok
}

// GetJob returns a snapshot by ID.
func (h *Hub) GetJob(jobID string) (Job, bool) {
	h.Mu.RLock()
	defer h.Mu.RUnlock()
	job, ok := h.Jobs[jobID]
	return job, ok
}

// GetNodes returns snapshots of all nodes.
func (h *Hub) GetNodes() []Node {
	h.Mu.RLock()
	defer h.Mu.RUnlock()
	nodes := make([]Node, 0, len(h.Nodes))
	for _, node := range h.Nodes {
		nodes = append(nodes, node)
	}
	return nodes
}

// GetStats returns network statistics.
func (h *Hub) GetStats() map[string]interface{} {
	h.Mu.RLock()
	defer h.Mu.RUnlock()
	online := 0
	totalGPUs := 0
	totalVRAM := int64(0)
	completed := 0
	failed := 0
	for _, node := range h.Nodes {
		if node.Status == "online" {
			online++
			totalGPUs += len(node.GPUs)
			for _, gpu := range node.GPUs {
				totalVRAM += gpu.MemTotal
			}
		}
	}
	for _, job := range h.Jobs {
		switch job.Status {
		case "completed":
			completed++
		case "failed":
			failed++
		}
	}
	return map[string]interface{}{
		"total_nodes":    len(h.Nodes),
		"online_nodes":   online,
		"total_gpus":     totalGPUs,
		"total_vram_gb":  float64(totalVRAM) / (1024 * 1024 * 1024),
		"total_jobs":     len(h.Jobs),
		"completed_jobs": completed,
		"failed_jobs":    failed,
	}
}

func writeJSON(w http.ResponseWriter, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

// Handler returns the Hub HTTP API and enables dashboard CORS.
func (h *Hub) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/v1/nodes/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			NodeID   string    `json:"node_id"`
			NodeName string    `json:"node_name"`
			GPUs     []GPUInfo `json:"gpus"`
			Models   []string  `json:"models"`
			Endpoint string    `json:"endpoint"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.NodeID == "" || req.Endpoint == "" {
			http.Error(w, "node_id and endpoint are required", http.StatusBadRequest)
			return
		}
		if req.NodeName == "" {
			req.NodeName = req.NodeID
		}
		h.RegisterNode(&Node{NodeID: req.NodeID, NodeName: req.NodeName, GPUs: req.GPUs, Models: req.Models, Endpoint: req.Endpoint})
		writeJSON(w, map[string]string{"status": "registered", "node_id": req.NodeID})
	})

	mux.HandleFunc("/v1/nodes/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/v1/nodes/")
		parts := strings.Split(path, "/")
		if len(parts) == 2 && parts[0] != "" && parts[1] == "heartbeat" {
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			if !h.Heartbeat(parts[0]) {
				http.NotFound(w, r)
				return
			}
			writeJSON(w, map[string]string{"status": "ok", "node_id": parts[0]})
			return
		}
		if len(parts) == 1 && parts[0] != "" {
			if r.Method != http.MethodGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			node, ok := h.GetNode(parts[0])
			if !ok {
				http.NotFound(w, r)
				return
			}
			writeJSON(w, node)
			return
		}
		http.NotFound(w, r)
	})

	mux.HandleFunc("/v1/jobs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var job Job
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&job); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		job.JobID = uuid.New().String()
		assigned, err := h.SubmitJob(job)
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, map[string]string{"job_id": assigned.JobID, "node_id": assigned.NodeID, "status": "submitted"})
	})

	mux.HandleFunc("/v1/jobs/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/v1/jobs/")
		parts := strings.Split(path, "/")
		if len(parts) == 2 && parts[0] != "" && parts[1] == "result" {
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			var result JobResult
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&result); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if result.JobID != "" && result.JobID != parts[0] {
				http.Error(w, "job_id mismatch", http.StatusBadRequest)
				return
			}
			result.JobID = parts[0]
			if !h.CompleteJob(parts[0], result) {
				http.NotFound(w, r)
				return
			}
			writeJSON(w, map[string]string{"status": "ok", "job_id": parts[0]})
			return
		}
		if len(parts) == 1 && parts[0] != "" {
			if r.Method != http.MethodGet {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			job, ok := h.GetJob(parts[0])
			if !ok {
				http.NotFound(w, r)
				return
			}
			writeJSON(w, job)
			return
		}
		http.NotFound(w, r)
	})

	mux.HandleFunc("/v1/nodes", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, h.GetNodes())
	})
	mux.HandleFunc("/v1/stats", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, h.GetStats())
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, map[string]string{"status": "ok"})
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.URL.Path != "/health" && !h.authorized(r) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// Start starts the hub HTTP server and handles graceful termination.
func (h *Hub) Start(port int) error {
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           h.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      35 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go h.ProcessJobs()
	go h.checkNodeTimeouts()
	errCh := make(chan error, 1)
	go func() { errCh <- server.ListenAndServe() }()
	log.Printf("Starting UOSA Hub on %s", server.Addr)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigChan)
	select {
	case <-sigChan:
		log.Println("Shutting down Hub...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(ctx)
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}

// checkNodeTimeouts marks nodes offline if no heartbeat for 60 seconds.
func (h *Hub) checkNodeTimeouts() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		h.Mu.Lock()
		changed := false
		for id, node := range h.Nodes {
			if time.Since(node.LastSeen) > 60*time.Second && node.Status == "online" {
				node.Status = "offline"
				h.Nodes[id] = node
				changed = true
				log.Printf("Node %s marked offline (no heartbeat)", id)
			}
		}
		if changed {
			if err := h.persistLocked(); err != nil {
				log.Printf("WARNING: could not persist node timeouts: %v", err)
			}
		}
		h.Mu.Unlock()
	}
}

func main() {
	port := 9000
	if value := os.Getenv("UOSA_HUB_PORT"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			log.Fatalf("invalid UOSA_HUB_PORT %q: %v", value, err)
		}
		port = parsed
	}
	statePath := os.Getenv("UOSA_HUB_STATE")
	if statePath == "" {
		statePath = "hub-state.json"
	}
	if statePath == "off" {
		statePath = ""
	}
	hub, err := NewHubWithConfig(statePath, os.Getenv("UOSA_HUB_API_KEY"))
	if err != nil {
		log.Fatalf("Hub state error: %v", err)
	}
	if err := hub.Start(port); err != nil {
		log.Fatalf("Hub error: %v", err)
	}
}
