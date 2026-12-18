# Usage and demo guide

How to set up the environment, run the demo, and explain what each command does. File references are `path:line` in this repo.

Every command below has a `make` target:

| Where | Target | Does |
| --- | --- | --- |
| Mac | `make image` | build the Linux image (once) |
| Mac | `make shell` | open a shell in it, with the repo at `/gf` |
| inside | `make tools` | build for Linux and check the gateways, Java and the SDK |
| inside | `make demo` | steps 2 to 5 below, in order (about 1.5 minutes) |
| inside | `make model`, `make selftest`, `make duplicate`, `make live`, `make compare`, `make recorded` | one step each |
| inside | `make cancel` | both gateways on the client-cancel scenario (check I3) |

`OUT` (default `/tmp/demo`) and `PARALLEL` (default 4) can be overridden, e.g. `make selftest PARALLEL=2`.

## 1. Environment

### Why Docker

The suite runs the released gateways as real processes, so the machine needs:

| Tool | Version | Why |
| --- | --- | --- |
| Go | 1.24 | builds `bin/runner` and `bin/mockbackend` |
| `litellm[proxy]` | 1.112.0 | gateway under test |
| `vllm-router` | 0.1.17 | gateway under test |
| `openai` (Python) | 3.62.2 | the real SDK used by check I4 |
| Java | 17 | runs TLC for the TLA+ model |
| `jq` | any | the one-line log queries below |

`vllm-router` 0.1.17 is published on PyPI only as Linux wheels (`manylinux_2_28`, x86_64 and aarch64) plus a source archive. There is no macOS wheel, and building from source compiles about 780 Rust crates. The `Dockerfile` gives a Linux environment with every tool above at the versions used for the campaign, so on a Mac the whole demo runs inside it. On Apple Silicon, pip installs the prebuilt aarch64 wheel.

The image copies nothing from the repo: the repo is mounted at run time. `.dockerignore` therefore excludes everything, so `docker build` does not send the 316 MB `runs/` folder to the Docker daemon.

### Build the image (once)

```bash
cd gateway-faults
make image        # docker build -t gf-demo .
```

### Start a session

Start Docker Desktop first, then:

```bash
cd gateway-faults
make shell        # docker run --rm -it -v "$PWD":/gf gf-demo bash
```

| Part | Meaning |
| --- | --- |
| `--rm` | delete the container on exit, so `/tmp/demo` starts empty each session |
| `-it` | interactive shell with a terminal |
| `-v "$PWD":/gf` | mount this repo at `/gf` (same files, not a copy) |
| `gf-demo` | the image built above |
| `bash` | the program to run inside |

Inside the container, build and check the tools:

```bash
make tools        # make build, then which litellm vllm-router java, then the openai version
```

`make build` writes Linux binaries to `bin/`. Run `make build` again on the Mac afterwards to use the runner natively.

All demo runs use `-out /tmp/demo`, so they stay inside the container and never land in `runs/`.

## 2. The demo (about 8 minutes)

| Step | Command | Time | Shows |
| --- | --- | --- | --- |
| 1 | open `docs/spec.md` | 1 min | the specification |
| 2 | `spec/tla/check.sh` | 3 s | the retry rule is sound |
| 3 | `bin/runner selftest` | 30 s | the checker catches a planted bug |
| 4 | `bin/runner run` on both gateways | 40 s | a real finding, live |
| 5 | `bin/runner check` on a recorded run | 5 s | the campaign behind `docs/results.md` |

### Step 1: the specification

Open `docs/spec.md` at section 1. The commit point is the moment the gateway sends the first content token to the client. Before it a gateway may retry (1.1); after it, it must never deliver a position twice (1.2), must continue from the first missing position or not retry (1.3), and must end an incomplete stream with a failure signal (1.4). The spec has 12 requirements in 4 sections, each a MUST, SHOULD or MAY.

### Step 2: the TLA+ model

```bash
make model        # spec/tla/check.sh
```

Expected:

```
commit  pass (expected pass)
resume  pass (expected pass)
naive   fail (expected fail)
        Error: Invariant NoDuplicateOrGap is violated.
silent  fail (expected fail)
        Error: Invariant NoSilentLoss is violated.
```

What it does: runs TLC once per policy config (`spec/tla/check.sh` 13-21) over `spec/tla/GatewayRetry.tla`, with N = 3 tokens and 3 attempts. TLC explores every reachable state.

| Policy | Rule | Result |
| --- | --- | --- |
| `commit` | retry only before the first token | passes |
| `resume` | retry any time, restart at the first missing position | passes |
| `naive` | retry any time from position 0 | duplicate position: violates spec 1.2 |
| `silent` | no retry after the first token, but report success | lost output reported as success: violates spec 1.4 |

The policies differ only in `MayRetry` and `RestartAt` (`GatewayRetry.tla` 73-79); `Retry` is at 82-88. The invariants are `NoDuplicateOrGap` (110) and `NoSilentLoss` (113).

### Step 3: the self-test

```bash
make selftest     # bin/runner selftest -parallel 4 -out /tmp/demo
```

What it does: runs our two reference gateways through 7 built-in scenarios, 2 repetitions each (28 runs, 4 at a time):

- `passthrough` (`internal/harness/refgw.go` 20): forwards bytes, never retries; should pass everything except malformed chunks.
- `naive-retry` (`refgw.go` 33-83): retries any failure from scratch, the planted bug from the model.

Expected rows:

```
naive-retry  close-mid-stream        2  16/16  16/16  -  16/16
naive-retry  reset-mid-stream        2  16/16  16/16  -  16/16
naive-retry  502-before-first-byte   2  0/16   0/16   -  0/16
```

Retrying after output began breaks I1, I2 and I4 every time; retrying before the first byte is allowed (spec 1.1), so 0 violations.

Show the duplicate itself:

```bash
make duplicate
```

which runs

```bash
d=$(ls -d /tmp/demo/selftest-*/naive-retry/close-mid-stream-* | head -1)
jq -r 'select(.kind=="done") | .data.text' $d/sdk.jsonl | head -1 | grep -o ':[0-9]:[0-9]*>' | tr '\n' ' '
```

Expected: `:1:0> … :1:6> :2:0> :2:1> …`. Attempt 1 delivered positions 0 to 6, the backend dropped the connection, and attempt 2 restarted at 0, so the client received 0 to 6 twice while the SDK reported success.

### Step 4: live on the real gateways

```bash
make live
```

which runs

```bash
bin/runner run -gateway vllm-router -scenario scenarios/malformed-chunk.json -out /tmp/demo
bin/runner run -gateway litellm     -scenario scenarios/malformed-chunk.json -out /tmp/demo
```

vLLM Router takes about 8 s, LiteLLM about 30 s (its proxy is slow to start). Expected:

- vLLM Router: `I4 (spec 4.1-4.3): 20 violations / 20 checked`, each `SDK raised JSONDecodeError, not an OpenAI error`.
- LiteLLM: `I4 (spec 4.1-4.3): 0 violations / 20 checked`.

Compare what the SDK raised behind each gateway with `make compare`, which runs:

```bash
for g in vllm-router litellm; do echo "== $g"; jq -r 'select(.kind=="done") | "\(.data.exc_type) openai_error=\(.data.openai_error)"' /tmp/demo/$g/malformed-chunk-*/sdk.jsonl | sort | uniq -c; done
```

```
== vllm-router
     20 JSONDecodeError openai_error=false
== litellm
     20 InternalServerError openai_error=true
```

The backend sent the same truncated frame to both (`internal/mock/mock.go` 266-268). vLLM Router forwards it unchanged, so the SDK fails while parsing JSON and an application's `except openai.APIError` never runs. LiteLLM turns the failure into an OpenAI error the application can catch. `InternalServerError` and `APIError` are both subclasses of `openai.APIError`; which one appears depends on whether LiteLLM fails with an HTTP 500 status or an error frame inside the stream.

### Step 5: the recorded campaign

```bash
make recorded     # bin/runner check runs/campaign-20261205-175458/naive-retry/close-mid-stream-175728-5d7676
```

Re-runs the checker over a recorded run's event logs. Expected: I1, I2 and I4 each 20/20, with reasons such as `position 0 delivered twice (attempt 2)` and `reported 32 completion tokens, backend generated 42 over 2 attempt(s) map[1:10 2:32]`.

Then open `docs/results.md`: 160 runs (4 gateways × 8 scenarios × 5 repetitions), and the three findings:

- vLLM Router forwards malformed chunks (spec 4.1), 100/100.
- LiteLLM cancels slowly: median 173 ms against 11 ms for vLLM Router, one cancel at 521 ms over the 500 ms bound (spec 3.1).
- Neither reports usage for failed streams: 9,528 backend tokens unreported (spec 2.2).

To finish, `exit` leaves the container; `--rm` deletes it and `/tmp/demo`. Running `make live` twice in one session puts two runs in `/tmp/demo`, and `make compare` then counts both; start a new `make shell` for a clean count.

## 3. How one run works

```
 client  ──▶ tapA ──▶ gateway ──▶ tapB ──▶ mock backend
Go + SDK     log     unmodified    log     injects faults
```

`harness.run` (`internal/harness/harness.go` 100-183) starts the components from the backend outward, each on a fresh `127.0.0.1:0` port:

| Order | Component | Code |
| --- | --- | --- |
| 1 | mock backend | `harness.go` 129-131, `internal/mock` |
| 2 | tap B in front of it | `harness.go` 137-138, `internal/tap` |
| 3 | the gateway, pointed at tap B | `harness.go` 149-154, `internal/harness/adapter.go` |
| 4 | tap A in front of the gateway | `harness.go` 158-159 |
| 5 | 20 Go requests, then 20 SDK requests | `harness.go` 166-171 |

Each run writes its own directory: `scenario.json`, `run.json`, `backend.jsonl`, `tapB.jsonl`, `tapA.jsonl`, `client.jsonl`, `sdk.jsonl`, the gateway's config and log, and `report.json`.

### Components

- **Mock backend** (`internal/mock/mock.go`): speaks the OpenAI streaming API. Every token's text is its own label `<nonce:attempt:position>` (`mock.go` 205, `internal/event/token.go` 28-30). The nonce travels inside the prompt (`token.go` 45-47) and the mock counts attempts per nonce (`mock.go` 88-97), so a retry is visible as attempt 2 even though the gateway never says it retried. Fault rules (`internal/mock/fault.go` 8-37) fire at an exact token or time: `close_conn`, `reset_conn`, `stall`, `status_502`, `status_429`, `malformed_chunk` (`mock.go` 235-271).
- **Taps** (`internal/tap/tap.go`): recording reverse proxies. `httputil.NewSingleHostReverseProxy` with `FlushInterval = -1` forwards each SSE frame immediately (29-30); `recorder.Read` returns the bytes and error it read unchanged while logging each frame (73-105).
- **Gateway adapters** (`internal/harness/adapter.go`): start the released binary as its own process group (116-139), wait for its health check (141-160), stop it with SIGTERM then SIGKILL (162-178). LiteLLM gets a generated config (190-228), vLLM Router command-line flags (232-256).
- **Clients**: the Go client (`internal/client/client.go`) and the OpenAI Python SDK (`internal/harness/sdkclient.py`, `max_retries=0` at 67).
- **Events** (`internal/event/event.go`): one JSON line per event with a nanosecond timestamp from one host clock (16, 51-59), grouped per request and sorted by time (98-110).

### Close versus reset

Both end the TCP connection mid-response (`mock.go` 274-288). The mock first takes the raw connection from `net/http` with `Hijack` (279) so it can abandon the response.

- `close_conn`: `Close()` sends a FIN. The gateway reads end-of-file with the chunked body unfinished.
- `reset_conn`: `SetLinger(0)` (285) makes `Close()` send an RST. The gateway's read fails with `ECONNRESET`, and unsent data is discarded.

## 4. The checks

`harness.check` (`harness.go` 233-240) runs every invariant over every request's timeline; `Invariants()` (34-36) sets the cancel bound to 500 ms. Each verdict is a violation, a pass, or skipped when the check does not apply (`internal/checker/checker.go` 62-78), which is what "N violations / M checked (K skipped)" counts.

| Check | Spec | File | What it does |
| --- | --- | --- | --- |
| I1 | 1.2-1.5 | `internal/checker/i1.go` | Rebuilds the Go client's text from its `delta` events (32-40), decodes the labels, flags another request's token (46-48), a position seen twice (50-53) and out of order (54-56). A stream that ended as a success must contain every position (60-72). |
| I2 | 2.1 | `internal/checker/i2.go` | Compares the `completion_tokens` reported to the client (18-28) with the backend's `token` events summed over all attempts (29-36). |
| I3 | 3.1 | `internal/checker/i3.go` | Finds the client's `cancel_sent` (20-24), then flags any backend `token` later than cancel + 500 ms (25-33). |
| I4 | 4.1-4.3 | `internal/checker/i4.go` | On the SDK's result: success with missing or duplicated output (49-50), an exception that is not an `openai.OpenAIError` (52-55), a transient fault turned into a non-retryable 4xx (56-58, 69-79). |

The cancel latencies in `docs/results.md` (173 ms, 11 ms, 521 ms) are the time from the client's `cancel_sent` (`client.go` 158) to the mock's `abort_recv` (`mock.go` 201, 207 or 244), computed from the event logs. The I3 check itself does not compute a latency.

How a cancel travels: the client cancels its context (`client.go` 159) and its connection closes. Tap A's server cancels that request's context, and `ReverseProxy`, which sends the upstream request with the same context, aborts its connection to the gateway. The gateway must then close its own upstream connection; tap B propagates that to the mock, which logs `abort_recv`. The taps' part takes microseconds, so the measured delay is the gateway's.

## 5. Questions to expect

- **Is the gateway modified?** No. The adapter starts the released binary and only writes its config (LiteLLM) or passes flags (vLLM Router) that point it at tap B.
- **How do you know which attempt a token came from?** The mock writes request, attempt and position into the token text, so the client's own output shows a duplicate.
- **Do the taps change the results?** They pass bytes and errors through unchanged and flush every frame. Over the 40 passthrough runs in the campaign (about 52,000 tokens), a hop through a tap including loopback TCP took 0.044 ms at the median and 0.645 ms at the 99th percentile.
- **Why 500 ms?** It is a parameter of the spec (section 3.1 lets a deployment choose its own bound). The gap between the gateways holds for any bound between about 11 and 450 ms.
- **Can a run be reproduced?** `bin/runner replay <run-dir>` reruns its saved `scenario.json` on a fresh instance.
- **Why does vLLM Router need Docker?** It has no macOS wheel on PyPI; see section 1.
- **Why Go?** The harness is many concurrent streaming HTTP connections that must be observed, cut and cancelled precisely. Go's standard library provides the HTTP server and client (`net/http`), the streaming reverse proxy (`httputil.ReverseProxy`), cancellation (`context`), JSON (`encoding/json`) and process control (`os/exec`), so `go.mod` has no third-party dependencies and the code is about the experiment: about 200 of 2,300 lines are server, proxy and process setup, the rest is faults, recording, checks and experiment control.

## 6. If the output differs

- **`consistent false` or a count like `0/15` in the self-test.** A request was skipped, not violated: it did not finish normally, usually because the machine was busy. Lower `-parallel`, or check the skip reasons:
  ```bash
  jq -r '.verdicts[] | select(.skipped) | "\(.invariant) \(.nonce): \(.reason)"' /tmp/demo/selftest-*/passthrough/baseline-*/report.json
  ```
- **LiteLLM shows `InternalServerError` instead of `APIError`.** Still an OpenAI error, still a pass. Check whether it failed before streaming:
  ```bash
  jq -r 'select(.kind=="done") | .data | "status=\(.status_code) chars=\(.text | length)"' /tmp/demo/litellm/malformed-chunk-*/sdk.jsonl | sort | uniq -c
  ```
- **A gateway does not start.** Its log is in the run directory (`gateway.log`); the adapter waits up to 3 minutes for the health check (`adapter.go` 141-160).

## 7. Other commands

```bash
bin/runner campaign -gateway litellm,vllm-router -scenarios scenarios -reps 3 -parallel 4 -out /tmp/demo
bin/runner replay   /tmp/demo/litellm/<run-dir>
bin/runner check    <run-dir>
make test
```

`bin/mockbackend` runs the mock on its own, for trying it by hand:

```bash
bin/mockbackend -addr 127.0.0.1:9000 -events /tmp/mb.jsonl -tokens 5
curl -sN http://127.0.0.1:9000/v1/chat/completions \
  -d '{"model":"mock","stream":true,"max_tokens":5,"messages":[{"role":"user","content":"nonce=demo-0001 hi"}]}'
curl -s http://127.0.0.1:9000/admin/faults -d '[{"trigger":{"after_tokens":2},"action":"close_conn"}]'
```

The first request streams five labelled tokens. After the fault is armed, the next request is cut after two tokens (curl exits with code 18). The runner does not use this binary; each run creates its own mock in-process (`harness.go` 129-131).
