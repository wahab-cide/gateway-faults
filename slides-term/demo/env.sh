# Shared paths for the demo scripts. Run ./setup.sh once first.
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
RUNS="$ROOT/runs/campaign-20261205-175458"
[ -d "$RUNS" ] || { echo "campaign logs not found: run slides-term/setup.sh first" >&2; exit 1; }
