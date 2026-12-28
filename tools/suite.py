"""Packs the YAML test suite into tests/data/yaml-test-suite/cases.json.

    git clone --depth 1 -b data https://github.com/yaml/yaml-test-suite suite
    python3 -I tools/suite.py suite tests/data/yaml-test-suite/cases.json

One object per case: its id, name, YAML, expected events, whether it must be
refused, and the JSON it stands for when the suite gives one.
"""
import json
import os
import sys

suite, out = sys.argv[1], sys.argv[2]


def read(folder, name):
    path = os.path.join(folder, name)
    return open(path, encoding="utf-8", newline="").read() if os.path.exists(path) else None


cases = []
for case in sorted(os.listdir(suite)):
    folder = os.path.join(suite, case)
    if case in ("name", "tags") or not os.path.isdir(folder) or case.startswith("."):
        continue
    parts = [folder] if read(folder, "in.yaml") is not None else [os.path.join(folder, d) for d in sorted(os.listdir(folder))]
    for part in parts:
        if read(part, "in.yaml") is None:
            continue
        cases.append({
            "id": os.path.relpath(part, suite),
            "name": read(part, "===").strip(),
            "yaml": read(part, "in.yaml"),
            "events": read(part, "test.event") or "",
            "error": read(part, "error") is not None,
            "json": read(part, "in.json"),
        })

with open(out, "w", encoding="utf-8") as f:
    json.dump(cases, f, ensure_ascii=False, indent=1)
print(len(cases), "cases")
