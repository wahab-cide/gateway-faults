#!/usr/bin/env python3
"""Print the token positions one client request received, grouped by upstream attempt.

usage: demo/client-saw.py RUN_DIR REQUEST   (REQUEST is the nonce suffix, e.g. 0000)
"""
import json
import re
import sys

run, req = sys.argv[1], sys.argv[2]
tok = re.compile(r"<([^:>]+):(\d+):(\d+)>")
rows, done = {}, {}
for line in open(f"{run}/client.jsonl"):
    e = json.loads(line)
    if not e["nonce"].endswith("-" + req):
        continue
    if e["kind"] == "delta":
        for _, attempt, pos in tok.findall(e["data"]["text"]):
            rows.setdefault(int(attempt), []).append(int(pos))
    elif e["kind"] in ("usage", "done"):
        done[e["kind"]] = e["data"]

seen = set()
for attempt, positions in sorted(rows.items()):
    shown = []
    for p in positions:
        shown.append(f"[{p}]" if p in seen else str(p))
        seen.add(p)
    print(f"attempt {attempt}: " + " ".join(shown))
total = sum(len(p) for p in rows.values())
print(f"\nclient received {total} tokens, {total - len(seen)} of them duplicates (in brackets)")
if "usage" in done:
    print(f"usage reported to client: {done['usage']['completion_tokens']} completion tokens")
if "done" in done:
    d = done["done"]
    print(f"stream ended: status {d['status']}, [DONE] seen: {d['saw_done']}, finish_reason: {d['finish_reason']}")
