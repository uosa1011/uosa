#!/usr/bin/env bash
set -euo pipefail

# UOSA Hub installer. Run from the source tree or provide a release artifact.
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" 2>/dev/null && pwd || true)"
INSTALL_DIR="${UOSA_INSTALL_DIR:-/usr/local/bin}"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

TMP_DIR="$(mktemp -d "${TMPDIR:-/home/rooter/.hermes/cache/scratch}/uosa-hub-install.XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT

if [[ -f "$SCRIPT_DIR/uosa-hub/main.go" ]]; then
  GO_BIN="${GO_BIN:-$(command -v go || true)}"
  if [[ -z "$GO_BIN" && -x /home/rooter/go/go/bin/go ]]; then GO_BIN=/home/rooter/go/go/bin/go; fi
  if [[ -z "$GO_BIN" ]]; then echo "Go compiler not found" >&2; exit 1; fi
  (cd "$SCRIPT_DIR/uosa-hub" && "$GO_BIN" build -o "$TMP_DIR/uosa-hub" .)
else
  : "${UOSA_HUB_BINARY_URL:?Set UOSA_HUB_BINARY_URL to the Hub release URL}"
  curl -fsSL "$UOSA_HUB_BINARY_URL" -o "$TMP_DIR/uosa-hub"
fi
chmod +x "$TMP_DIR/uosa-hub"

SUDO=""
if [[ $EUID -ne 0 && ( "$INSTALL_DIR" == "/usr/local/bin" || "${UOSA_SKIP_SERVICE:-0}" != "1" ) ]]; then
  if command -v sudo >/dev/null 2>&1; then SUDO=sudo; else echo "Root privileges required" >&2; exit 1; fi
fi
$SUDO mkdir -p "$INSTALL_DIR"
$SUDO install -m 0755 "$TMP_DIR/uosa-hub" "$INSTALL_DIR/uosa-hub"

if [[ "${UOSA_SKIP_SERVICE:-0}" != "1" ]]; then
  if ! command -v systemctl >/dev/null 2>&1; then
    echo "systemd not found; binary installed at $INSTALL_DIR/uosa-hub" >&2
    exit 0
  fi
  UNIT="${UOSA_SERVICE_FILE:-$SCRIPT_DIR/uosa-hub.service}"
  if [[ -f "$UNIT" ]]; then
    $SUDO cp "$UNIT" /etc/systemd/system/uosa-hub.service
  else
    $SUDO tee /etc/systemd/system/uosa-hub.service >/dev/null <<EOF
[Unit]
Description=UOSA Hub
After=network.target
[Service]
ExecStart=$INSTALL_DIR/uosa-hub
Environment=UOSA_HUB_PORT=9000
Environment=UOSA_HUB_STATE=/var/lib/uosa/hub-state.json
Restart=always
RestartSec=10
[Install]
WantedBy=multi-user.target
EOF
  fi
  $SUDO systemctl daemon-reload
  $SUDO systemctl enable --now uosa-hub.service
  echo "Installed and started: $INSTALL_DIR/uosa-hub"
  $SUDO systemctl status uosa-hub.service --no-pager || true
else
  echo "Installed Hub binary: $INSTALL_DIR/uosa-hub (service skipped)"
fi
