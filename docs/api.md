# HTTP API reference

All Hub and Agent APIs use JSON. The Hub enables CORS for the static dashboard.

When `UOSA_HUB_API_KEY` is set, every Hub route except `/health` requires `Authorization: Bearer YOUR_KEY` or `X-API-Key: YOUR_KEY`. The Agent sends the same key automatically for registration, heartbeats and result callbacks.

## Hub

| Method | Path | Body / result |
|---|---|---|
| GET | `/health` | `{"status":"ok"}` |
| POST | `/v1/nodes/register` | Requires `node_id`, `endpoint`; optional `node_name`, `gpus`, `models` |
| POST | `/v1/nodes/{id}/heartbeat` | Updates `last_seen`; 404 for unknown ID |
| GET | `/v1/nodes` | Array of node snapshots |
| GET | `/v1/nodes/{id}` | One node snapshot |
| POST | `/v1/jobs` | `{model, prompt, max_tokens?, temperature?}`; returns `job_id`, `node_id`, `status` |
| GET | `/v1/jobs/{id}` | Job with `pending`, `processing`, `completed` or `failed` status |
| POST | `/v1/jobs/{id}/result` | Agent callback with `output` or `error`, token estimates and latency |
| GET | `/v1/stats` | Node, GPU, VRAM and job counters |

## Agent

| Method | Path | Purpose |
|---|---|---|
| GET | `/health` | Agent identity and health |
| POST | `/v1/chat/completions` | Accepts Hub dispatch; returns an async `job_id` |
| GET | `/v1/jobs/{id}` | Agent-side status and result |

## Example

```bash
API_KEY="replace-with-a-long-random-secret"
curl -sS -X POST http://127.0.0.1:9000/v1/jobs \
  -H "Authorization: Bearer $API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"model":"MODEL_NAME","prompt":"Hello","max_tokens":32}'
```

Token counts are estimates based on character length divided by four. They are not a billing ledger.
