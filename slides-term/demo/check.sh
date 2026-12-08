#!/usr/bin/env bash
# Run the real checker over one recorded run and print its summary and first violations.
# usage: demo/check.sh GATEWAY/RUN_ID [LINES]
source "$(dirname "$0")/env.sh"
runner="$ROOT/bin/runner"
[ -x "$runner" ] || (cd "$ROOT" && go build -o bin/ ./cmd/runner) || exit 1
cd "$RUNS" && "$runner" check "$1" | head -n "${2:-7}" \
  | sed -E "s# → $1/?##; s/[a-z0-9-]+-[0-9]{6}-[0-9a-f]{6}-//" | awk '{ if (length($0) > 76) print substr($0, 1, 73) "..."; else print }'
