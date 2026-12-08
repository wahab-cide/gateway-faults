# Fault Injection Testing of LLM Gateways

## Problem

LLM gateways ([LiteLLM](https://github.com/BerriAI/litellm), [Envoy AI Gateway](https://github.com/envoyproxy/ai-gateway), [vLLM Router](https://github.com/vllm-project/router), [SGLang’s gateway](https://docs.sglang.io/docs/advanced_features/sgl_model_gateway)) sit between applications and models. They handle authentication, rate limiting, routing, retries and token streaming. Their performance is well studied, but how they behave when errors occur is not. These errors can be costly and silent: a retry after a mid-stream crash can duplicate or lose output, and a cancellation the gateway never forwards leaves a GPU generating output for no one.

## Related Work

[FailureAtlas](https://arxiv.org/abs/2607.17525) lists only five gateway failures, mostly from issue trackers. [ContinuityBench](https://arxiv.org/abs/2607.15899) tests failover but only on its own proxies, and skips streaming, token accounting and cancellation. No one has written a clear specification of correct behavior, or tested real gateways against one.

## Approach

We will write a specification of how a gateway must behave when errors occur, and test unmodified gateways against it as black boxes. A Go mock backend stands in for [vLLM](https://github.com/vllm-project/vllm): it serves the same [API](https://docs.vllm.ai/en/stable/serving/online_serving/openai_compatible_server/), fails on command and streams labeled tokens, so duplicated or missing tokens are easy to spot. We record every message on both sides of the gateway, and a Go checker checks the results against the specification's four rules:

1. No output is duplicated or lost after a mid-stream failure.
2. Reported token usage matches the tokens actually produced.
3. Cancellations reach the engine within a time limit.
4. Error messages stay readable and retryable for real clients.

We will also model the retry rules in TLA+ and check them with the TLC model checker.

## Design Goals

The test system is designed for reproducibility (any failing run can be replayed with the same faults), fidelity (gateways run unchanged), isolation (each run gets its own gateway, backend and ports), scalability (many runs in parallel) and extensibility (new gateways and rules plug in easily).

## Plan and Deliverables

We will start with LiteLLM, then test vLLM Router, and report any bugs upstream. We will deliver the specification, the TLA+ model, the open-source test system, a results table and a written report.
