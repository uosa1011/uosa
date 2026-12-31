# UOSA — Implementation and Launch Roadmap

**Updated:** 2026-12-27
**Note:** the filename is retained for compatibility, but the current scope is technical launch. Crowdfunding, rewards and marketing are subordinate to the technical gates below.

## Phase A — Make the local control plane real

| Task | Status | Evidence |
|---|---|---|
| A1. Hub + Agent integration | **Complete for local fake-engine contract** | `run_test.sh` passes completed and failed jobs |
| A2. Installer and service files | **Implemented; fresh-VM test pending** | Unix installers, service units and `install-windows.ps1`; scratch install tests passed |
| A3. Hub persistent storage | **Implemented for single-Hub JSON; production DB pending** | Atomic JSON state, restart unit test and authenticated smoke test |
| A4. Public testnet deployment | **Pending** | Requires VPS, TLS, auth and real seed nodes |
| A5. Seed nodes | **Pending** | Target is 10 real nodes, not a demo counter |

**Phase A gate:** fresh machine installs an Agent, node appears in Hub, real inference completes, Hub restart preserves registry.

## Phase B — Production hardening

Implemented in this snapshot:

1. Atomic JSON node/job persistence with restart regression coverage.
2. Optional API-key authentication for Hub APIs and Agent callbacks.
3. Durable Agent result outbox with startup and periodic retries.
4. Graceful Hub shutdown and real-process restart verification.

Remaining Phase B work:

5. Choose a production database/backup strategy and add rate limiting, authorization policy and audit logs.
6. Add periodic stale-job reconciliation.
7. Test real Ollama-compatible inference and the exact PAIR deployment.
8. Test multiple nodes, node dropout and duplicate registration.

**Phase B gate:** restart Hub during a job; registry and job history survive; one failed node does not block other nodes.

## Phase C — Public testnet

1. Deploy Hub on a VPS behind TLS.
2. Publish architecture-specific Agent artifacts and Unix/Windows installers.
3. Start 10 seed nodes with public Agent endpoints.
4. Verify 24h heartbeat stability and real inference per node.
5. Deploy dashboard and clean URL rewrites; verify live data.

**Phase C gate:** 10 unique nodes online for 24h and reproducible job results.

## Phase D — Distributed post-training proof

1. Define training-round and checkpoint protocol.
2. Run a small open model on 5–10 nodes using synthetic/public data.
3. Implement aggregation and dropout handling.
4. Compare loss, quality, wall-clock and cost with a centralized baseline.
5. Publish raw logs and configuration.

**Phase D gate:** a complete multi-node training round and reproducible benchmark. Do not call this pre-training.

## Phase E — Controlled scale

Only after the previous gates:

- 1,000 unique nodes with ≥80% online rate for 7 days;
- 10,000 completed jobs;
- reputation/Sybil policy, credit ledger and measured egress costs;
- published technical report.

## Campaign dependency

A future campaign may use the verified artifacts, but it must not reintroduce unsupported claims. Its goal, rewards and video should be derived from the same current status as this document.
