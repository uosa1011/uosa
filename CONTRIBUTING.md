# Contributing to UOSA

Thanks for contributing. UOSA is developed as an open technical project; keep changes small, tested and documented in English.

## Prerequisites

- Go 1.22 or newer
- Python 3
- Node.js 20 or newer for dashboard checks
- `curl` and Bash for the Linux/macOS smoke test
- PowerShell for Windows installer checks

## Development workflow

1. Fork the repository and create a branch with a descriptive name.
2. Make the change and run `gofmt` on modified Go files.
3. Run the relevant tests before opening a pull request.
4. Add or update regression tests for behavior changes.
5. Keep all instructions and project documents in English.
6. Open a pull request with a summary, test plan and any remaining limitations.

## Verification commands

```bash
(cd uosa-hub && go test -race ./... && go vet ./...)
(cd uosa-agent && go test -race ./... && go vet ./...)
bash run_test.sh
node test_dashboard.js
python3 _build.py
python3 test_windows_support.py
```

The end-to-end smoke test uses a fake Ollama-compatible engine. Label its result as a contract test; do not claim real GPU or PAIR compatibility without a separate real-engine test.

## Commit style

Use Conventional Commits where practical, for example `fix: preserve Hub state after restart` or `docs: translate Windows guide`.

## Security

Do not commit passwords, API keys, private tokens or local state files. See [SECURITY.md](SECURITY.md) for vulnerability reporting.
