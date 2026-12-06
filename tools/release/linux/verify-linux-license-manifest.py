#!/usr/bin/env python3
"""Fail-closed dependency and notice audit for the Linux Wails application."""
from __future__ import annotations

import json
import subprocess
import sys
from pathlib import Path

repo_root = Path(__file__).resolve().parents[3]
app_dir = repo_root / "apps" / "desktop-player"
manifest_path = repo_root / "third_party" / "licenses" / "linux-manifest.json"
manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
if manifest.get("schema_version") != 1:
    raise SystemExit("Unsupported Linux third-party manifest schema")

result = subprocess.run(
    ["go", "list", "-deps", "-f", "{{if .Module}}{{.Module.Path}}|{{.Module.Version}}{{end}}", "."],
    cwd=app_dir,
    text=True,
    capture_output=True,
    check=True,
)
actual: dict[str, str] = {}
for line in result.stdout.splitlines():
    if not line or "|" not in line:
        continue
    module_path, version = line.split("|", 1)
    if module_path == "github.com/dongsinhho/PhotoBooth" or module_path.startswith(
        "github.com/dongsinhho/PhotoBooth/"
    ):
        continue
    actual[module_path] = version

expected: dict[str, str] = {}
for module in manifest["modules"]:
    path = module["path"]
    if path in expected:
        raise SystemExit(f"Duplicate Linux dependency manifest entry: {path}")
    expected[path] = module["version"]
    for relative in module["files"]:
        notice = repo_root / relative
        if not notice.is_file() or notice.stat().st_size == 0:
            raise SystemExit(f"Missing/empty Linux third-party notice: {relative}")

missing = sorted(actual.keys() - expected.keys())
stale = sorted(expected.keys() - actual.keys())
mismatched = sorted(
    f"{path}: expected {expected[path]}, got {actual[path]}"
    for path in actual.keys() & expected.keys()
    if actual[path] != expected[path]
)
if missing or stale or mismatched:
    print(f"Unlisted modules: {missing}", file=sys.stderr)
    print(f"Stale manifest modules: {stale}", file=sys.stderr)
    print(f"Version mismatches: {mismatched}", file=sys.stderr)
    raise SystemExit("Linux third-party dependency manifest does not match the application.")
print(f"LINUX_THIRD_PARTY_MODULES={len(actual)}")
print("LINUX_THIRD_PARTY_MANIFEST=PASS")
