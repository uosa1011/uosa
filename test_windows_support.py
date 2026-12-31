#!/usr/bin/env python3
"""Cross-platform release checks for the Windows Hub and Agent artifacts."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parent
GO = os.environ.get("GO_BIN") or shutil.which("go")
if GO is None and Path("/home/rooter/go/go/bin/go").exists():
    GO = "/home/rooter/go/go/bin/go"


def main() -> int:
    required = [ROOT / "install-windows.ps1", ROOT / "docs" / "windows.md"]
    missing = [str(path) for path in required if not path.is_file()]
    if missing:
        print("Windows support check FAIL: missing " + ", ".join(missing))
        return 1
    if GO is None:
        print("Windows support check FAIL: Go compiler not found")
        return 1

    script = (ROOT / "install-windows.ps1").read_text(encoding="utf-8")
    for variable in ("UOSA_HUB_STATE", "UOSA_HUB_API_KEY", "UOSA_AGENT_OUTBOX", "UOSA_HUB_URL", "UOSA_AGENT_ENDPOINT"):
        if variable not in script:
            print(f"Windows support check FAIL: installer does not configure {variable}")
            return 1

    with tempfile.TemporaryDirectory(prefix="uosa-windows-") as temp_dir:
        for architecture in ("amd64", "arm64"):
            for module, name in (("uosa-hub", "uosa-hub"), ("uosa-agent", "uosa-agent")):
                output = Path(temp_dir) / f"{name}-{architecture}.exe"
                env = os.environ.copy()
                env.update({"GOOS": "windows", "GOARCH": architecture})
                subprocess.run([GO, "build", "-o", str(output), "."], cwd=ROOT / module, env=env, check=True)
                if output.read_bytes()[:2] != b"MZ":
                    print(f"Windows support check FAIL: {name}-{architecture}.exe is not a Windows PE executable")
                    return 1
                print(f"Windows cross-build PASS: {name} {architecture}")

    print("Windows support checks PASS: installer, guide and Windows PE artifacts")
    return 0


if __name__ == "__main__":
    sys.exit(main())
