# Monitoring and troubleshooting

## Health and inventory

```bash
API_KEY="replace-with-a-long-random-secret"
curl -sS http://127.0.0.1:9000/health
curl -sS http://127.0.0.1:9000/v1/stats -H "Authorization: Bearer $API_KEY"
curl -sS http://127.0.0.1:9000/v1/nodes -H "Authorization: Bearer $API_KEY"
curl -sS http://127.0.0.1:8443/health
```

## Logs

```bash
journalctl -u uosa.service -u uosa-hub.service -f
# or, for foreground processes:
# watch the Agent and Hub stdout/stderr logs
```

## Persistent state

```bash
# Configure these before starting the services.
export UOSA_HUB_STATE=/var/lib/uosa/hub-state.json
export UOSA_AGENT_OUTBOX=/var/lib/uosa/agent-outbox.json

# Inspect the atomic snapshots after a clean shutdown/restart test.
ls -l "$UOSA_HUB_STATE" "$UOSA_AGENT_OUTBOX"
```

## Common failures

| Symptom | Check |
|---|---|
| `401 unauthorized` | Hub and Agent API keys differ; check the Bearer header in curl/dashboard. |
| `no online node available` | Agent registered? Models discovered? Heartbeat current? |
| `endpoint` empty | Agent registration includes `UOSA_AGENT_ENDPOINT`; Hub requires it. |
| Heartbeat 404 | Node ID changed or node was never registered; stable `UOSA_NODE_ID` fixes duplicates. |
| Job stays `processing` | Check Hub → Agent dispatch and Agent result callback logs. |
| Job `failed` | Read Hub `error` and Agent logs; check inference HTTP status. |
| Node goes offline | Heartbeat interval is 30s; Hub timeout is 60s. Check network and process. |

## Verification commands

```bash
./run_test.sh
(cd uosa-hub && go test -race ./... && go vet ./...)
(cd uosa-agent && go test -race ./... && go vet ./...)
```

`run_test.sh` uses a fake inference engine and dynamic local ports. It also enables API-key authentication and verifies persistent Hub/Agent files. It is a contract test, not a substitute for a real GPU test.
