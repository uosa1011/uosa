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
    if text.count("https://github.com/uosa1011/uosa") < 2:
        raise SystemExit(f"GitHub icon link missing from header or footer: {name}")
    if 'class="github-link"' not in text:
        raise SystemExit(f"GitHub icon styling missing: {name}")

css = (ROOT / "site.css").read_text(encoding="utf-8")
for marker in ("--ease-spring", "@starting-style", "animation-timeline: view()", "prefers-reduced-motion: reduce"):
    if marker not in css:
        raise SystemExit(f"shared motion marker missing: {marker}")

launch = (ROOT / "launch.html").read_text(encoding="utf-8")
for marker in ("Estimated timeline", "Weeks 1–3", "Weeks 4–8", "Months 3–6", "Months 7–12+"):
    if marker not in launch:
        raise SystemExit(f"realistic timeline marker missing: {marker}")
for stale in ("100 home GPUs on the testnet by day 30", "500+ nodes", "5,000+ nodes"):
    if stale in launch:
        raise SystemExit(f"unrealistic timeline claim remains: {stale}")

for asset in ("site.css", "site.js", "dashboard.js", "vercel.json"):
    if not (ROOT / asset).is_file():
        raise SystemExit(f"missing asset: {asset}")

print(f"UOSA site validation PASS: {len(PAGES)} pages and shared assets present")
