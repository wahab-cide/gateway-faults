#!/usr/bin/env bash
# Model-check one retry policy with TLC and print the result (and the trace, if any) compactly.
# usage: demo/tlc.sh POLICY
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT/spec/tla" || exit 1
jar=.tools/tla2tools.jar
if [ ! -f "$jar" ]; then
  mkdir -p .tools && curl -sSL -o "$jar" https://github.com/tlaplus/tlaplus/releases/download/v1.8.0/tla2tools.jar || exit 1
fi
meta=$(mktemp -d)  # own state directory, so two checks never collide
java -cp "$jar" tlc2.TLC -config "$1.cfg" -metadir "$meta" GatewayRetry.tla 2>/dev/null | awk '
  /is violated/            { print; next }
  /No error has been found/ { print; next }
  /^State [0-9]+:/         { split($0, a, " "); step = a[2]; sub(":", "", step); act = a[3]; gsub(/[<>]/, "", act); next }
  /delivered =/            { sub(/^\/\\ /, ""); printf "  %-3s %-9s %s\n", step, act, $0; next }
  /distinct states found/ && !/^Progress/ { print }'
rm -rf "$meta" GatewayRetry_TTrace_*
