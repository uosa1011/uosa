# UOSA — Strategic Implementation Plan

**Status:** current technical roadmap
**Updated:** 2026-12-27
**Scope:** technical launch only

UOSA — **Unlimited Open Source AI — The open model, built by the world**.

This document supersedes conflicting older roadmaps. The executable baseline and acceptance gates are in [TECHNICAL_LAUNCH_PLAN.md](TECHNICAL_LAUNCH_PLAN.md).

## Positioning

UOSA is a distributed network for **inference, post-training/fine-tuning, evaluation and federated learning** using open models. It is not presented as a world-model research project, a distributed pre-training network or a commodity GPU marketplace.

The technical wedge is a small, reproducible control plane: Hub coordinates nodes and jobs; Agents execute local inference and return results. Training and verification are separate milestones with their own evidence.

## Execution rules

1. Complete and verify one gate before declaring the next phase launched.
2. Every public number must come from a test, log or live API response.
3. A code change requires tests; a site change requires a deploy and live verification.
4. A blocker must name the missing resource or decision.
5. Demo material must be labelled as demo material.

## Phases

| Phase | Technical objective | Exit gate |
|---|---|---|
| P0 — Local prototype | Hub + Agent + tests + smoke test + docs/dashboard | Unit/race tests and `run_test.sh` pass |
| P1 — Hardening | Persistent JSON Hub, auth, durable outbox and graceful shutdown implemented; Windows Go tests and installer pass in CI; real-engine, native Windows end-to-end and multi-node tests remain | Restart and multi-node failure tests pass |
| P2 — Public testnet | VPS Hub, TLS, installer, 10 real seed nodes | 10 unique nodes online for 24h; real jobs complete |
| P3 — Post-training proof | Multi-node fine-tuning/federated round and benchmarks | Logs and benchmark published |
| P4 — Controlled scale | Reputation, scheduling, credits, measured scale | 1,000 nodes and 10,000 jobs targets verified |

## Current immediate actions

1. Verify a real Ollama-compatible inference engine through the authenticated Hub.
2. Verify the exact PAIR API or add an adapter; do not assume PAIR compatibility.
3. Add stale-job reconciliation and multi-node dropout tests.
4. Run the Windows runtime smoke test and test installers on fresh machines; deploy the public Hub behind TLS.
5. Only then start recruiting the public testnet.

## Long-term options — not current claims

- Federated learning with consent and optional differential privacy.
- Selective verification of critical updates.
- Fiat settlement or a separate governance mechanism, decided only when the economy exists.
- Dedicated-node enterprise tier for latency-sensitive workloads.

## Non-goals for the current launch

- No claim of a 1,000-node network before measurement.
- No claim of a trained 7B model before a training run and benchmark.
- No unsupported energy, token, ownership or crowdfunding metrics on technical pages.
