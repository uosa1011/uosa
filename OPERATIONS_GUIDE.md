# UOSA Operations Guide

**Updated:** 2026-12-27
**Scope:** current local technical preview

## Architecture

```text
Client → Hub :9000 → Agent :8443 → Ollama-compatible engine :11434
             ↑                         |
             └──── result callback ◄────┘
```

The Hub keeps node/job state in memory by default for tests and can persist an atomic JSON snapshot with `UOSA_HUB_STATE`. Optional API-key authentication is configured with `UOSA_HUB_API_KEY`. The Agent keeps job status in memory and stores unacknowledged results in `UOSA_AGENT_OUTBOX`. These features support local restart tests; production TLS, multi-node operation and a production database remain separate gates.

## Build

Go 1.22+ is required. The Go services are cross-platform. On this Linux machine:

```bash
export PATH=/home/rooter/go/go/bin:$PATH
cd /home/rooter/drafts/uosa/uosa-hub
go build -o uosa-hub .
cd /home/rooter/drafts/uosa/uosa-agent
go build -o uosa-agent .
```

## Run locally

Terminal 1:

```bash
cd /home/rooter/drafts/uosa/uosa-hub
export UOSA_HUB_PORT=9000
export UOSA_HUB_STATE="$PWD/hub-state.json"
export UOSA_HUB_API_KEY="replace-with-a-long-random-secret"
./uosa-hub
```

Terminal 2:

```bash
cd /home/rooter/drafts/uosa/uosa-agent
export UOSA_HUB_URL=http://127.0.0.1:9000
export UOSA_HUB_API_KEY="replace-with-a-long-random-secret"
export UOSA_AGENT_OUTBOX="$PWD/agent-outbox.json"
export UOSA_AGENT_ENDPOINT=http://127.0.0.1:8443
export UOSA_NODE_ID=local-node
./uosa-agent
```

The Agent discovers models from `/v1/models` or `/api/tags` on the local inference port. If no engine is running, it continues and retries discovery/registration; jobs will fail until an engine is available.

## Configuration

| Variable | Default | Component |
|---|---|---|
| `UOSA_HUB_PORT` | `9000` | Hub |
| `UOSA_HUB_STATE` | `hub-state.json`; `off` disables persistence | Hub |
| `UOSA_HUB_API_KEY` | empty (auth disabled) | Hub and Agent |
| `UOSA_HUB_URL` | `http://localhost:9000` | Agent |
| `UOSA_AGENT_OUTBOX` | `uosa-agent-outbox.json`; `off` disables file persistence | Agent |
| `UOSA_AGENT_PORT` | `8443` | Agent |
| `UOSA_PAIR_PORT` | `11434` | Agent |
| `UOSA_NODE_ID` | hostname | Agent |
| `UOSA_NODE_NAME` | hostname | Agent |
| `UOSA_AGENT_ENDPOINT` | `http://127.0.0.1:<agent-port>` | Agent |

## API

| Method | Hub path | Purpose |
|---|---|---|
| GET | `/health` | Health |
| POST | `/v1/nodes/register` | Register/refresh node; requires `node_id` and `endpoint` |
| POST | `/v1/nodes/{id}/heartbeat` | Update heartbeat; unknown ID returns 404 |
| GET | `/v1/nodes` | List nodes |
| GET | `/v1/nodes/{id}` | Get node |
| POST | `/v1/jobs` | Submit inference job |
| GET | `/v1/jobs/{id}` | Get job status/result |
| POST | `/v1/jobs/{id}/result` | Agent result callback |
| GET | `/v1/stats` | Network/job counters |

Agent API:

| Method | Path | Purpose |
|---|---|---|
| GET | `/health` | Agent health |
| POST | `/v1/chat/completions` | Accept Hub dispatch |
| GET | `/v1/jobs/{id}` | Agent-side job status |

See [docs/api.md](docs/api.md) for request/response details.

## Submit and poll a job

```bash
API_KEY="replace-with-a-long-random-secret"
curl -sS -X POST http://127.0.0.1:9000/v1/jobs \
  -H "Authorization: Bearer $API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"MODEL_NAME","prompt":"Hello","max_tokens":32}'

curl -sS http://127.0.0.1:9000/v1/jobs/JOB_ID \
  -H "Authorization: Bearer $API_KEY"
```

A successful submission returns a non-empty `node_id`. Job statuses are `pending`, `processing`, `completed` and `failed`.

## Automated tests

```bash
cd /home/rooter/drafts/uosa
./run_test.sh
(cd uosa-hub && go test -race ./... && go vet ./...)
(cd uosa-agent && go test -race ./... && go vet ./...)
python3 test_windows_support.py
```

The smoke test uses dynamic local ports and a fake inference engine. It is not a real GPU benchmark.

## Installer

```bash
UOSA_INSTALL_DIR="$HOME/.local/bin" UOSA_SKIP_SERVICE=1 bash install-hub.sh
UOSA_INSTALL_DIR="$HOME/.local/bin" UOSA_SKIP_SERVICE=1 bash install.sh
```

For downloaded Unix scripts, set `UOSA_HUB_BINARY_URL` and `UOSA_AGENT_BINARY_URL` to architecture-specific release artifacts. The systemd units are `uosa-hub.service` and `uosa.service`; edit their environment for the public Hub, API key and public Agent endpoint.

On Windows, use the PowerShell installer instead:

```powershell
powershell -ExecutionPolicy Bypass -File .\install-windows.ps1
```

It creates `.exe` binaries and `.cmd` launchers. See [docs/windows.md](docs/windows.md).

## Troubleshooting

| Symptom | Check |
|---|---|
| Hub `connection refused` | Hub process and `UOSA_HUB_PORT` |
| Agent `connection refused` | Inference engine on `UOSA_PAIR_PORT` |
| No matching model | Model inventory returned by engine and registered with Hub |
| Heartbeat 404 | Stable `UOSA_NODE_ID`; re-registration should recover |
| Job stays `processing` | Hub → Agent dispatch and Agent → Hub result callback |
| Node offline after 60s | Agent heartbeat every 30s; check network/process |

## Current limitations

- Hub state is in memory unless `UOSA_HUB_STATE` is configured; JSON persistence is tested, but no production database/backup is deployed.
- API-key authentication is optional and implemented; TLS termination and rate limits/audit logs remain production work.
- Agent result outbox is durable; graceful Hub shutdown is implemented, while stale-job reconciliation and multi-node dropout tests remain open.
- Windows amd64/arm64 cross-builds are checked by `test_windows_support.py`; runtime validation on a physical Windows host remains open.
- No real PAIR/GPU verification in the automated test.
- No federated training, credit ledger, payouts or Python SDK.
- Token counts are character-length estimates, not billing records.

See [TECHNICAL_LAUNCH_PLAN.md](TECHNICAL_LAUNCH_PLAN.md) for production gates.
