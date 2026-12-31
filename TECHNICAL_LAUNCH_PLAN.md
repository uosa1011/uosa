# UOSA — Technical Launch Plan

**Scope:** technical launch only.
**Status date:** 2026-12-27.
**Principle:** every public claim must be reproducible from a test, log or live endpoint.

## 1. Current baseline

### Implemented and verified now

- Go Hub and Agent compile with Go 1.22 for Linux and Windows (amd64/arm64 cross-build checks).
- Unit tests and `go test -race` pass in both modules.
- `run_test.sh` passes a real local HTTP cycle with a fake inference engine:
  registration → heartbeat → assignment → dispatch → inference → result.
- Successful and failed inference results are stored in the Hub job map; optional atomic JSON persistence and restart tests are implemented.
- Dashboard is implemented to read the real Hub API; demo data is explicitly labelled when the Hub is unavailable.

### Not yet true — do not claim otherwise

- No verified public `hub.uosa.io` production deployment.
- No real PAIR/GPU integration test in this repository.
- No production database deployment, TLS termination, rate limits/audit logs or verified multi-node dropout test.
- Windows Go tests and the PowerShell installer pass in GitHub Actions on a Windows runner; native Windows end-to-end inference and real PAIR/GPU integration remain open.
- No federated training round, Python SDK, credit ledger, payout or 1,000-node testnet.
- The video and old posters are concept material, not live telemetry.

## 2. Target architecture

```text
Browser / API client
        │ HTTPS
        ▼
Reverse proxy (TLS) ──▶ Hub VPS (:9000)
                           │ registry + job queue + result API
                           ▼
                    Agent HTTPS endpoint (:8443)
                           │ Ollama-compatible API
                           ▼
                    Local GPU inference engine (:11434)
```

The Hub is a coordination point, not a model shard. Agents remain responsible for local inference. For remote deployments, the Hub must be able to reach each agent through its registered `endpoint`.

## 3. Launch phases and gates

**Estimated timeline (planning ranges, not commitments):** P1 Weeks 1–3; P2 Weeks 4–8; P3 Months 3–6; P4 Months 7–12+. Assumptions: one technical operator, the current local preview, and each phase starts only after its acceptance gate passes.

### P0 — Local prototype: complete in this snapshot

**Deliverables:** Hub, Agent, tests, smoke test, docs, static website and API-driven dashboard.

**Acceptance criteria already checked:**

- `go test -race ./...` and `go vet ./...` pass in both modules.
- `./run_test.sh` returns PASS for both completed and failed jobs.
- `node test_dashboard.js` passes live/demo fallback checks and the custom Hub URL regression.
- `python3 _build.py` validates all canonical pages and shared assets.
- `python3 test_windows_support.py` cross-builds Windows amd64/arm64 Hub and Agent PE artifacts.
- The PowerShell installer was executed with PowerShell 7.4.6 and produced both Windows binaries and launchers for absolute and relative install directories.

### P1 — Production hardening: in progress

**Goal:** make one Hub safe to restart and operate.

Implemented and tested in this snapshot:

- Atomic JSON persistence for Hub nodes/jobs via `UOSA_HUB_STATE` (`off` disables it).
- Optional Bearer API-key authentication via `UOSA_HUB_API_KEY`; `/health` remains public.
- Durable Agent result outbox via `UOSA_AGENT_OUTBOX`, including restart recovery.
- Graceful Hub SIGINT/SIGTERM shutdown and job recovery after a real Hub process restart.
- Authenticated persistent end-to-end smoke test and restart/unit regression tests.

Remaining P1 work:

1. Choose and test a production database/backup strategy; JSON is the current small-deployment implementation.
2. Add rate limits, request size limits and audit logs.
3. Add periodic reconciliation of stale jobs.
4. Test with a real Ollama-compatible server and, separately, the actual PAIR deployment.
5. Add multi-node integration tests, including node dropout and duplicate registration.

**Gate:** restart Hub during a job; node registry and job history survive; one node failure does not prevent other nodes from processing jobs.

### P2 — Public testnet

**Goal:** 10 real nodes, not a demo count.

1. Provision a small VPS for Hub; configure DNS, TLS and firewall.
2. Deploy Hub with persistent storage and API-key authentication.
3. Publish Unix installers and architecture-specific Agent artifacts, plus `install-windows.ps1` for Windows.
4. Start 10 seed nodes on reachable endpoints; verify heartbeats for 24 hours.
5. Deploy the dashboard and clean URL rewrites; connect it to the public Hub.
6. Publish health/status and rollback procedures.

**Gate:** 10 unique nodes online for 24h; at least one real inference job per node; Hub restart does not lose registry; public dashboard shows actual API data.

### P3 — Distributed post-training proof

**Goal:** prove fine-tuning/federated learning separately from inference.

1. Define a training-round protocol and checkpoint format.
2. Run a small open model on 5–10 nodes with synthetic/public data.
3. Record gradients, aggregation, dropout behavior, loss and benchmarks.
4. Compare against a centralized baseline and publish the actual configuration.

**Gate:** at least one complete training round on multiple nodes; published logs and benchmark; no claim of pre-training or a “world model”.

### P4 — Controlled scale

**Goal:** 1,000 nodes and 10,000 jobs only after measurement.

- Add reputation/Sybil resistance, geo-distribution policy and credit accounting.
- Add latency-aware scheduling and enterprise dedicated-node tier.
- Measure p50/p95 latency, error rate, egress cost and node churn.
- Publish a technical report with raw metrics.

**Gate:** 1,000 unique nodes with ≥80% online rate for 7 days; 10,000 completed jobs; published benchmarks.

## 4. Exact local runbook

```bash
# Terminal 1 — Hub with persistent state and auth
cd /home/rooter/drafts/uosa/uosa-hub
go build -o uosa-hub .
export UOSA_HUB_PORT=9000
export UOSA_HUB_STATE="$PWD/hub-state.json"
export UOSA_HUB_API_KEY="replace-with-a-long-random-secret"
./uosa-hub

# Terminal 2 — Agent with the same key and durable outbox
cd /home/rooter/drafts/uosa/uosa-agent
go build -o uosa-agent .
export UOSA_HUB_URL=http://127.0.0.1:9000
export UOSA_HUB_API_KEY="replace-with-a-long-random-secret"
export UOSA_AGENT_OUTBOX="$PWD/agent-outbox.json"
export UOSA_AGENT_ENDPOINT=http://127.0.0.1:8443
export UOSA_NODE_ID=local-node
./uosa-agent

# Terminal 3 — authenticated API calls
API_KEY="replace-with-a-long-random-secret"
curl -sS http://127.0.0.1:9000/health
curl -sS http://127.0.0.1:9000/v1/nodes -H "Authorization: Bearer $API_KEY"
curl -sS -X POST http://127.0.0.1:9000/v1/jobs \
  -H "Authorization: Bearer $API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"MODEL_NAME","prompt":"Hello","max_tokens":32}'
```

If `go` is not in `PATH`, install Go 1.22 or newer and rerun the commands.

## 5. Public deployment runbook

1. **DNS/TLS:** point `hub.uosa.io` to the VPS; terminate TLS at the reverse proxy.
2. **Firewall:** allow Hub HTTPS and agent HTTPS; do not expose the inference port publicly unless required.
3. **Persistence:** configure the atomic JSON state file or a production database and run a backup/restore test.
4. **Auth:** issue a Hub API key; agents and API clients use `Authorization: Bearer ...` for registration, heartbeat, jobs and results.
5. **Agent endpoint:** set a public HTTPS URL in `UOSA_AGENT_ENDPOINT`.
6. **Service:** install `uosa-hub.service` and `uosa.service`; verify `systemctl status` and logs.
7. **Observability:** monitor `/health`, heartbeat age, queue depth, failed jobs and disk usage.
8. **Dashboard:** serve `dashboard.html` + `dashboard.js`; configure the Hub URL and API key in the dashboard form, or use `?hub=https://hub.uosa.io&api_key=...`; verify no demo banner is shown when connected.
9. **Rollback:** keep previous Hub binary/database backup and redeploy procedure.

## 6. Launch blockers and risks

| Risk | Required mitigation |
|---|---|
| Hub restart loses state | Atomic JSON store or production database + restore test |
| Agent behind NAT cannot be reached | Public agent endpoint or Hub pull-based routing |
| Hub unavailable at agent startup | Retry registration; durable outbox is implemented |
| Inference exceeds client timeout | Separate engine timeout, async jobs and streaming design |
| Sybil nodes inflate metrics | Authenticated operators + reputation/geo policy |
| Distributed inference latency | Batch workloads first; dedicated nodes for SLA |
| Unverified PAIR schema | Contract test against actual PAIR; keep Ollama fallback |
| Demo data mistaken for telemetry | Dashboard banner and docs status label |

## 7. Definition of an effective technical launch

A launch is effective when an independent operator can install an Agent, see it online, submit a real inference request and inspect its result without manual Hub intervention. Public testnet claims begin only after the P2 gate; training claims begin only after P3.
