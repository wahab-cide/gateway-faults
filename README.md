# gateway-faults

A failure specification for LLM gateways, a conformance suite that tests gateways against it, and results for LiteLLM and vLLM Router. CSCI 339 final project.

- **Specification:** [docs/spec.md](docs/spec.md), LLM Gateway Failure Semantics: what a gateway must do when a stream fails, a client cancels, or a backend misbehaves.
- **Formal model:** [spec/tla](spec/tla), a TLA+ model of the retry rules, checked with TLC.
- **Conformance suite:** this Go code; each check enforces a section of the spec.
- **Results:** [docs/results.md](docs/results.md) and the conformance table in the spec.

## Scope

Gateways: LiteLLM, vLLM Router.

Invariants checked:

- **I1** No output is duplicated, lost, reordered, or mixed between requests after a failure.
- **I2** Reported token usage matches the tokens the backend actually produced.
- **I3** A client cancel reaches the backend within a time limit.
- **I4** Error responses stay valid and are handled correctly by real client SDKs.

All four are implemented. I4 runs the same requests through the official OpenAI Python SDK (`pip install openai`).

## How it works

    client ──▶ tapA ──▶ gateway ──▶ tapB ──▶ mock backend

The mock backend speaks the OpenAI streaming API and emits tokens like `<nonce:attempt:index>`, so any duplication, loss, or cross-talk shows up in the text the client receives. It fails on command (close, reset, stall, 502, 429, malformed chunk) at an exact token position. Every component logs JSON-line events; the checker merges them per request and evaluates the invariants.

Each run is isolated: it starts its own backend, taps and gateway process on fresh ports, uses its own request IDs, writes to its own directory and shuts everything down at the end. Because runs share nothing, a campaign runs many of them in parallel, and any run can be replayed from the scenario it saved.

## Layout

| Path | What it is |
| --- | --- |
| `internal/event` | Event log format and the self-describing token format |
| `internal/mock` | Mock backend and fault rules |
| `internal/tap` | Recording reverse proxy for one link |
| `internal/client` | Concurrent streaming clients |
| `internal/checker` | The invariants, one per spec section |
| `docs/spec.md` | The specification |
| `spec/tla` | TLA+ model of spec Section 1 (`./check.sh`) |
| `internal/harness` | Isolated runs, parallel campaigns, replay, gateway adapters, scenarios |
| `cmd/runner` | Command-line entry point |
| `cmd/mockbackend` | Standalone mock backend for manual testing |
| `scenarios/` | Fault scenarios |

## Docker

vLLM Router is published only as Linux wheels, so on macOS run everything in the provided image, which has both gateways, the OpenAI SDK, Go and Java:

    make image   # docker build -t gf-demo .
    make shell   # docker run --rm -it -v "$PWD":/gf gf-demo bash; then the commands below, from /gf

Inside, `make demo` runs the whole demo. Each step, with expected output and what it does, is in [USAGE.md](USAGE.md).

## Build and run

    make build      # or: go build -o bin/ ./cmd/...
    make test

Check the harness itself (a correct passthrough must pass, a buggy retrying gateway must fail):

    bin/runner selftest

Test a gateway (the runner starts a fresh instance per run; see `gateways/` for install notes):

    bin/runner run      -gateway litellm -scenario scenarios/close-mid-stream.json
    bin/runner campaign -gateway litellm,vllm-router -scenarios scenarios -reps 3 -parallel 4
    bin/runner replay   runs/litellm/<run-id>

Each run writes `scenario.json`, `run.json`, the event logs, the gateway's config and log, and `report.json` to its own directory. A campaign also writes `campaign.json` with per-scenario totals and whether repetitions agreed.
