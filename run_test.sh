#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
GO_BIN="${GO_BIN:-}"
if [[ -z "$GO_BIN" ]]; then
  GO_BIN="$(command -v go || true)"
fi
if [[ -z "$GO_BIN" && -x /home/rooter/go/go/bin/go ]]; then
  GO_BIN=/home/rooter/go/go/bin/go
fi
if [[ -z "$GO_BIN" ]]; then
  echo "Go compiler not found; set GO_BIN" >&2
  exit 1
fi

SCRATCH="${TMPDIR:-$HOME/.hermes/cache/scratch}"
mkdir -p "$SCRATCH"
WORK="$(mktemp -d "$SCRATCH/uosa-smoke.XXXXXX")"
HUB_PID=""
AGENT_PID=""
PAIR_PID=""
ALLOC_PID=""
LAST_JOB_ID=""
cleanup() {
  for pid in "$AGENT_PID" "$HUB_PID" "$PAIR_PID" "$ALLOC_PID"; do
    if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; fi
  done
  for pid in "$AGENT_PID" "$HUB_PID" "$PAIR_PID" "$ALLOC_PID"; do
    if [[ -n "$pid" ]]; then wait "$pid" 2>/dev/null || true; fi
  done
  rm -rf "$WORK"
}
trap cleanup EXIT

# Allocate three free local ports, then release them for the test processes.
PORT_FILE="$WORK/ports"
python3 - "$PORT_FILE" <<'PY' &
import socket, sys, time
sockets = [socket.socket() for _ in range(3)]
for sock in sockets:
    sock.bind(("127.0.0.1", 0))
    sock.listen()
ports = [sock.getsockname()[1] for sock in sockets]
with open(sys.argv[1], "w") as handle:
    handle.write(" ".join(map(str, ports)) + "\n")
time.sleep(60)
PY
ALLOC_PID=$!
for _ in $(seq 1 50); do
  [[ -s "$PORT_FILE" ]] && break
  sleep 0.1
done
read -r HUB_PORT AGENT_PORT PAIR_PORT < "$PORT_FILE"
kill "$ALLOC_PID" 2>/dev/null || true
wait "$ALLOC_PID" 2>/dev/null || true
ALLOC_PID=""

(
  cd "$ROOT/uosa-hub"
  "$GO_BIN" build -o "$WORK/hub" .
)
(
  cd "$ROOT/uosa-agent"
  "$GO_BIN" build -o "$WORK/agent" .
)

FAKE_PAIR_PORT="$PAIR_PORT" python3 - <<'PY' >"$WORK/pair.log" 2>&1 &
import json, os
from http.server import BaseHTTPRequestHandler, HTTPServer

class Handler(BaseHTTPRequestHandler):
    def reply(self, status, payload):
        body = json.dumps(payload).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def do_GET(self):
        if self.path == "/v1/node-info":
            self.reply(200, {"gpus": [{"name": "fake-gpu", "mem_total": 1073741824, "mem_used": 0, "utilization": 0}]})
        elif self.path in ("/v1/models", "/api/tags"):
            self.reply(200, {"models": [{"name": "test-model"}]})
        else:
            self.reply(404, {"error": "not found"})
    def do_POST(self):
        length = int(self.headers.get("Content-Length", "0"))
        payload = json.loads(self.rfile.read(length) or b"{}")
        if self.path == "/api/chat" and "fail" not in payload.get("messages", [{}])[-1].get("content", ""):
            self.reply(200, {"message": {"content": "smoke-ok"}, "done": True})
        else:
            self.reply(500, {"error": "forced failure"})
    def log_message(self, *args):
        pass

HTTPServer(("127.0.0.1", int(os.environ["FAKE_PAIR_PORT"])), Handler).serve_forever()
PY
PAIR_PID=$!
for _ in $(seq 1 50); do
  if curl -fsS "http://127.0.0.1:$PAIR_PORT/v1/models" >/dev/null 2>&1; then break; fi
  sleep 0.1
done

HUB_API_KEY="smoke-secret"
UOSA_HUB_PORT="$HUB_PORT" \
UOSA_HUB_STATE="$WORK/hub-state.json" \
UOSA_HUB_API_KEY="$HUB_API_KEY" \
"$WORK/hub" >"$WORK/hub.log" 2>&1 &
HUB_PID=$!
HUB="http://127.0.0.1:$HUB_PORT"
AGENT="http://127.0.0.1:$AGENT_PORT"
auth=(-H "Authorization: Bearer $HUB_API_KEY")

wait_url() {
  local url="$1"
  for _ in $(seq 1 80); do
    if curl -fsS "$url" >/dev/null 2>&1; then return 0; fi
    sleep 0.1
  done
  return 1
}
wait_url "$HUB/health" || { echo "Hub did not start"; cat "$WORK/hub.log"; exit 1; }

UOSA_HUB_URL="$HUB" \
UOSA_HUB_API_KEY="$HUB_API_KEY" \
UOSA_AGENT_OUTBOX="$WORK/agent-outbox.json" \
UOSA_AGENT_PORT="$AGENT_PORT" \
UOSA_PAIR_PORT="$PAIR_PORT" \
UOSA_AGENT_ENDPOINT="$AGENT" \
UOSA_NODE_ID="smoke-node" \
UOSA_NODE_NAME="smoke" \
"$WORK/agent" >"$WORK/agent.log" 2>&1 &
AGENT_PID=$!
wait_url "$AGENT/health" || { echo "Agent did not start"; cat "$WORK/agent.log"; exit 1; }

for _ in $(seq 1 80); do
  if curl -fsS "${auth[@]}" "$HUB/v1/nodes" | python3 -c 'import json,sys; raise SystemExit(0 if any(n.get("node_id") == "smoke-node" and n.get("models") == ["test-model"] for n in json.load(sys.stdin)) else 1)' 2>/dev/null; then
    break
  fi
  sleep 0.1
done

BEFORE=$(curl -fsS "${auth[@]}" "$HUB/v1/nodes/smoke-node")
sleep 1
curl -fsS "${auth[@]}" -X POST "$HUB/v1/nodes/smoke-node/heartbeat" >/dev/null
AFTER=$(curl -fsS "${auth[@]}" "$HUB/v1/nodes/smoke-node")
python3 - "$BEFORE" "$AFTER" <<'PY'
import json, sys
before, after = map(json.loads, sys.argv[1:])
assert after["last_seen"] > before["last_seen"], "heartbeat did not update last_seen"
PY

submit_and_wait() {
  local prompt="$1" expected="$2"
  local response job_id state body
  response=$(curl -fsS "${auth[@]}" -X POST "$HUB/v1/jobs" -H 'Content-Type: application/json' \
    -d "{\"model\":\"test-model\",\"prompt\":\"$prompt\",\"max_tokens\":16}")
  job_id=$(python3 -c 'import json,sys; print(json.loads(sys.argv[1])["job_id"])' "$response")
  LAST_JOB_ID="$job_id"
  python3 -c 'import json,sys; assert json.loads(sys.argv[1])["node_id"] == "smoke-node"' "$response"
  state=""
  for _ in $(seq 1 80); do
    body=$(curl -fsS "${auth[@]}" "$HUB/v1/jobs/$job_id")
    state=$(python3 -c 'import json,sys; print(json.loads(sys.argv[1]).get("status", ""))' "$body")
    [[ "$state" == "completed" || "$state" == "failed" ]] && break
    sleep 0.1
  done
  [[ "$state" == "$expected" ]] || { echo "Job $job_id: expected $expected, got $state: $body"; cat "$WORK/agent.log"; cat "$WORK/hub.log"; exit 1; }
  if [[ "$expected" == "completed" ]]; then
    python3 -c 'import json,sys; assert json.loads(sys.argv[1]).get("result") == "smoke-ok"' "$body"
  else
    python3 -c 'import json,sys; assert json.loads(sys.argv[1]).get("error")' "$body"
  fi
  echo "PASS: $prompt -> $state"
}

submit_and_wait "hello" "completed"
submit_and_wait "fail this job" "failed"

# Restart the real Hub process with the same state file and verify the last job.
kill "$HUB_PID" 2>/dev/null || true
wait "$HUB_PID" 2>/dev/null || true
UOSA_HUB_PORT="$HUB_PORT" \
UOSA_HUB_STATE="$WORK/hub-state.json" \
UOSA_HUB_API_KEY="$HUB_API_KEY" \
"$WORK/hub" >>"$WORK/hub.log" 2>&1 &
HUB_PID=$!
wait_url "$HUB/health" || { echo "Hub did not restart"; cat "$WORK/hub.log"; exit 1; }
RESTORED=$(curl -fsS "${auth[@]}" "$HUB/v1/jobs/$LAST_JOB_ID")
python3 -c 'import json,sys; job=json.loads(sys.argv[1]); assert job["job_id"] == sys.argv[2] and job["status"] in ("completed", "failed"), job' "$RESTORED" "$LAST_JOB_ID"
echo "PASS: Hub restart preserves job state"

[[ -s "$WORK/hub-state.json" ]] || { echo "Hub state file missing"; exit 1; }
[[ -s "$WORK/agent-outbox.json" ]] || { echo "Agent outbox file missing"; exit 1; }
echo "PASS: authenticated persistent smoke test"
echo "PASS: UOSA local end-to-end smoke test (Hub -> Agent -> inference -> result)"
