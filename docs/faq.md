# UOSA FAQ — technical preview

## Is UOSA a world model?

No. UOSA is positioned as a distributed open-model network for inference and post-training/fine-tuning. “World model” is not used as a technical claim.

## Does the current preview train a 7B model?

No. Federated training rounds, aggregation and benchmarks are planned. The current verified cycle is inference.

## Is PAIR already integrated?

The Agent supports an Ollama-compatible HTTP contract and optionally reads `/v1/node-info`. Compatibility with a specific PAIR installation must be tested and documented separately.

## Are credits and payouts implemented?

No. `total_jobs` and `total_tokens` are operational counters. A credit ledger, daily caps and fiat payouts are planned.

## Does raw data leave a node during federated learning?

This is a design goal for the future training module, not a property of the current inference preview. No federated training data pipeline is implemented yet.

## Is every model update verified?

No. Selective verification is the honest model. Critical updates may receive additional checks; this is not a guarantee of perfect honesty.

## Does the Hub survive a restart?

With `UOSA_HUB_STATE` configured, the Hub writes an atomic JSON snapshot and restores nodes and jobs on startup. Pending/processing jobs are requeued; nodes return to offline until their next heartbeat. `UOSA_HUB_STATE=off` restores the in-memory test behavior.

## How does API-key authentication work?

Set the same `UOSA_HUB_API_KEY` in the Hub and Agent. API clients send `Authorization: Bearer ...` or `X-API-Key`. `/health` remains public. TLS is still required for a public deployment because authentication alone does not encrypt traffic.

## Does the Agent retain results during a Hub outage?

Yes. When `UOSA_AGENT_OUTBOX` is configured, unacknowledged results are saved to disk, retried every 5 seconds and loaded again after an Agent restart. The outbox is removed after Hub acknowledgement.

## Is the dashboard live?

The dashboard reads Hub API endpoints. Enter the Hub URL and API key in its connection form. If the Hub is unavailable or authentication fails, it displays an explicit demo-data banner instead of presenting demo values as live telemetry.

## What license applies?

The project is licensed under Apache 2.0; see the repository `LICENSE` file. Model weights have their own licenses and must be checked separately.
