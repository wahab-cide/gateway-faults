# Fault Injection Testing of LLM Gateways

## Problem

LLM gateways (LiteLLM, Envoy AI Gateway, vLLM Router, SGLang’s gateway) sit between applications and models. They handle authentication, rate limiting, routing, retries and token streaming. Their performance is well studied, but how they behave when errors occur is not. These errors can be costly and silent: a retry after a mid-stream crash can duplicate output or re-run a tool that charges a credit card, and a cancellation the gateway never forwards leaves a GPU generating output for no one.

## Related Work

FailureAtlas lists only five gateway failures, mostly from issue trackers. ContinuityBench tests failover but skips mid-stream failures, tool calls, token accounting and cancellation. No one has tested real gateways against a clear specification of correct behavior.

## Approach

We will test unmodified gateways as black boxes. A Go mock backend stands in for vLLM: it serves the same API, fails on command and streams labeled tokens, so duplicated or missing tokens are easy to spot. We record every message on both sides of the gateway, inject network faults with Toxiproxy, and confirm each bug on a real vLLM instance. A Go checker, and later P monitors, check the results against six rules:

1. No output is duplicated or lost after a mid-stream failure.
2. A retry never re-runs a tool call.
3. Reported token usage matches the tokens actually produced.
4. Rate-limit and concurrency counters return to zero after the run.
5. Cancellations reach the engine within a time limit.
6. Error messages stay readable and retryable for real clients.

## Design Goals

The test system is designed for reproducibility (any failing run can be replayed exactly), fidelity (gateways run unchanged), isolation (each run gets its own sandbox), scalability (many runs in parallel) and extensibility (new gateways and rules plug in easily).

## Plan and Deliverables

We will start with LiteLLM, then test Envoy AI Gateway, vLLM Router and SGLang’s gateway, and report any bugs upstream. We will deliver the open-source test system, the P specification, a results table and a written report.
