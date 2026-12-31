# Inference engine and PAIR setup

## Supported contract

The Agent currently expects an Ollama-compatible HTTP API on `127.0.0.1:${UOSA_PAIR_PORT}` (default `11434`):

- `GET /v1/node-info` — optional GPU inventory;
- `GET /v1/models` or `GET /api/tags` — model inventory;
- `POST /api/chat` — non-streaming inference.

NVIDIA PAIR is **not bundled** with this repository. Test the exact PAIR deployment before claiming PAIR compatibility. If PAIR exposes a different API, add an adapter rather than silently assuming the schema.

## Local Ollama-compatible example

```bash
# Start your engine using its normal installation procedure.
curl -sS http://127.0.0.1:11434/api/tags
curl -sS -X POST http://127.0.0.1:11434/api/chat \
  -H 'Content-Type: application/json' \
  -d '{"model":"MODEL_NAME","messages":[{"role":"user","content":"Hello"}],"stream":false}'
```

Then start the Agent with the same port:

```bash
UOSA_PAIR_PORT=11434 UOSA_HUB_URL=http://127.0.0.1:9000 \
UOSA_AGENT_ENDPOINT=http://127.0.0.1:8443 ./uosa-agent
```

## Verification

1. Confirm the model name exactly matches the Hub registration inventory.
2. Run `./run_test.sh` for the deterministic fake-engine contract test.
3. Run one real inference through the Hub and inspect `GET /v1/jobs/{id}`.
4. Check Agent logs for HTTP status and decode errors.

The smoke test uses a fake engine so it remains reproducible without a GPU.
