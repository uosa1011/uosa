# Hardware and network requirements

## Current technical preview

The UOSA Agent itself is a lightweight Go HTTP service. It does not impose a fixed GPU or VRAM requirement. Requirements are determined by the inference engine and model you run.

| Component | Minimum for local smoke test | Recommended for inference |
|---|---|---|
| CPU/RAM | Any machine capable of running Go 1.22+ | 16 GB RAM or more |
| Storage | Binary and logs | 50 GB+ for models/checkpoints |
| GPU | Not required for a fake-engine test | Enough VRAM for the selected model |
| Network | Loopback | Public HTTPS endpoint reachable by Hub |

A 7B model typically needs substantially more VRAM than a small test model; use the engine's actual memory report rather than a marketing estimate.

## Remote node checklist

- Set `UOSA_AGENT_ENDPOINT` to a public HTTPS URL.
- Allow Hub → Agent traffic through firewall/NAT.
- Keep `UOSA_NODE_ID` stable across restarts.
- Use a dedicated inference port; do not expose it publicly unless required.
- Monitor heartbeat age and disk usage.

## What is not guaranteed yet

Hardware attestation, Sybil resistance, energy measurement and credit payouts are planned launch features, not implemented in the current preview.
