#!/usr/bin/env bash
# One-time setup: unpack the recorded campaign logs that the demo slides read.
set -e
cd "$(dirname "$0")/.."
[ -d runs/campaign-20261205-175458 ] || tar xzf runs/final-campaign.tgz -C runs
echo "ready: present with  presenterm -x slides-term/presentation.md"
