#!/usr/bin/env python3
"""Mark a prd.json story as passing: scripts/prd-pass.py US-002"""
import json
import sys

path = "prd.json"
with open(path, encoding="utf-8") as f:
    prd = json.load(f)
ids = set(sys.argv[1:])
for story in prd["userStories"]:
    if story["id"] in ids:
        story["passes"] = True
with open(path, "w", encoding="utf-8") as f:
    json.dump(prd, f, indent=2, ensure_ascii=False)
    f.write("\n")
