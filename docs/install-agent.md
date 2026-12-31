# Agent installation

## Build from source

```bash
cd uosa-agent
go build -o uosa-agent .
```

On this machine, if `go` is not in `PATH`:

```bash
export PATH=/home/rooter/go/go/bin:$PATH
```

## Installer

From the repository root:

```bash
UOSA_INSTALL_DIR="$HOME/.local/bin" UOSA_SKIP_SERVICE=1 bash install.sh
```

To install the Hub as well:

```bash
UOSA_INSTALL_DIR="$HOME/.local/bin" UOSA_SKIP_SERVICE=1 bash install-hub.sh
```

For a downloaded script, provide an architecture-specific artifact:

```bash
UOSA_AGENT_BINARY_URL=https://your-release-host/uosa-agent-linux-arm64 \
UOSA_HUB_URL=https://hub.uosa.io \
UOSA_AGENT_ENDPOINT=https://agent.example.com \
./install.sh
```

The installer installs `/usr/local/bin/uosa-agent` by default and, unless `UOSA_SKIP_SERVICE=1`, enables `uosa.service`.

## Manual systemd configuration

Edit `/etc/systemd/system/uosa.service` to set:

- `UOSA_HUB_URL` — public Hub URL;
- `UOSA_HUB_API_KEY` — same Bearer key configured in the Hub;
- `UOSA_AGENT_OUTBOX` — persistent pending-result file, such as `/var/lib/uosa/agent-outbox.json`;
- `UOSA_AGENT_ENDPOINT` — public Agent URL reachable by Hub;
- `UOSA_NODE_ID` — stable operator-chosen identity;
- `UOSA_PAIR_PORT` — local inference port.

Then:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now uosa.service
systemctl status uosa.service --no-pager
journalctl -u uosa.service -f
```

## Remote deployment warning

`127.0.0.1` in `UOSA_AGENT_ENDPOINT` only works when Hub and Agent share a network namespace. A public Hub requires a publicly reachable Agent endpoint or a future pull-based routing design.
