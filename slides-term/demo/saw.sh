#!/usr/bin/env bash
# usage: demo/saw.sh GATEWAY/RUN_ID REQUEST
source "$(dirname "$0")/env.sh"
python3 "$(dirname "$0")/client-saw.py" "$RUNS/$1" "$2"
