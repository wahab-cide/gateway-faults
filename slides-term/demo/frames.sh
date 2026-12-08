#!/usr/bin/env bash
# usage: demo/frames.sh GATEWAY/RUN_ID SDK_REQUEST
source "$(dirname "$0")/env.sh"
python3 "$(dirname "$0")/frames.py" "$RUNS/$1" "$2"
