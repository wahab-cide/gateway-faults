# gateway-faults

Specification-driven fault injection testing of LLM gateways (LiteLLM, Envoy AI Gateway, vLLM Router, SGLang's gateway). CSCI 339 final project.

## Layout

| Path | What it is |
| --- | --- |
| `cmd/mockbackend` | Mock vLLM: OpenAI-compatible API, self-describing tokens, scheduled faults |
| `cmd/tap` | Reverse proxy recording every frame on a link |
| `cmd/loadgen` | Concurrent streaming clients |
| `cmd/runner` | Campaign runner: `selftest`, `run`, `check` |
| `internal/event` | Shared event log record (JSON lines) |
| `internal/fault` | Fault rules: match, trigger, action |
| `internal/checker` | The six invariants (I1, I5 implemented) |
| `internal/mock`, `internal/tap`, `internal/client` | Backend, recording proxy, load generator |
| `internal/token` | Self-describing tokens `<nonce:attempt:index>` |
| `internal/refgw` | Reference gateways (correct passthrough, buggy naive retry) to validate the harness |
| `internal/harness` | Wires a run together and writes `report.json` |
| `scenarios/` | Fault scenarios for real gateways |
| `scripts/local.sh` | Runs one scenario around a gateway on `$GW_PORT` |
| `internal/adapter` | Per-gateway plug-in interface |
| `gateways/` | Per-gateway deployment configs |
| `spec/p` | P monitors for the invariants |
| `runs/` | Run outputs (ignored by git) |
| `docs/` | Proposal and write-up |

## Invariants

1. No output is duplicated or lost after a mid-stream failure.
2. A retry never re-runs a tool call.
3. Reported token usage matches the tokens actually produced.
4. Rate-limit and concurrency counters return to baseline after the run.
5. Cancellations reach the engine within a time limit.
6. Error messages stay valid and retryable for real clients.

## Build and run

    go build -o bin/ ./cmd/...
    go test ./...

Validate the harness (no external gateway needed):

    bin/runner selftest

Test a real gateway (LiteLLM shown):

    litellm --config gateways/litellm/config.yaml --port 4000
    AUTH=sk-test scripts/local.sh litellm scenarios/close-mid-stream.json

Topology:

    client ──▶ tapA :9100 ──▶ gateway :4000 ──▶ tapB :9001 ──▶ mockbackend :9000
