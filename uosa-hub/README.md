# UOSA Hub

Coordination server for the UOSA technical preview. It manages node registration, heartbeats, model-aware assignment, job dispatch and result collection.

## Build and run

```bash
cd uosa-hub
go build -o uosa-hub .
export UOSA_HUB_PORT=9000
export UOSA_HUB_STATE="$PWD/hub-state.json"
export UOSA_HUB_API_KEY="replace-with-a-long-random-secret"
./uosa-hub
```

## API

| Method | Path | Description |
|---|---|---|
| GET | `/health` | Health check |
| POST | `/v1/nodes/register` | Register/refresh a node |
| POST | `/v1/nodes/{id}/heartbeat` | Heartbeat; unknown node returns 404 |
| GET | `/v1/nodes` | List nodes |
| GET | `/v1/nodes/{id}` | Get node |
| POST | `/v1/jobs` | Submit a job |
| GET | `/v1/jobs/{id}` | Get job status/result |
| POST | `/v1/jobs/{id}/result` | Receive Agent result |
| GET | `/v1/stats` | Network and job statistics |

Registration requires `node_id` and `endpoint`. GPU memory values are bytes.

Example registration:

```json
{
  "node_id": "node-001",
  "node_name": "my-node",
  "endpoint": "http://192.168.1.100:8443",
  "models": ["llama3.1:8b"],
  "gpus": [{"name":"RTX 4090","mem_total":25769803776,"mem_used":0,"utilization":0}]
}
```

Example job:

```json
{"model":"llama3.1:8b","prompt":"Hello","max_tokens":100,"temperature":0.2}
```

The submit response includes the assigned `node_id`. The Hub dispatches to the Agent and updates the job when the Agent posts a result.

## Persistence and authentication

- `UOSA_HUB_STATE` enables atomic JSON snapshots; `off` keeps the in-memory preview behavior.
- `UOSA_HUB_API_KEY` enables Bearer/`X-API-Key` authentication for all Hub routes except `/health`.
- Pending and processing jobs are requeued after a restart; previously online nodes are marked offline until their next heartbeat.

## Current limitations

The JSON store is intended for small local/single-Hub deployments. Production database/backup, TLS termination, rate limits, audit logs and horizontal scaling remain launch gates; graceful shutdown is implemented and tested. See [../TECHNICAL_LAUNCH_PLAN.md](../TECHNICAL_LAUNCH_PLAN.md).

## Tests

```bash
go test -race ./...
go vet ./...
cd .. && ./run_test.sh
```
