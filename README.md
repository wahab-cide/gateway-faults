# gateway-faults

Specification-driven fault injection testing of LLM gateways (LiteLLM, Envoy AI Gateway, vLLM Router, SGLang's gateway). CSCI 339 final project.

## Layout

| Path | What it is |
| --- | --- |
| `cmd/mockbackend` | Mock vLLM: OpenAI-compatible API, self-describing tokens, scheduled faults |
| `cmd/tap` | Reverse proxy recording every frame on a link |
| `cmd/loadgen` | Concurrent streaming clients |
| `cmd/runner` | Campaign runner: sandbox lifecycle and checking |
| `internal/event` | Shared event log record (JSON lines) |
| `internal/fault` | Fault rules: match, trigger, action |
| `internal/checker` | The six invariants |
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

## Build

    make build
