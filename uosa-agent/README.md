# UOSA Agent

Node Agent for the UOSA technical preview. It registers with a Hub, accepts inference dispatches, forwards them to an Ollama-compatible engine and reports results.

## Build and run

```bash
cd uosa-agent
go build -o uosa-agent .
export UOSA_HUB_URL=http://127.0.0.1:9000
export UOSA_HUB_API_KEY="replace-with-a-long-random-secret"
export UOSA_AGENT_OUTBOX="$PWD/agent-outbox.json"
export UOSA_AGENT_ENDPOINT=http://127.0.0.1:8443
export UOSA_NODE_ID=local-node
./uosa-agent
```

## Configuration

| Variable | Default |
|---|---|
| `UOSA_HUB_URL` | `http://localhost:9000` |
| `UOSA_HUB_API_KEY` | empty (auth disabled) |
| `UOSA_AGENT_OUTBOX` | `uosa-agent-outbox.json`; `off` disables file persistence |
| `UOSA_AGENT_PORT` | `8443` |
| `UOSA_PAIR_PORT` | `11434` |
| `UOSA_NODE_ID` | hostname |
| `UOSA_NODE_NAME` | hostname |
| `UOSA_AGENT_ENDPOINT` | `http://127.0.0.1:<port>` |

For a remote Hub, set `UOSA_AGENT_ENDPOINT` to a public HTTPS URL reachable by the Hub.

## API

- `GET /health` — health and identity.
- `POST /v1/chat/completions` — accepts `{job_id?, model, prompt/messages, max_tokens?, temperature?}` and returns an async job ID.
- `GET /v1/jobs/{id}` — returns stored status and result; unknown IDs return 404.

The Agent sends results to `POST /v1/jobs/{id}/result` on the Hub.

## Inference contract

The Agent expects:

- optional `GET /v1/node-info` for GPU inventory;
- `GET /v1/models` or `GET /api/tags` for models;
- `POST /api/chat` for non-streaming inference.

PAIR is not bundled. Compatibility with a specific PAIR installation must be verified against its actual API.

## Reliability behavior

- Node ID is stable when configured; hostname is the fallback.
- Registration and discovery are retried during heartbeat cycles.
- Job queue is bounded to 100 entries; overflow returns HTTP 503.
- Inference HTTP errors become `failed` job results.
- Unacknowledged Hub results are persisted in the Agent outbox and retried every 5 seconds and at startup.
- `UOSA_HUB_API_KEY` is sent as a Bearer token on registration, heartbeat and result requests.
- SIGINT/SIGTERM triggers HTTP server shutdown.

## Tests

```bash
go test -race ./...
go vet ./...
cd .. && ./run_test.sh
```

See [TEST_REPORT.md](TEST_REPORT.md) for the current verification record.
