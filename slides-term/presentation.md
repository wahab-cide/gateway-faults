---
title: Fault Injection Testing of LLM Gateways
sub_title: A failure spec, a TLA+ model, and a conformance suite
author: CSCI 339 · Distributed Systems · Williams College
theme:
  name: catppuccin-mocha
---

Overview
===

We wrote a **specification** of what an LLM gateway must do when a streaming request fails,
**model-checked** its retry rule, built a **conformance suite** for it, and ran two real gateways through it.

<!-- pause -->

| Product | Where | What it is |
| --- | --- | --- |
| Spec | `docs/spec.md` | 12 requirements, RFC 2119 style |
| Model | `spec/tla/` | TLA+ model of §1, checked with TLC |
| Suite | `cmd/`, `internal/` | Go harness, fault-injecting mock, checker |
| Results | `docs/results.md` | LiteLLM 1.112.0, vLLM Router 0.1.17 |

<!-- end_slide -->

A gateway sits between apps and models
===

```
  app ── OpenAI SDK ──▶  gateway  ──▶  model server (vLLM, OpenAI, ...)
                         auth · rate limits · routing · retries · streaming
```

<!-- pause -->

The answer comes back as **server-sent events**, one chunk per token, over seconds:

```text
data: {"choices":[{"delta":{"content":"<…:1:0> "}}],"object":"chat.completion.chunk"}
data: {"choices":[{"delta":{"content":"<…:1:1> "}}],"object":"chat.completion.chunk"}
...
data: [DONE]
```

<!-- pause -->

The status line says `200 OK` before the first token. **Anything that breaks after that is invisible to HTTP.**

<!-- end_slide -->

Failures are silent
===

<!-- incremental_lists: true -->

* A **retry** after output started can **duplicate or lose** tokens
* A failed attempt still **burns GPU time** nobody reports as usage
* A **cancel** that never reaches the backend leaves a GPU generating for no one
* An error frame the SDK **can't parse** can't be caught or retried

<!-- end_slide -->

Existing gateway specs stop where LLM streams start
===

| Spec | Says | Gap for LLM streams |
| --- | --- | --- |
| HTTP, RFC 9110 §9.2.2 | proxy MUST NOT retry a POST | no idea of a half-sent body |
| K8s Gateway API, GEP-1731 | retry before the response | streaming is a **non-goal** |
| gRPC A6, Envoy | no retry after headers | nothing on tokens or usage |

<!-- pause -->

Not covered by any of them: **output after the first token · usage per token · late cancels · errors inside a 200 stream**

<!-- end_slide -->

Four rules → a specification
===

<!-- column_layout: [2, 3] -->

<!-- column: 0 -->

<!-- new_lines: 2 -->

1. No output is duplicated or lost
2. Reported usage matches tokens produced
3. Cancels reach the backend within 500 ms
4. Errors stay readable and retryable

<!-- column: 1 -->

```markdown
Commit point: the moment the gateway
sends the first content token.

1.1  Before the commit point, a gateway
     MAY retry a failed attempt.

1.2  A gateway MUST NOT deliver any
     position more than once.

1.3  A gateway that retries after the
     commit point MUST continue from the
     first position the client lacks, or
     MUST NOT retry.
```

<!-- reset_layout -->

`docs/spec.md`: 12 requirements in 4 sections, each a MUST, SHOULD or MAY.

<!-- end_slide -->

The retry rule, model-checked
===

<!-- column_layout: [2, 1] -->

<!-- column: 0 -->

```file
path: ../spec/tla/GatewayRetry.tla
language: text
start_line: 73
end_line: 88
```

`naive` retries any time, from 0.

<!-- column: 1 -->

```bash +exec
./demo/tlc.sh naive
```

<!-- pause -->

```bash +exec
./demo/tlc.sh commit
```

<!-- reset_layout -->

TLC explores **every** reachable state (N = 3 tokens, 3 attempts) and returns the **shortest** counterexample.

<!-- end_slide -->

The test system: real gateway, recorded on both sides
===

```
 Go client  ─┐                                                   faults:
             ├─▶ tap A ─▶ gateway ─▶ tap B ─▶ mock backend ◀──  close, reset, stall,
 OpenAI SDK ─┘   (log)   unmodified  (log)                      502, 429, malformed
```

<!-- pause -->

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->

Every token is labeled `<request:attempt:position>`:

```text
<close-mid-stream-…-0000:2:7>
          request    attempt 2, position 7
```

A duplicate shows up in the **text** the client got.

<!-- column: 1 -->

```file
path: ../scenarios/close-mid-stream.json
language: json
```

<!-- end_slide -->

The tap: a reverse proxy that logs every SSE frame
===

```file +line_numbers {1-4|5-8|9-13}
path: ../internal/tap/tap.go
language: go
start_line: 73
end_line: 85
```

<!-- pause -->

* `httputil.ReverseProxy` with `FlushInterval = -1`: frames pass through **unchanged and unbuffered**
* one JSON line per event on one clock: `req_start`, `frame`, `resp_end`, `downstream_gone`
* the checker joins both taps, the backend and the client by request nonce

<!-- end_slide -->

Runs share nothing, so they run in parallel
===

```bash
bin/runner campaign -gateway passthrough,naive-retry,litellm,vllm-router \
                    -reps 5 -parallel 6
```

<!-- pause -->

* each run: fresh ports, its own gateway process, its own log directory
* **4 gateways × 8 faults × 5 reps = 160 runs**, 40 requests each (Go + OpenAI SDK)
* every run replayable: `bin/runner replay runs/<campaign>/<gateway>/<run>`

```text
naive-retry/close-mid-stream-175728-5d7676/
  backend.jsonl  client.jsonl  sdk.jsonl  tapA.jsonl  tapB.jsonl
  scenario.json  run.json  report.json
```

<!-- end_slide -->

Demo: a retry after the commit point
===

The naive gateway, backend connection closed after 10 tokens. What did request `0000` receive?

```bash +exec
./demo/saw.sh naive-retry/close-mid-stream-175728-5d7676 0000
```

<!-- end_slide -->

Demo: the checker flags it
===

The real checker, over the same recorded run:

```bash +exec
./demo/check.sh naive-retry/close-mid-stream-175728-5d7676
```

<!-- end_slide -->

Conformance results
===

Requests that broke a rule, out of those the fault could affect (160 runs, 5 reps each).

| Gateway | §1 output | §2.1 usage | §3.1 cancel | §4 errors |
| --- | --- | --- | --- | --- |
| plain proxy (reference) | · | · | · | **100/100** |
| naive retry (known bug) | **300/300** | **300/300** | · | **300/300** |
| LiteLLM 1.112.0 | · | · | **1/100** | · |
| vLLM Router 0.1.17 | · | · | · | **100/100** |

<!-- pause -->

* plain proxy and vLLM Router: every **malformed chunk** reaches the SDK
* naive retry: every request that failed **after output began**
* LiteLLM: one cancel took **521 ms**, limit 500 ms

* both gateways **never retry after the commit point**, and recover every error before it

<!-- end_slide -->

Finding: vLLM Router forwards malformed chunks
===

The backend sends a truncated chunk after 10 tokens. Both gateways get the same bytes.

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->

**vLLM Router**

```bash +exec
./demo/frames.sh vllm-router/malformed-chunk-180821-30c0d8 sdk-0000
```

<!-- column: 1 -->

**LiteLLM**

```bash +exec
./demo/frames.sh litellm/malformed-chunk-180348-369058 sdk-0000
```

<!-- end_slide -->

Findings
===

<!-- column_layout: [1, 1] -->

<!-- column: 0 -->

**Cancel latency** (100 cancels each)

| Gateway | median | p95 | max |
| --- | --- | --- | --- |
| plain proxy | 5.5 ms | 7.1 ms | 10.3 ms |
| vLLM Router | 10.7 ms | 12.9 ms | 14.1 ms |
| LiteLLM | **173 ms** | **453 ms** | **521 ms** |

Tokens generated after a cancel (median): LiteLLM **26**, vLLM Router **1**.

<!-- column: 1 -->

**Unreported usage on failed streams** (§2.2)

| Gateway | tokens | failed requests |
| --- | --- | --- |
| LiteLLM | 6,028 | 450 |
| vLLM Router | 3,500 | 350 |

**Stalled backend** (§4.4)

* LiteLLM: error after 10 s (`stream_timeout`)
* vLLM Router: waits for the client's 20 s timeout

<!-- end_slide -->

What the spec gives
===

<!-- incremental_lists: true -->

* **Users:** know what a gateway guarantees when a stream fails
* **Builders:** 12 testable requirements, and a suite to check them on every release
* **Projects:** bugs to fix today: malformed chunks (vLLM Router), slow cancels (LiteLLM), unreported usage (both)

<!-- incremental_lists: false -->

<!-- pause -->

<!-- jump_to_middle -->

Thank you! Questions?
===
