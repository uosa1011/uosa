# UOSA — Next Steps

**Updated:** 2026-12-27

## Current status

| Area | Status | Note |
|---|---|---|
| Go Hub + Agent | **Local preview working** | Unit, race and smoke tests pass |
| Installer | **Implemented locally** | Unix installers and PowerShell Windows installer tested in scratch directories |
| Documentation | **Updated** | Canonical launch plan and node guides added |
| Dashboard | **API-driven** | Real Hub data; demo fallback is labelled; API key field added |
| P1 core hardening | **In progress** | Atomic JSON state, API key and durable outbox implemented; production gates remain |
| Public testnet | **Not launched/verified** | No public multi-node claim |
| Federated training | **Planned** | No training-round claim |

## P1 — Hardening checklist

- [x] Add persistent Hub storage (atomic JSON with restart tests).
- [x] Add API-key authentication and authorization.
- [x] Add durable Agent result outbox.
- [x] Add graceful Hub shutdown.
- [x] Cross-build Windows amd64/arm64 artifacts and test the PowerShell installer.
- [ ] Add periodic stale-job reconciliation.
- [ ] Run a real inference-engine test.
- [ ] Run a contract test against the actual PAIR deployment.
- [ ] Test multiple nodes and node dropout.

## P2 — Public testnet checklist

- [ ] Deploy Hub on a VPS with TLS.
- [ ] Publish Agent release artifacts.
- [ ] Test `install.sh` on a fresh Ubuntu 22/24 machine.
- [ ] Test ARM64 and AMD64 artifacts.
- [x] Run Windows Go tests and the PowerShell installer on a GitHub Windows runner.
- [ ] Run native Windows end-to-end inference smoke and validate Task Scheduler on a Windows host.
- [ ] Start 10 seed nodes with public endpoints.
- [ ] Verify 24h uptime and real inference per node.
- [ ] Verify dashboard and clean URLs in production.

## P3 — Training checklist

- [ ] Define training-round protocol.
- [ ] Implement checkpoint and gradient formats.
- [ ] Run a multi-node fine-tuning round.
- [ ] Publish loss, benchmark and cost logs.

## P4 — Scale checklist

- [ ] Add reputation/Sybil policy.
- [ ] Add credit ledger and payout design.
- [ ] Add priority and latency-aware scheduling.
- [ ] Verify 1,000 nodes and 10,000 jobs with raw metrics.

## Immediate next action

Complete the remaining **P1** gates: stale-job reconciliation, real Ollama/PAIR engine tests and multi-node dropout tests. Then run the public-deployment gate, including Windows runtime validation. Do not start a “1,000 nodes” campaign before the 10-node public testnet is stable.

## Risks and mitigations

| Risk | Mitigation |
|---|---|
| Node churn | Heartbeats, health checks, durable queues |
| Bandwidth/egress cost | Compression, batching, measured pricing |
| Sybil attacks | Authenticated operators, reputation and geo policy |
| Model-quality regression | Centralized baseline and published benchmarks |
| Regulatory/privacy requirements | On-prem option and data-boundary review |

## Success metrics

Metrics are targets until measured: nodes online, completed jobs, training rounds, model quality and uptime. Each must link to a live API or published report.
