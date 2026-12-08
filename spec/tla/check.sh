#!/usr/bin/env bash
# Check the model under each retry policy with TLC.
# Expected: commit and resume pass; naive and silent produce counterexamples.
# Needs Java; downloads tla2tools.jar into .tools/ on first run.
set -u
cd "$(dirname "$0")"
jar=.tools/tla2tools.jar
if [ ! -f "$jar" ]; then
  mkdir -p .tools
  curl -sSL -o "$jar" https://github.com/tlaplus/tlaplus/releases/download/v1.8.0/tla2tools.jar || exit 1
fi
status=0
for policy in commit resume naive silent; do
  out=$(java -XX:+UseParallelGC -cp "$jar" tlc2.TLC -config "$policy.cfg" -workers auto -cleanup GatewayRetry.tla 2>&1)
  if echo "$out" | grep -q "No error has been found"; then got=pass; else got=fail; fi
  case $policy in commit|resume) want=pass ;; *) want=fail ;; esac
  printf '%-7s %s (expected %s)\n' "$policy" "$got" "$want"
  [ "$got" = fail ] && echo "$out" | grep -m1 "is violated" | sed 's/^/        /'
  [ "$got" = "$want" ] || status=1
done
rm -rf states GatewayRetry_TTrace_*.tla GatewayRetry_TTrace_*.bin
exit $status
