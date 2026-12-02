#!/usr/bin/env bash
# Start the harness around a gateway listening on $GW_PORT, run one scenario, stop.
#
#   client ──▶ tapA :9100 ──▶ gateway :$GW_PORT ──▶ tapB :9001 ──▶ mockbackend :9000
#
# Usage: scripts/local.sh <gateway-name> <scenario.json>
# Start the gateway yourself first, configured to use http://127.0.0.1:9001/v1 as its upstream
# (see gateways/<name>/README.md).
set -euo pipefail
GW=${1:?gateway name}; SC=${2:?scenario file}; GW_PORT=${GW_PORT:-4000}
cd "$(dirname "$0")/.."
BIN=${BIN:-bin}; go build -o "$BIN/" ./cmd/...
LOGS=${OUT:-runs}/$GW/logs; mkdir -p "$LOGS"
"$BIN"/mockbackend -addr 127.0.0.1:9000 -events "$LOGS/backend.jsonl" & P1=$!
"$BIN"/tap -name tapB -listen 127.0.0.1:9001 -upstream http://127.0.0.1:9000 -events "$LOGS/tapB.jsonl" & P2=$!
"$BIN"/tap -name tapA -listen 127.0.0.1:9100 -upstream "http://127.0.0.1:$GW_PORT" -events "$LOGS/tapA.jsonl" & P3=$!
trap 'kill $P1 $P2 $P3 2>/dev/null' EXIT
sleep 1
"$BIN"/runner run -gateway "$GW" -scenario "$SC" \
  -backend http://127.0.0.1:9000 -target http://127.0.0.1:9100/v1/chat/completions \
  -events "$LOGS/backend.jsonl,$LOGS/tapB.jsonl,$LOGS/tapA.jsonl" -out "${OUT:-runs}" ${MODEL:+-model "$MODEL"} ${AUTH:+-H "Authorization: Bearer $AUTH"}
