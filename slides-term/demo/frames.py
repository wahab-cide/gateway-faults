#!/usr/bin/env python3
"""Show the broken or error SSE frames of one request on both sides of the gateway, and what the SDK raised.

usage: demo/frames.py RUN_DIR SDK_REQUEST   (e.g. sdk-0000)
"""
import json
import re
import sys

run, req = sys.argv[1], sys.argv[2]


def frames(tap):
    for line in open(f"{run}/{tap}.jsonl"):
        e = json.loads(line)
        if not (e["nonce"].endswith("-" + req) and e["kind"] == "frame"):
            continue
        data = e["data"]["data"]
        try:
            if "error" in json.loads(data):
                yield data
        except ValueError:  # not valid JSON: a malformed chunk
            yield data


for tap, side in (("tapB", "backend -> gateway"), ("tapA", "gateway -> client")):
    for f in frames(tap):
        f = re.sub(r'"id":"[^"]*",', "", f)  # the request id is noise here
        print(f"{side}:\n  data: {f[:46]}{'...' if len(f) > 46 else ''}")
for line in open(f"{run}/sdk.jsonl"):
    e = json.loads(line)
    if e["nonce"].endswith("-" + req) and e["kind"] == "done":
        d = e["data"]
        print(f"\nSDK raised {d['exc_type']}")
        print("  an OpenAI error: apps can catch it" if d["openai_error"] else "  not an OpenAI error: apps miss it")
