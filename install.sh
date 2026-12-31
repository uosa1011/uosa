#!/usr/bin/env bash
set -euo pipefail

# UOSA Agent installer. Run from the source tree to build locally, or pipe the
# script into bash with UOSA_AGENT_BINARY_URL set to a release artifact.
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" 2>/dev/null && pwd || true)"
INSTALL_DIR="${UOSA_INSTALL_DIR:-/usr/local/bin}"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

TMP_DIR="$(mktemp -d "${TMPDIR:-/home/rooter/.hermes/cache/scratch}/uosa-install.XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT

if [[ -f "$SCRIPT_DIR/uosa-agent/main.go" ]]; then
  GO_BIN="${GO_BIN:-$(command -v go || true)}"
  if [[ -z "$GO_BIN" && -x /home/rooter/go/go/bin/go ]]; then GO_BIN=/home/rooter/go/go/bin/go; fi
  if [[ -z "$GO_BIN" ]]; then echo "Go compiler not found" >&2; exit 1; fi
  (cd "$SCRIPT_DIR/uosa-agent" && "$GO_BIN" build -o "$TMP_DIR/uosa-agent" .)
else
  : "${UOSA_AGENT_BINARY_URL:?Set UOSA_AGENT_BINARY_URL to the Agent release URL}"
  curl -fsSL "$UOSA_AGENT_BINARY_URL" -o "$TMP_DIR/uosa-agent"
fi
chmod +x "$TMP_DIR/uosa-agent"

SUDO=""
if [[ $EUID -ne 0 && ( "$INSTALL_DIR" == "/usr/local/bin" || "${UOSA_SKIP_SERVICE:-0}" != "1" ) ]]; then
  if command -v sudo >/dev/null 2>&1; then SUDO=sudo; else echo "Root privileges required" >&2; exit 1; fi
fi
$SUDO mkdir -p "$INSTALL_DIR"
$SUDO install -m 0755 "$TMP_DIR/uosa-agent" "$INSTALL_DIR/uosa-agent"

if [[ "${UOSA_SKIP_SERVICE:-0}" != "1" ]]; then
  if ! command -v systemctl >/dev/null 2>&1; then
    echo "systemd not found; binary installed at $INSTALL_DIR/uosa-agent" >&2
    exit 0
  fi
  UNIT="${UOSA_SERVICE_FILE:-$SCRIPT_DIR/uosa.service}"
  if [[ -f "$UNIT" ]]; then
    $SUDO cp "$UNIT" /etc/systemd/system/uosa.service
  else
    $SUDO tee /etc/systemd/system/uosa.service >/dev/null <<EOF
[Unit]
Description=UOSA Agent
After=network.target
[Service]
ExecStart=$INSTALL_DIR/uosa-agent
Environment=UOSA_HUB_URL=${UOSA_HUB_URL:-http://127.0.0.1:9000}
Environment=UOSA_AGENT_ENDPOINT=${UOSA_AGENT_ENDPOINT:-http://127.0.0.1:8443}
Restart=always
RestartSec=10
[Install]
WantedBy=multi-user.target
EOF
  fi
  $SUDO systemctl daemon-reload
  $SUDO systemctl enable --now uosa.service
  echo "Installed and started: $INSTALL_DIR/uosa-agent"
  $SUDO systemctl status uosa.service --no-pager || true
else
  echo "Installed binary: $INSTALL_DIR/uosa-agent (service skipped)"
fi
