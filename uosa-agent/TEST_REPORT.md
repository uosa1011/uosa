# UOSA Test Report

**Date:** 2026-12-27
**Scope:** current source snapshot

## Automated checks — PASS

Both modules were checked with Go 1.22.0:

```text
(cd uosa-hub && go test ./... && go vet ./... && go test -race ./...)
(cd uosa-agent && go test ./... && go vet ./... && go test -race ./...)
```

Result: all commands exited 0.

## End-to-end smoke test — PASS

```bash
cd /home/rooter/drafts/uosa
./run_test.sh
```

Observed output:

```text
PASS: hello -> completed
PASS: fail this job -> failed
PASS: Hub restart preserves job state
PASS: authenticated persistent smoke test
PASS: UOSA local end-to-end smoke test (Hub -> Agent -> inference -> result)
```

The test builds both components and uses a fake Ollama-compatible engine with dynamic local ports. It verifies registration, heartbeat, non-empty assigned node ID, successful result, error propagation, Bearer API-key authentication, non-empty persistent Hub/Agent files and job recovery after a real Hub process restart. Unit tests also cover Hub state restoration and Agent outbox restoration.

## Installer check — PASS

```bash
UOSA_INSTALL_DIR=/home/rooter/.hermes/cache/scratch/uosa-install-test \
UOSA_SKIP_SERVICE=1 bash install.sh
UOSA_INSTALL_DIR=/home/rooter/.hermes/cache/scratch/uosa-install-test \
UOSA_SKIP_SERVICE=1 bash install-hub.sh
```

Result: `installer PASS`; both installed binaries were executable.

## Windows build and installer checks — PASS

```bash
python3 test_windows_support.py
```

Observed output:

```text
Windows cross-build PASS: uosa-hub amd64
Windows cross-build PASS: uosa-agent amd64
Windows cross-build PASS: uosa-hub arm64
Windows cross-build PASS: uosa-agent arm64
Windows support checks PASS: installer, guide and Windows PE artifacts
```

`install-windows.ps1` was also executed with PowerShell 7.4.6. Both absolute and relative install directories produced `uosa-hub.exe`, `uosa-agent.exe`, `start-uosa-hub.cmd` and `start-uosa-agent.cmd`.

## Website and dashboard checks — PASS

```bash
python3 _build.py
node test_dashboard.js
```

Observed results:

```text
UOSA site validation PASS: 6 pages and shared assets present
Dashboard regression tests PASS: live Hub URL, live rendering and explicit demo fallback
```

A separate integration run connected the dashboard to a real Hub on port 19000 and returned `LIVE · http://127.0.0.1:19000` with the demo banner hidden.

## Not covered by these tests

- Native Windows end-to-end inference and Windows Task Scheduler validation.
- Real GPU or real PAIR inference.
- Public VPS/TLS deployment.
- Production database and backup/restore.
- Multi-node production load and dropout integration tests.
- Federated training rounds.

The earlier report's claim that Heartbeat passed while Hub was unavailable is superseded by the smoke test above. The current test checks an actual running Hub and verifies `last_seen` changes.
