# UOSA: Beginner's Guide

This guide explains how to run UOSA on your computer step by step. The main section is for Linux/macOS. For Windows, use the [Windows guide](./windows.md).

> **Current status:** the local Hub + Agent, JSON persistence, API-key authentication and durable Agent outbox are implemented and covered by tests. This is not yet a public production testnet. Real PAIR/GPU inference, TLS and multi-node deployment are separate acceptance gates.

## 1. Prerequisites

You need:

- Linux, macOS or Windows with a terminal.
- Go 1.22 or newer.
- `curl` for HTTP requests (on Windows, use `curl.exe` or `Invoke-RestMethod`).
- Python 3 for the site and Windows build checks.
- Node.js for the dashboard regression test.
- For Linux/macOS smoke testing: `run_test.sh`. For Windows build checking: `test_windows_support.py`.
- Optional: an Ollama-compatible inference engine for a real model.

Check the tools:

```bash
go version
curl --version
python3 --version
node --version
```

If `go: command not found` occurs on a development machine with a custom Go installation, add its `bin` directory to `PATH` first.

## 2. Get the project

Clone the repository:

```bash
git clone https://github.com/uosa1011/uosa.git
cd uosa
```

Alternatively, open your existing project directory. The root must contain `uosa-hub`, `uosa-agent` and `run_test.sh`.

## 3. Quick verification

The simplest first check is the automatic smoke test:

```bash
bash run_test.sh
```

The script:

1. builds Hub and Agent;
2. starts a fake Ollama-compatible engine;
3. registers a node;
4. submits successful and failed jobs;
5. checks API-key authentication and persistent files;
6. restarts Hub and verifies restored job state.

Expected result:

```text
PASS: hello -> completed
PASS: fail this job -> failed
PASS: Hub restart preserves job state
PASS: authenticated persistent smoke test
PASS: UOSA local end-to-end smoke test (Hub -> Agent -> inference -> result)
```

This is a contract test with a fake engine, not proof of real GPU or PAIR compatibility.

## 4. Start Hub manually

Open the first terminal:

```bash
cd /path/to/uosa

# Build Hub.
(cd uosa-hub && go build -o uosa-hub .)

# Configure the port, persistent state and API key.
export UOSA_HUB_PORT=9000
export UOSA_HUB_STATE="$PWD/hub-state.json"
export UOSA_HUB_API_KEY="replace-with-a-long-random-secret"

# Start Hub.
./uosa-hub/uosa-hub
```

`hub-state.json` is created next to the project. Do not delete it if you want to preserve nodes and jobs after a restart. For a fully in-memory mode, set `UOSA_HUB_STATE=off`.

Check health from another terminal:

```bash
curl -fsS http://127.0.0.1:9000/health
```

The health endpoint remains public even when an API key is enabled.

## 5. Connect an inference engine

Agent expects an Ollama-compatible HTTP API on port `11434`.

If Ollama is installed:

```bash
ollama serve
```

In another terminal, download a model, for example:

```bash
ollama pull llama3.2
```

The exact model name depends on your installation. For PAIR, inspect its actual HTTP API first: PAIR is not included in this repository and is not considered compatible without a separate test.

## 6. Start Agent manually

Open a second terminal:

```bash
cd /path/to/uosa

# Build Agent.
(cd uosa-agent && go build -o uosa-agent .)

# Configure the Hub connection and durable outbox.
export UOSA_HUB_URL=http://127.0.0.1:9000
export UOSA_HUB_API_KEY="replace-with-a-long-random-secret"
export UOSA_AGENT_OUTBOX="$PWD/agent-outbox.json"
export UOSA_AGENT_ENDPOINT=http://127.0.0.1:8443
export UOSA_NODE_ID=local-node
export UOSA_NODE_NAME=my-first-node

./uosa-agent/uosa-agent
```

Important: `UOSA_HUB_API_KEY` must be identical in Hub and Agent. `UOSA_AGENT_ENDPOINT` is the address Hub uses to reach Agent. For local development this is `127.0.0.1`; a public Hub requires a publicly reachable HTTPS endpoint.

Check Agent:

```bash
curl -fsS http://127.0.0.1:8443/health
```

## 7. Submit the first job

In a third terminal, set the same key and send the request:

```bash
API_KEY="replace-with-a-long-random-secret"

curl -sS -X POST http://127.0.0.1:9000/v1/jobs \
  -H "Authorization: Bearer $API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"llama3.2","prompt":"Hello","max_tokens":32}'
```

The response contains `job_id`, `node_id` and `status`. Save the `job_id`:

```bash
JOB_ID="paste-your-job-id-here"
curl -sS "http://127.0.0.1:9000/v1/jobs/$JOB_ID" \
  -H "Authorization: Bearer $API_KEY"
```

Expected statuses: `pending` → `processing` → `completed` or `failed`.

If the model is not found, Hub returns `no online node available`. Verify that the inference engine is running and Agent discovered the models in its logs.

## 8. Verify persistent state after restart

1. Stop Hub with `Ctrl+C`.
2. Start it again with the same `UOSA_HUB_STATE`.
3. Repeat the GET job request with the same `job_id` and API key.

Completed/failed jobs must remain in the response. Nodes are marked `offline` after restart until Agent sends a new heartbeat. Pending/processing jobs are queued again.

The Agent outbox works similarly: the result remains in `UOSA_AGENT_OUTBOX` until Hub acknowledges it.

## 9. Open the dashboard

From the project root, start a local static server:

```bash
cd /path/to/uosa
python3 -m http.server 8765 --bind 127.0.0.1
```

Open:

```text
http://127.0.0.1:8765/dashboard.html
```

Enter:

- Hub URL: `http://127.0.0.1:9000`;
- API key: your `UOSA_HUB_API_KEY`.

Dashboard sends an `Authorization: Bearer` header to Hub. If Hub is unavailable or the key is invalid, an explicit `DEMO DATA` banner appears; this is not live telemetry.

## 10. Install as systemd services

For a production-like local installation, build and install both components:

```bash
cd /path/to/uosa
bash install-hub.sh
bash install.sh
```

Then edit `/etc/systemd/system/uosa-hub.service` and `/etc/systemd/system/uosa.service`: set the same `UOSA_HUB_API_KEY`, public URLs and state/outbox paths.

Apply the changes:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now uosa-hub.service uosa.service
systemctl status uosa-hub.service uosa.service --no-pager
journalctl -u uosa-hub.service -u uosa.service -f
```

For a custom directory without systemd:

```bash
UOSA_INSTALL_DIR="$HOME/.local/bin" UOSA_SKIP_SERVICE=1 bash install-hub.sh
UOSA_INSTALL_DIR="$HOME/.local/bin" UOSA_SKIP_SERVICE=1 bash install.sh
```

## 11. Full automatic verification

```bash
cd /path/to/uosa

(cd uosa-hub && go test -race ./... && go vet ./...)
(cd uosa-agent && go test -race ./... && go vet ./...)
bash run_test.sh
node test_dashboard.js
python3 _build.py
python3 test_windows_support.py
```

## 12. Common errors

| Error | Cause and solution |
|---|---|
| `go: command not found` | Add Go to `PATH`, as described in step 1. |
| `401 unauthorized` | Check that Hub, Agent and curl/dashboard use the same API key. |
| `no online node available` | Start Agent and the inference engine; check models and heartbeat. |
| `connection refused` | Check the port and confirm that the Hub/Agent process is running. |
| `job queue full` | The queue is full; reduce load or increase the buffer in the code. |
| Node offline after restart | Expected: heartbeat must register the node again. |
| PAIR does not work | Check the actual PAIR API; the current Agent uses the Ollama-compatible contract. |

## 13. Windows

Hub and Agent can also be built for Windows. On Windows, open PowerShell in the project folder and run:

```powershell
powershell -ExecutionPolicy Bypass -File .\install-windows.ps1
```

The installer creates `uosa-hub.exe`, `uosa-agent.exe`, `start-uosa-hub.cmd` and `start-uosa-agent.cmd` in `%LOCALAPPDATA%\UOSA` (or in the directory supplied through `-InstallDir`). Edit the same API key in both `.cmd` files, then start Hub and Agent in separate terminals:

```powershell
& "$env:LOCALAPPDATA\UOSA\start-uosa-hub.cmd"
& "$env:LOCALAPPDATA\UOSA\start-uosa-agent.cmd"
```

See the [Windows guide](./windows.md) for the first job, Task Scheduler setup and troubleshooting.

## 14. Next stage

After a successful local run, move to P2: VPS, DNS/TLS, firewall, a public Agent endpoint and 10 seed nodes. Do not declare the public testnet ready until real nodes and jobs have been verified.

Additional documents: [installer](./install-agent.md), [API](./api.md), [monitoring](./monitoring.md), [FAQ](./faq.md).
