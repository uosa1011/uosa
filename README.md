# UOSA — Unlimited Open Source AI

**The open model, built by the world.**

UOSA is a distributed open-model network: inference, post-training/fine-tuning and federated learning. This repository contains the current technical preview and the launch roadmap.

> **Current status (2026-12-27): technical preview, not a public production testnet.**
> Hub and Agent compile and pass local unit, race and end-to-end smoke tests. Atomic JSON persistence, API-key authentication, a durable Agent outbox and graceful Hub shutdown are implemented and tested. Windows Go tests and the PowerShell installer pass in GitHub Actions; native Windows end-to-end inference and a real GPU/PAIR deployment remain launch gates. Do not present demo metrics as live network telemetry.

[![CI](https://github.com/uosa1011/uosa/actions/workflows/ci.yml/badge.svg)](https://github.com/uosa1011/uosa/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/uosa1011/uosa)](LICENSE)

## Repository

```bash
git clone https://github.com/uosa1011/uosa.git
cd uosa
```

The repository uses `main` as its default branch. See [CONTRIBUTING.md](CONTRIBUTING.md) for the development workflow and [SECURITY.md](SECURITY.md) for vulnerability reporting.

## Architecture

```text
Client
  │  POST /v1/jobs
  ▼
UOSA Hub (:9000)  ── dispatch ──▶  UOSA Agent (:8443)  ──▶  Ollama-compatible engine (:11434)
  ▲                                      │
  └──────── result callback ─────────────┘
```

- `uosa-hub`: node registry, model-aware assignment, heartbeat timeout, job queue and result API.
- `uosa-agent`: stable node identity, registration/heartbeat, inference forwarding, job status and result callback.
- The inference engine is currently accessed through its Ollama-compatible HTTP API. NVIDIA PAIR compatibility must be verified against the actual PAIR deployment; no PAIR runtime is bundled here.

## Quickstart (local)

Requirements: Go 1.22+, `curl`, and an Ollama-compatible inference server if you want a real model. The commands below are for Linux/macOS; Windows instructions are in the [Windows guide](docs/windows.md).

```bash
# Terminal 1 — Hub (persistent state + API key)
cd uosa-hub
go build -o uosa-hub .
export UOSA_HUB_PORT=9000
export UOSA_HUB_STATE="$PWD/hub-state.json"
export UOSA_HUB_API_KEY="replace-with-a-long-random-secret"
./uosa-hub
```

In another terminal:

```bash
# Terminal 2 — Agent
cd uosa-agent
go build -o uosa-agent .
export UOSA_HUB_URL=http://127.0.0.1:9000
export UOSA_HUB_API_KEY="replace-with-a-long-random-secret"
export UOSA_AGENT_OUTBOX="$PWD/agent-outbox.json"
export UOSA_AGENT_ENDPOINT=http://127.0.0.1:8443
export UOSA_NODE_ID=local-node
./uosa-agent
```

Submit a job to the Hub:

```bash
# Terminal 3 — use the same API key
API_KEY="replace-with-a-long-random-secret"
curl -sS -X POST http://127.0.0.1:9000/v1/jobs \
  -H "Authorization: Bearer $API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"MODEL_NAME","prompt":"Hello","max_tokens":32}'
```

The response contains `job_id` and the assigned `node_id`. Poll `GET /v1/jobs/{job_id}` until `completed` or `failed`.

### Windows quickstart

On Windows, run the PowerShell installer from the project root:

```powershell
powershell -ExecutionPolicy Bypass -File .\install-windows.ps1
```

It builds `uosa-hub.exe` and `uosa-agent.exe` and creates `start-uosa-hub.cmd` and `start-uosa-agent.cmd`. See the [Windows guide](docs/windows.md) for configuration, launch and Task Scheduler setup.

## Automated verification

```bash
./run_test.sh
```

The smoke test builds both components, starts them with a fake Ollama-compatible engine, and verifies:

- node registration and heartbeat;
- a non-empty assigned `node_id`;
- successful inference and `completed` result;
- inference error propagation and `failed` result;
- Bearer API-key authentication on Hub API calls;
- non-empty Hub state and Agent outbox files.

Additional checks:

```bash
(cd uosa-hub && go test -race ./... && go vet ./...)
(cd uosa-agent && go test -race ./... && go vet ./...)
node test_dashboard.js
python3 _build.py
python3 test_windows_support.py
```

## HTTP API

| Component | Method and path | Purpose |
|---|---|---|
| Hub | `GET /health` | Health check |
| Hub | `POST /v1/nodes/register` | Register/refresh a node; `node_id` and `endpoint` required |
| Hub | `POST /v1/nodes/{id}/heartbeat` | Heartbeat; unknown nodes return 404 |
| Hub | `GET /v1/nodes`, `GET /v1/nodes/{id}` | Node inventory |
| Hub | `POST /v1/jobs` | Submit `{model, prompt, max_tokens?, temperature?}` |
| Hub | `GET /v1/jobs/{id}` | Job status/result |
| Hub | `POST /v1/jobs/{id}/result` | Agent result callback |
| Hub | `GET /v1/stats` | Network/job counters |
| Agent | `GET /health` | Agent health |
| Agent | `POST /v1/chat/completions` | Hub-to-agent inference request |
| Agent | `GET /v1/jobs/{id}` | Agent-side job status |

## Configuration

| Variable | Default | Meaning |
|---|---|---|
| `UOSA_HUB_PORT` | `9000` | Hub listen port |
| `UOSA_HUB_STATE` | `hub-state.json`; `off` disables persistence | Hub atomic JSON state file |
| `UOSA_HUB_API_KEY` | empty (auth disabled) | Shared Hub/Agent Bearer key |
| `UOSA_HUB_URL` | `http://localhost:9000` | Agent's Hub URL |
| `UOSA_AGENT_OUTBOX` | `uosa-agent-outbox.json`; `off` disables file persistence | Agent pending-result file |
| `UOSA_AGENT_PORT` | `8443` | Agent listen port |
| `UOSA_PAIR_PORT` | `11434` | Local inference engine port |
| `UOSA_NODE_ID` | hostname | Stable node identity |
| `UOSA_NODE_NAME` | hostname | Display name |
| `UOSA_AGENT_ENDPOINT` | `http://127.0.0.1:<agent-port>` | Endpoint reachable by Hub |

For a remote Hub, `UOSA_AGENT_ENDPOINT` must be a public HTTPS URL reachable from the Hub, not `127.0.0.1`.

## Installer

From this source tree:

```bash
UOSA_INSTALL_DIR="$HOME/.local/bin" UOSA_SKIP_SERVICE=1 bash install-hub.sh
UOSA_INSTALL_DIR="$HOME/.local/bin" UOSA_SKIP_SERVICE=1 bash install.sh
```

On Windows:

```powershell
powershell -ExecutionPolicy Bypass -File .\install-windows.ps1
```

For downloaded Unix scripts, set `UOSA_HUB_BINARY_URL` and `UOSA_AGENT_BINARY_URL` to architecture-specific release artifacts. The Unix installers create or update systemd services unless `UOSA_SKIP_SERVICE=1` is set. The Windows installer creates `.exe` binaries and `.cmd` launchers instead.

## Documentation

- [Technical launch plan](TECHNICAL_LAUNCH_PLAN.md) — phases, gates, deployment runbook and acceptance criteria.
- [Beginner guide](docs/beginner-guide.md) — detailed step-by-step installation and troubleshooting instructions in English.
- [Windows guide](docs/windows.md) — PowerShell installer, `.cmd` launchers and Windows troubleshooting.
- [Operations guide](OPERATIONS_GUIDE.md) — exact commands, API and failure handling.
- [Node guides](docs/) — hardware, inference engine, installation, monitoring and FAQ.
- [Strategic audit](UOSA_STARTUP_ANALYSIS.md) — strengths, weaknesses and honest positioning.
- [Contributing guide](CONTRIBUTING.md) — development workflow and verification commands.
- [Security policy](SECURITY.md) — vulnerability reporting and security expectations.
- [Code of conduct](CODE_OF_CONDUCT.md) — community standards.

## Website

The static site uses shared assets in `site.css` and `site.js`; the dashboard is implemented in `dashboard.html` + `dashboard.js`. `launch.html` is the public technical launch plan.

- `index.html`, `platform.html`, `launch.html`, `docs.html`, `partners.html`, `dashboard.html` — canonical pages.
- `vercel.json` — clean URL rewrites for `/platform`, `/launch`, `/docs`, `/partners`, `/dashboard`.
- `_build.py` — idempotent site validation; legacy `_sec_*.html` fragments are not assembled.

Validate the site after editing:

```bash
python3 _build.py
```

## Launch boundary

The current preview provides a working local Hub + Agent, optional atomic JSON persistence, optional API-key authentication, a durable Agent outbox and graceful Hub shutdown. Windows Go tests and the PowerShell installer pass in GitHub Actions; native Windows end-to-end inference validation remains a launch gate. It does **not** yet provide production TLS, verified real PAIR/GPU inference, federated training rounds, a Python SDK, payouts or a verified 1,000-node network. Production database selection, rate limits, audit logs and multi-node failure tests remain explicit milestones in [TECHNICAL_LAUNCH_PLAN.md](TECHNICAL_LAUNCH_PLAN.md).
