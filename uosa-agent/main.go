package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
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

// Config represents UOSA agent configuration.
type Config struct {
	HubURL     string `json:"hub_url"`
	HubAPIKey  string `json:"hub_api_key,omitempty"`
	AgentPort  int    `json:"agent_port"`
	PAIRPort   int    `json:"pair_port"` // Ollama-compatible inference endpoint
	NodeName   string `json:"node_name"`
	NodeID     string `json:"node_id"`
	Endpoint   string `json:"endpoint"`
	OutboxPath string `json:"outbox_path,omitempty"`
}

// NodeIdentity represents this node's identity.
type NodeIdentity struct {
	NodeID   string    `json:"node_id"`
	NodeName string    `json:"node_name"`
	GPUs     []GPUInfo `json:"gpus"`
	Models   []string  `json:"models"`
	Endpoint string    `json:"endpoint"`
}

// GPUInfo represents a GPU on this node. Memory values are bytes.
type GPUInfo struct {
	Name        string  `json:"name"`
	MemTotal    int64   `json:"mem_total"`
	MemUsed     int64   `json:"mem_used"`
	Utilization float64 `json:"utilization"`
}

// Job represents an inference request from the UOSA network.
type Job struct {
	JobID       string    `json:"job_id"`
	Model       string    `json:"model"`
	Prompt      string    `json:"prompt"`
	Timestamp   time.Time `json:"timestamp"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
}

// JobResult represents the result of a completed job.
type JobResult struct {
	JobID     string    `json:"job_id"`
	Output    string    `json:"output"`
	Error     string    `json:"error,omitempty"`
	TokensIn  int       `json:"tokens_in"`
	TokensOut int       `json:"tokens_out"`
	LatencyMs int64     `json:"latency_ms"`
	Timestamp time.Time `json:"timestamp"`
}

// JobStatus is the agent-side status representation.
type JobStatus struct {
	JobID     string    `json:"job_id"`
	Status    string    `json:"status"`
	Output    string    `json:"output,omitempty"`
	Error     string    `json:"error,omitempty"`
	TokensIn  int       `json:"tokens_in,omitempty"`
	TokensOut int       `json:"tokens_out,omitempty"`
	LatencyMs int64     `json:"latency_ms,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// Agent is the UOSA node agent.
type Agent struct {
	Config     Config
	Identity   NodeIdentity
	Client     *http.Client
	PairClient *http.Client
	JobQueue   chan Job
	Mu         sync.RWMutex
	jobs       map[string]JobStatus
	OutboxPath string
	outbox     map[string]JobResult
	outboxMu   sync.Mutex
}

func NewAgent(config Config) *Agent {
	if config.HubURL == "" {
		config.HubURL = "http://localhost:9000"
	}
	if config.AgentPort == 0 {
		config.AgentPort = 8443
	}
	if config.PAIRPort == 0 {
		config.PAIRPort = 11434
	}
	if config.NodeName == "" {
		hostname, _ := os.Hostname()
		config.NodeName = hostname
	}
	if config.NodeID == "" {
		// Hostname is stable across restarts. Operators can override it with UOSA_NODE_ID.
		config.NodeID = config.NodeName
	}
	if config.Endpoint == "" {
		config.Endpoint = fmt.Sprintf("http://127.0.0.1:%d", config.AgentPort)
	}

	a := &Agent{
		Config: config,
		Identity: NodeIdentity{
			NodeID:   config.NodeID,
			NodeName: config.NodeName,
			Endpoint: config.Endpoint,
		},
		Client:     &http.Client{Timeout: 30 * time.Second},
		PairClient: &http.Client{Timeout: 10 * time.Minute},
		JobQueue:   make(chan Job, 100),
		jobs:       make(map[string]JobStatus),
		OutboxPath: config.OutboxPath,
		outbox:     make(map[string]JobResult),
	}
	a.loadOutbox()
	return a
}

// Start begins the agent and waits for SIGINT/SIGTERM.
func (a *Agent) Start() error {
	log.Printf("UOSA Agent starting...")
	log.Printf("Node ID: %s", a.Identity.NodeID)
	log.Printf("Hub URL: %s", a.Config.HubURL)
	log.Printf("Inference endpoint: http://127.0.0.1:%d", a.Config.PAIRPort)

	a.discoverPAIR()

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", a.Config.AgentPort),
		Handler:           a.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      35 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return err
	}
	errCh := make(chan error, 1)
	go func() { errCh <- server.Serve(listener) }()

	go a.processJobs()
	go a.heartbeat()
	go a.outboxLoop()
	go a.flushOutbox()
	a.registerWithHub()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	select {
	case <-sigChan:
		log.Println("Shutting down...")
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

// identitySnapshot returns a consistent copy of node identity.
func (a *Agent) identitySnapshot() NodeIdentity {
	a.Mu.RLock()
	defer a.Mu.RUnlock()
	return a.Identity
}

// discoverPAIR queries an Ollama-compatible local inference endpoint. PAIR is
// supported when it exposes the same API; the exact PAIR integration is a launch gate.
func (a *Agent) discoverPAIR() {
	base := fmt.Sprintf("http://127.0.0.1:%d", a.Config.PAIRPort)
	var gpus []GPUInfo
	var models []string

	resp, err := a.PairClient.Get(base + "/v1/node-info")
	if err == nil {
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			var info struct {
				GPUs []GPUInfo `json:"gpus"`
			}
			if json.NewDecoder(resp.Body).Decode(&info) == nil {
				gpus = info.GPUs
			}
		}
		resp.Body.Close()
	}

	models, err = a.fetchModels(base)
	if err != nil {
		log.Printf("WARNING: Could not discover inference models: %v", err)
	}

	a.Mu.Lock()
	if gpus != nil {
		a.Identity.GPUs = gpus
	}
	if models != nil {
		a.Identity.Models = models
	}
	a.Mu.Unlock()
	log.Printf("Discovered %d GPUs, %d models", len(a.identitySnapshot().GPUs), len(a.identitySnapshot().Models))
}

func (a *Agent) fetchModels(base string) ([]string, error) {
	var lastErr error
	for _, path := range []string{"/v1/models", "/api/tags"} {
		resp, err := a.PairClient.Get(base + path)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			resp.Body.Close()
			lastErr = fmt.Errorf("%s returned HTTP %d", path, resp.StatusCode)
			continue
		}
		var payload struct {
			Models []struct {
				Name string `json:"name"`
			} `json:"models"`
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		err = json.NewDecoder(resp.Body).Decode(&payload)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		models := make([]string, 0, len(payload.Models)+len(payload.Data))
		for _, model := range payload.Models {
			if model.Name != "" {
				models = append(models, model.Name)
			}
		}
		for _, model := range payload.Data {
			if model.ID != "" {
				models = append(models, model.ID)
			}
		}
		if len(models) > 0 {
			return models, nil
		}
		lastErr = fmt.Errorf("no models found at %s", path)
	}
	return nil, lastErr
}

// Handler returns the agent HTTP API.
func (a *Agent) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		identity := a.identitySnapshot()
		writeJSON(w, map[string]interface{}{
			"status":    "ok",
			"node_id":   identity.NodeID,
			"node_name": identity.NodeName,
		})
	})

	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			JobID       string  `json:"job_id"`
			Model       string  `json:"model"`
			Prompt      string  `json:"prompt"`
			MaxTokens   int     `json:"max_tokens"`
			Temperature float64 `json:"temperature"`
			Messages    []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		prompt := req.Prompt
		if prompt == "" && len(req.Messages) > 0 {
			prompt = req.Messages[len(req.Messages)-1].Content
		}
		if req.Model == "" || prompt == "" {
			http.Error(w, "model and prompt are required", http.StatusBadRequest)
			return
		}
		jobID := req.JobID
		if jobID == "" {
			jobID = uuid.New().String()
		}
		job := Job{JobID: jobID, Model: req.Model, Prompt: prompt, Timestamp: time.Now().UTC(), MaxTokens: req.MaxTokens, Temperature: req.Temperature}

		a.Mu.Lock()
		a.jobs[jobID] = JobStatus{JobID: jobID, Status: "queued", Timestamp: job.Timestamp}
		a.Mu.Unlock()
		select {
		case a.JobQueue <- job:
			writeJSON(w, map[string]string{"job_id": jobID, "status": "queued"})
		default:
			a.Mu.Lock()
			delete(a.jobs, jobID)
			a.Mu.Unlock()
			http.Error(w, "job queue full", http.StatusServiceUnavailable)
		}
	})

	mux.HandleFunc("/v1/jobs/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		jobID := strings.TrimPrefix(r.URL.Path, "/v1/jobs/")
		if jobID == "" || strings.Contains(jobID, "/") {
			http.NotFound(w, r)
			return
		}
		a.Mu.RLock()
		status, ok := a.jobs[jobID]
		a.Mu.RUnlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, status)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

// processJobs processes the job queue by forwarding to the inference engine.
func (a *Agent) processJobs() {
	for job := range a.JobQueue {
		log.Printf("Processing job %s: model=%s, prompt_len=%d", job.JobID, job.Model, len(job.Prompt))
		a.setJobStatus(job.JobID, "processing", "")
		start := time.Now()
		result := a.infer(job, start)

		a.Mu.Lock()
		if status, ok := a.jobs[job.JobID]; ok {
			status.Status = "completed"
			status.Output = result.Output
			status.Error = result.Error
			status.TokensIn = result.TokensIn
			status.TokensOut = result.TokensOut
			status.LatencyMs = result.LatencyMs
			if result.Error != "" {
				status.Status = "failed"
			}
			a.jobs[job.JobID] = status
		}
		a.Mu.Unlock()
		a.reportResult(result)
	}
}

func (a *Agent) setJobStatus(jobID, status, errorMessage string) {
	a.Mu.Lock()
	defer a.Mu.Unlock()
	if current, ok := a.jobs[jobID]; ok {
		current.Status = status
		current.Error = errorMessage
		a.jobs[jobID] = current
	}
}

func (a *Agent) infer(job Job, start time.Time) JobResult {
	result := JobResult{JobID: job.JobID, Timestamp: time.Now().UTC()}
	pairURL := fmt.Sprintf("http://127.0.0.1:%d/api/chat", a.Config.PAIRPort)
	pairReq := map[string]interface{}{
		"model": job.Model,
		"messages": []map[string]string{
			{"role": "user", "content": job.Prompt},
		},
		"stream": false,
	}
	options := make(map[string]interface{})
	if job.MaxTokens > 0 {
		options["num_predict"] = job.MaxTokens
	}
	if job.Temperature > 0 {
		options["temperature"] = job.Temperature
	}
	if len(options) > 0 {
		pairReq["options"] = options
	}

	body, err := json.Marshal(pairReq)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	resp, err := a.PairClient.Post(pairURL, "application/json", bytes.NewReader(body))
	if err != nil {
		result.Error = "inference engine request failed: " + err.Error()
		result.LatencyMs = time.Since(start).Milliseconds()
		return result
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		result.Error = fmt.Sprintf("inference engine returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(message)))
		result.LatencyMs = time.Since(start).Milliseconds()
		return result
	}
	var pairResp struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	err = json.NewDecoder(resp.Body).Decode(&pairResp)
	resp.Body.Close()
	result.LatencyMs = time.Since(start).Milliseconds()
	if err != nil {
		result.Error = "inference engine response decode failed: " + err.Error()
		return result
	}
	result.Output = pairResp.Message.Content
	result.TokensIn = len(job.Prompt) / 4
	result.TokensOut = len(pairResp.Message.Content) / 4
	return result
}

func (a *Agent) reportResult(result JobResult) {
	a.enqueueResult(result)
}

// registerWithHub registers this node with the UOSA hub.
func (a *Agent) registerWithHub() bool {
	identity := a.identitySnapshot()
	body, err := json.Marshal(map[string]interface{}{
		"node_id":   identity.NodeID,
		"node_name": identity.NodeName,
		"gpus":      identity.GPUs,
		"models":    identity.Models,
		"endpoint":  identity.Endpoint,
	})
	if err != nil {
		log.Printf("Could not encode registration: %v", err)
		return false
	}
	resp, err := a.post(strings.TrimRight(a.Config.HubURL, "/")+"/v1/nodes/register", body)
	if err != nil {
		log.Printf("WARNING: Could not register with hub: %v", err)
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("WARNING: Hub registration returned HTTP %d", resp.StatusCode)
		return false
	}
	log.Printf("Registered with hub (status: %d)", resp.StatusCode)
	return true
}

// heartbeat sends periodic heartbeats to the hub and re-registers after failures.
func (a *Agent) heartbeat() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		if !a.registerWithHub() {
			a.discoverPAIR()
			a.registerWithHub()
		}
		resp, err := a.post(strings.TrimRight(a.Config.HubURL, "/")+"/v1/nodes/"+a.Identity.NodeID+"/heartbeat", []byte(`{}`))
		if err != nil {
			log.Printf("Heartbeat failed: %v", err)
			continue
		}
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			log.Printf("WARNING: Heartbeat returned HTTP %d; re-registering", resp.StatusCode)
			a.registerWithHub()
		}
	}
}

func envInt(name string, fallback int) int {
	if value := os.Getenv(name); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			log.Printf("WARNING: invalid %s=%q, using %d", name, value, fallback)
			return fallback
		}
		return parsed
	}
	return fallback
}

func main() {
	config := Config{
		HubURL:     os.Getenv("UOSA_HUB_URL"),
		HubAPIKey:  os.Getenv("UOSA_HUB_API_KEY"),
		AgentPort:  envInt("UOSA_AGENT_PORT", 8443),
		PAIRPort:   envInt("UOSA_PAIR_PORT", 11434),
		NodeName:   os.Getenv("UOSA_NODE_NAME"),
		NodeID:     os.Getenv("UOSA_NODE_ID"),
		Endpoint:   os.Getenv("UOSA_AGENT_ENDPOINT"),
		OutboxPath: os.Getenv("UOSA_AGENT_OUTBOX"),
	}
	if config.HubURL == "" {
		config.HubURL = "http://localhost:9000"
	}
	if config.OutboxPath == "" {
		config.OutboxPath = "uosa-agent-outbox.json"
	}
	if config.OutboxPath == "off" {
		config.OutboxPath = ""
	}
	agent := NewAgent(config)
	if err := agent.Start(); err != nil {
		log.Fatalf("Agent error: %v", err)
	}
}
