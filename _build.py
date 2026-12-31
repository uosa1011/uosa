"""Validate the canonical UOSA static site.

index.html is maintained directly. The _sec_*.html files are legacy fragments and
are not assembled by this script, which keeps repeated builds idempotent.
"""
from pathlib import Path

ROOT = Path(__file__).resolve().parent
PAGES = ("index.html", "platform.html", "launch.html", "docs.html", "partners.html", "dashboard.html")

for name in PAGES:
    path = ROOT / name
    if not path.is_file():
        raise SystemExit(f"missing page: {name}")
    text = path.read_text(encoding="utf-8")
    if '<html lang="en">' not in text:
        raise SystemExit(f"page language is not synchronized: {name}")
    if "/site.css" not in text:
        raise SystemExit(f"shared stylesheet missing: {name}")
    if "24,318 nodes" in text or "Epoch 412" in text:
        raise SystemExit(f"stale network metric remains: {name}")

for asset in ("site.css", "site.js", "dashboard.js", "vercel.json"):
    if not (ROOT / asset).is_file():
        raise SystemExit(f"missing asset: {asset}")

print(f"UOSA site validation PASS: {len(PAGES)} pages and shared assets present")
